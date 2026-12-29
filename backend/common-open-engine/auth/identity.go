/**
 * [INPUT]: 共享 MySQL 会话库或离线库、identity 账号配置、公共变量读取器、平台登录表单或受信网关注入的用户。日志使用 zerolog。
 * [OUTPUT]: 提供统一会话、登录退出和管理员账号清单。RoleMembers 仅返回指定角色的账号标识和姓名。
 * [POS]: 独立服务与主入口使用同一个会话库。环境切换不签发新身份。访问日志只使用已验证账号。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/config"
	"pda-open-engine/backend/common-open-engine/storage"
)

type Account struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Roles   []string `json:"roles"`
	HashEnv string   `yaml:"hash_env" json:"-"`
}

type Config struct {
	Env           config.Environment `yaml:"-" json:"-"`
	Mode, Storage string
	TTL           int    `yaml:"ttl_minutes"`
	Secure        bool   `yaml:"secure_cookie"`
	GatewayEnv    string `yaml:"gateway_key_env"`
	Users         []Account
}

type Principal struct {
	Account
	Session string `json:"-"`
}

func (u Principal) Can(role string) bool { return slices.Contains(u.Roles, role) }

type principalKey struct{}
type directoryKey struct{}

// Member 只包含业务页面展示处理人需要的字段。
type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func RoleMembers(r *http.Request, role string) []Member {
	users, _ := r.Context().Value(directoryKey{}).([]Account)
	var members []Member
	for _, u := range users {
		if slices.Contains(u.Roles, role) {
			members = append(members, Member{ID: u.ID, Name: u.Name})
		}
	}
	return members
}

func Current(r *http.Request) Principal {
	u, _ := r.Context().Value(principalKey{}).(Principal)
	return u
}

func WithPrincipal(r *http.Request, u Principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), principalKey{}, u))
}

type Identity struct {
	db       *storage.Database
	config   Config
	users    map[string]Account
	hashes   map[string][]byte
	gateway  string
	mu       sync.Mutex
	failures map[string][]time.Time
}

const cookieName = "pda_session"

var accountID = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,96}$`)

func Open(base string, c Config, cloud bool) (*Identity, error) {
	return OpenWithStore(base, c, cloud, nil)
}

func OpenWithStore(base string, c Config, cloud bool, business *storage.Database) (*Identity, error) {
	if c.Mode != "demo" && c.Mode != "platform" && c.Mode != "gateway" {
		return nil, errors.New("请配置 identity.mode 为 demo、platform 或 gateway")
	}
	if c.Mode == "demo" && cloud {
		return nil, errors.New("演示身份不能开启真实云执行")
	}
	if c.TTL == 0 {
		c.TTL = 480
	}
	if c.TTL < 5 || c.TTL > 1440 || len(c.Users) == 0 {
		return nil, errors.New("统一登录需要账号和 5 至 1440 分钟的有效期")
	}
	s := &Identity{config: c, users: map[string]Account{}, hashes: map[string][]byte{}, failures: map[string][]time.Time{}}
	if c.Mode == "gateway" {
		s.gateway = c.Env.Get(c.GatewayEnv)
		if len(strings.TrimSpace(s.gateway)) < 32 {
			return nil, errors.New("企业网关缺少独立的认证密钥")
		}
	}
	for _, u := range c.Users {
		if !accountID.MatchString(u.ID) || strings.TrimSpace(u.Name) == "" || s.users[u.ID].ID != "" || len(u.Roles) == 0 {
			return nil, errors.New("统一登录的账号、姓名或角色无效")
		}
		for _, role := range u.Roles {
			if !slices.Contains([]string{"developer", "reviewer", "publisher", "viewer", "admin"}, role) {
				return nil, fmt.Errorf("未知的平台角色 %q", role)
			}
		}
		s.users[u.ID] = u
		if c.Mode == "platform" {
			hash := []byte(c.Env.Get(u.HashEnv))
			if cost, err := bcrypt.Cost(hash); err != nil || cost < 10 || cost > 16 {
				return nil, fmt.Errorf("请为平台账号 %s 设置有效的 bcrypt 哈希环境变量", u.ID)
			}
			s.hashes[u.ID] = hash
		}
	}
	if c.Mode == "gateway" {
		return s, nil
	}
	if business != nil {
		s.db = business
		return s, nil
	}
	dir := c.Storage
	if dir == "" {
		dir = ".pda-data/identity"
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(base, dir)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(dir, "sessions.db"))
	if err != nil {
		return nil, err
	}
	db, err := driver.Open(path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS sessions(token TEXT PRIMARY KEY,account TEXT,provider TEXT,expires INTEGER)"); err != nil {
		db.Close()
		return nil, err
	}
	s.db = storage.Local(db)
	return s, nil
}
func (s *Identity) Close() {
	if s.db != nil {
		s.db.Close()
	}
}

func sessionKey(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil || len(c.Value) != 64 {
		return ""
	}
	sum := sha256.Sum256([]byte(c.Value))
	return hex.EncodeToString(sum[:])
}
func (s *Identity) identify(r *http.Request) (Principal, error) {
	if s.config.Mode == "gateway" {
		if subtle.ConstantTimeCompare([]byte(s.gateway), []byte(r.Header.Get("X-PDA-SSO-Key"))) != 1 {
			return Principal{}, nil
		}
		u := s.users[r.Header.Get("X-PDA-User")]
		return Principal{u, "sso:" + u.ID}, nil
	}
	key := sessionKey(r)
	if key == "" {
		return Principal{}, nil
	}
	var uid string
	err := s.db.QueryRowContext(r.Context(), s.db.SQL(
		"SELECT account_id FROM pda.src_opr_pds_session_f WHERE session_digest=? AND provider_type=? AND expire_time>?",
		"SELECT account FROM main.sessions WHERE token=? AND provider=? AND expires>?",
	), key, s.config.Mode, time.Now().Unix()).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return Principal{}, nil
	}
	return Principal{s.users[uid], key}, err
}

// 对账号限制短时间内的连续失败。未知账号不写入常驻内存。
func (s *Identity) accepts(u Account, password string) bool {
	if u.ID == "" {
		return false
	}
	if s.config.Mode == "demo" {
		return true
	}
	if len(password) > 72 || password == "" {
		return false
	}
	s.mu.Lock()
	now := time.Now()
	recent := s.failures[u.ID]
	for len(recent) > 0 && now.Sub(recent[0]) > time.Minute {
		recent = recent[1:]
	}
	if len(recent) >= 5 {
		s.mu.Unlock()
		return false
	}
	s.failures[u.ID] = append(recent, now)
	s.mu.Unlock()
	if bcrypt.CompareHashAndPassword(s.hashes[u.ID], []byte(password)) != nil {
		return false
	}
	s.mu.Lock()
	delete(s.failures, u.ID)
	s.mu.Unlock()
	return true
}

func (s *Identity) session(w http.ResponseWriter, r *http.Request, who Principal) {
	w.Header().Set("Cache-Control", "no-store")
	result := map[string]any{"mode": s.config.Mode}
	if s.config.Mode == "demo" {
		result["users"] = s.config.Users
	}
	if r.Method == "GET" {
		if who.ID != "" {
			result["user"] = who
		}
		common.WriteJSON(w, result)
		return
	}
	if s.config.Mode == "gateway" || r.Method != "POST" && r.Method != "DELETE" {
		http.Error(w, "请通过统一身份入口操作", 405)
		return
	}
	cookie := &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.config.Secure, SameSite: http.SameSiteStrictMode}
	var user Account
	var digest string
	if r.Method == "POST" {
		var form struct{ ID, Password string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if typ != "application/json" || dec.Decode(&form) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "登录参数无效", 400)
			return
		}
		user = s.users[form.ID]
		if !s.accepts(user, form.Password) {
			http.Error(w, "账号或密码无效，连续失败请稍后重试", 401)
			return
		}
		var b [32]byte
		rand.Read(b[:])
		cookie.Value = hex.EncodeToString(b[:])
		cookie.MaxAge = s.config.TTL * 60
		sum := sha256.Sum256([]byte(cookie.Value))
		digest = hex.EncodeToString(sum[:])
		result["user"] = user
	}
	tx, err := s.db.Begin(r.Context(), true)
	if err == nil {
		defer tx.Rollback()
		_, err = tx.Exec(tx.SQL(
			"DELETE FROM pda.src_opr_pds_session_f WHERE session_digest=? OR expire_time<=?",
			"DELETE FROM main.sessions WHERE token=? OR expires<=?",
		), sessionKey(r), time.Now().Unix())
		if err == nil && user.ID != "" {
			_, err = tx.Exec(tx.SQL(
				"INSERT INTO pda.src_opr_pds_session_f(session_digest,account_id,provider_type,expire_time) VALUES(?,?,?,?)",
				"INSERT INTO main.sessions VALUES(?,?,?,?)",
			), digest, user.ID, s.config.Mode, time.Now().Unix()+int64(cookie.MaxAge))
		}
		if err == nil {
			err = tx.Commit()
		}
	}
	if err != nil {
		http.Error(w, "会话存储不可用", 503)
		return
	}
	http.SetCookie(w, cookie)
	log.Ctx(r.Context()).Info().Str("previous_account", who.ID).Str("account", user.ID).Msg("PDA 会话变更")
	common.WriteJSON(w, result)
}

func (s *Identity) Wrap(api string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, api+"/")
		if path == r.URL.Path {
			next.ServeHTTP(w, r)
			return
		}
		module, rest, _ := strings.Cut(path, "/")
		knownModule := slices.Contains([]string{"pdg", "pdq", "pdd", "pdt", "pdk"}, module)
		if rest == "health" && r.Method == "GET" {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
				http.Error(w, "仅支持同源操作", 403)
				return
			}
		}
		u, err := s.identify(r)
		r.Header.Del("X-PDA-SSO-Key")
		r.Header.Del("X-PDA-User")
		if err != nil {
			http.Error(w, "统一身份服务不可用", 503)
			return
		}
		if expected := r.Header.Get("X-PDA-Account"); expected != "" && expected != u.ID {
			http.Error(w, "登录账号已切换，请刷新页面", 401)
			return
		}
		*r = *WithPrincipal(r, u)
		if rest == "session" && knownModule {
			r.Pattern = api + "/session"
			s.session(w, r, u)
			return
		}
		if u.ID == "" {
			http.Error(w, "登录已失效，请重新登录", 401)
			return
		}
		if knownModule && rest == "session/accounts" {
			r.Pattern = api + "/session/accounts"
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				http.Error(w, "账号清单只支持读取", 405)
			} else if !u.Can("admin") {
				http.Error(w, "仅平台管理员可以查看全部账号", 403)
			} else {
				common.WriteJSON(w, s.config.Users)
			}
			return
		}
		if knownModule && (rest == "session/active" || strings.HasPrefix(rest, "session/active/")) {
			r.Pattern = api + "/session/active"
			s.activeSessions(w, r, u, rest)
			return
		}
		r.Header.Set("X-PDA-User", u.ID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), directoryKey{}, s.config.Users)))
	})
}
