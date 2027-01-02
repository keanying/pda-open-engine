/**
 * [INPUT]: 共享 MySQL 会话库或离线库、identity 账号与授权目录配置、公共变量读取器、平台登录表单或受信网关注入的用户。日志使用 zerolog。
 * [OUTPUT]: 启动前校验预置账号。校验请求环境。PDD 指标入口与版本路径只使用环境凭据。鉴权前核对跨实例提交并固定环境目录。用环境连接核验授权与申请。登录后提供授权联系人姓名。挂载账号、个人业务记录和申请接口。按环境提供审批人与基线负责人的账号标识和姓名。
 * [POS]: 独立服务与主入口共用会话。向 PDQ 绑定本环境审计与导出入口。审计只使用已验证账号。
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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/config"
	"pda-open-engine/backend/common-open-engine/records"
	"pda-open-engine/backend/common-open-engine/storage"
)

type Account struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Roles           []string    `json:"roles"`
	HashEnv         string      `yaml:"hash_env" json:"-"`
	Features        []string    `yaml:"-" json:"features"`
	OperationStages []string    `yaml:"-" json:"operationStages,omitempty"`
	Scope           string      `yaml:"-" json:"scope,omitempty"`
	Expires         int64       `yaml:"-" json:"accessExpires,omitempty"`
	Modules         []string    `yaml:"-" json:"modules"`
	Data            *DataAccess `yaml:"-" json:"data"`
	Revision        int64       `yaml:"-" json:"revision"`
	Managed         bool        `yaml:"-" json:"managed"`
}

type Config struct {
	Env           config.Environment `yaml:"-" json:"-"`
	Mode, Storage string
	TTL           int    `yaml:"ttl_minutes"`
	Secure        bool   `yaml:"secure_cookie"`
	GatewayEnv    string `yaml:"gateway_key_env"`
	Users         []Account
	Catalogs      map[string]Catalog
	Stages        []string `yaml:"-" json:"-"`
	Runtime       string   `yaml:"-" json:"-"`
}

type Principal struct {
	Account
	Session string `json:"-"`
}

func (u Principal) Can(feature string) bool {
	if feature == "developer" {
		feature = "develop"
	}
	if feature == "reviewer" {
		feature = "approveRelease"
	}
	if feature == "publisher" {
		feature = "publish"
	}
	return u.HasFeature(feature)
}

type principalKey struct{}
type directoryKey struct{}

// Member 只包含业务页面展示处理人需要的字段。
type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func RoleMembers(r *http.Request, role string) []Member {
	return StageMembers(r, r.Header.Get(stageHeader), role)
}

// StageMembers 仅提供审批链路的候选人。写操作仍按请求环境复核实际权限。
func StageMembers(r *http.Request, stage, role string) []Member {
	directories, _ := r.Context().Value(directoryKey{}).(map[string][]Account)
	users := directories[stage]
	var members []Member
	for _, u := range users {
		if (Principal{Account: u}).Can(role) {
			members = append(members, Member{ID: u.ID, Name: u.Name})
		}
	}
	return members
}

// BaselineOwners 只返回本环境可接收站内消息并查看运维实例的账号。
// 未挂载账号目录时返回 nil，保留单独导入旧运维快照的能力。
func BaselineOwners(r *http.Request, stage string) []Member {
	directories, _ := r.Context().Value(directoryKey{}).(map[string][]Account)
	users, ok := directories[stage]
	if !ok {
		return nil
	}
	result := make([]Member, 0, len(users))
	for _, u := range users {
		if u.HasModule("PDG") && u.HasModule("PDA") {
			result = append(result, Member{ID: u.ID, Name: u.Name})
		}
	}
	return result
}

func Current(r *http.Request) Principal {
	u, _ := r.Context().Value(principalKey{}).(Principal)
	return u
}

func WithPrincipal(r *http.Request, u Principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), principalKey{}, u))
}

type Identity struct {
	// 仅服务启动时绑定。回调返回当前环境下凭据对应的账号。
	ResolveCatalog  func(context.Context, string) (Catalog, error)
	ResolveKey      func(context.Context, string, string) (string, error)
	db              *storage.Database
	config          Config
	users           map[string]Account
	hashes          map[string][]byte
	gateway         string
	mu              *sync.Mutex
	stage           string
	policyDB        *storage.Database
	environments    map[string]*Identity
	failures        map[string][]time.Time
	nextFileCleanup atomic.Int64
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
	if err := c.CheckPasswords(); err != nil {
		return nil, err
	}
	if c.TTL == 0 {
		c.TTL = 480
	}
	if c.TTL < 5 || c.TTL > 1440 || len(c.Users) == 0 {
		return nil, errors.New("统一登录需要账号和 5 至 1440 分钟的有效期")
	}
	if c.Stages == nil {
		c.Stages = []string{"dev", "pre", "prod"}
	}
	stages, runtime, err := config.Stages(c.Stages, c.Runtime)
	if err != nil {
		return nil, err
	}
	c.Stages, c.Runtime = stages, runtime
	for stage, catalog := range c.Catalogs {
		if !slices.Contains([]string{"dev", "pre", "prod"}, stage) {
			return nil, errors.New("identity.catalogs 仅支持 dev、pre、prod")
		}
		if err := catalog.check(stage); err != nil {
			return nil, err
		}
	}
	s := &Identity{config: c, mu: &sync.Mutex{}, users: map[string]Account{}, hashes: map[string][]byte{}, failures: map[string][]time.Time{}}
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
		if _, _, ok := profile(u.Roles); !ok {
			return nil, fmt.Errorf("未知的平台角色组合 %v", u.Roles)
		}
		s.users[u.ID] = configured(u)
		if c.Mode == "platform" {
			s.hashes[u.ID] = []byte(c.Env.Get(u.HashEnv))
		}
	}
	if business != nil {
		s.db = business
		return s.bindEnvironments()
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
	return s.bindEnvironments()
}

// BusinessStore 返回已绑定的环境库。调用方不负责关闭连接。
func (s *Identity) BusinessStore(stage string) *storage.Database {
	if s.environments[stage] == nil {
		return nil
	}
	return s.environments[stage].policyDB
}

// Effective 在每次后台调度和订阅校验时重新读取有效授权。
func (s *Identity) Effective(ctx context.Context, stage, id string) (Account, error) {
	env := s.environments[stage]
	if env == nil || id == "" {
		return Account{}, errors.New("无效环境或账号")
	}
	if err := env.db.EnsureCommitted(ctx); err != nil {
		return Account{}, err
	}
	ctx, err := s.bindCatalog(ctx, stage)
	if err != nil {
		return Account{}, err
	}
	return env.liveAccount(ctx, id)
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
		u, err := s.liveAccount(r.Context(), r.Header.Get("X-PDA-User"))
		return Principal{u, "sso:" + u.ID}, err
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
	if err != nil {
		return Principal{}, err
	}
	u, err := s.liveAccount(r.Context(), uid)
	return Principal{u, key}, err
}

// 对账号限制短时间内的连续失败。未知账号不写入常驻内存。
func (s *Identity) accepts(u Account, password string, hash []byte) bool {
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
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return false
	}
	s.mu.Lock()
	delete(s.failures, u.ID)
	s.mu.Unlock()
	return true
}

func (s *Identity) session(w http.ResponseWriter, r *http.Request, who Principal) {
	w.Header().Set("Cache-Control", "no-store")
	result := map[string]any{"mode": s.config.Mode, "environment": s.stage, "stages": s.config.Stages, "editor": s.config.Stages[0], "runtime": s.config.Runtime, "records": s.db.Partitioned() || !s.db.IsMySQL()}
	if s.config.Mode == "demo" && who.ID == "" && r.Method == http.MethodGet {
		users, err := s.directory(r.Context())
		if err != nil {
			accountError(w, r, err)
			return
		}
		choices := make([]map[string]any, 0, len(users))
		for _, u := range users {
			choices = append(choices, map[string]any{"id": u.ID, "name": u.Name, "roles": u.Roles})
		}
		result["users"] = choices
	}
	if r.Method == "GET" {
		if who.ID != "" {
			result["user"] = who
			if !s.accessContacts(w, r, result, who.Account) {
				return
			}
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
		var err error
		user, err = s.liveAccount(r.Context(), form.ID)
		if err != nil {
			accountError(w, r, err)
			return
		}
		hash, err := s.passwordHash(r.Context(), user)
		if err != nil {
			accountError(w, r, err)
			return
		}
		if !s.accepts(user, form.Password, hash) {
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
		if !s.accessContacts(w, r, result, user) {
			return
		}
	}
	tx, err := s.db.BeginLocal(r.Context(), true)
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

// 普通接口的路径相对于配置的 API 前缀。先限定业务段，再转到 PDD 的固定处理器。
// 不允许动态路径匹配会话、管理路由或被 ServeMux 规范化成其他资源。
var endpointPath = regexp.MustCompile("^v[0-9]+(/[a-zA-Z0-9_-]+)+$")

func (root *Identity) Wrap(api string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, api+"/")
		if path == r.URL.Path {
			next.ServeHTTP(w, r)
			return
		}
		module, rest, _ := strings.Cut(path, "/")
		if module == "pdd" && (rest == "serve" || strings.HasPrefix(rest, "serve/")) {
			http.NotFound(w, r)
			return
		}
		application := module == "pdd" && rest == "invoke"
		if endpointPath.MatchString(path) && len(path) < 256 {
			module, rest, application = "pdd", "serve/"+path, true
			r.URL.Path, r.URL.RawPath = api+"/pdd/"+rest, ""
		}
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
		s, ok := root.environment(w, r)
		if !ok {
			return
		}
		if err := s.db.EnsureCommitted(r.Context()); err != nil {
			log.Error().Err(err).Msg("核对跨实例提交失败")
			http.Error(w, "跨实例数据尚未就绪，请稍后重试", http.StatusServiceUnavailable)
			return
		}
		ctx, err := root.bindCatalog(r.Context(), s.stage)
		if err != nil {
			accountError(w, r, err)
			return
		}
		*r = *r.WithContext(ctx)
		var u Principal
		if application {
			keys := r.Header.Values("xpftkey")
			var account string
			if root.ResolveKey != nil && len(keys) == 1 {
				account, err = root.ResolveKey(r.Context(), s.stage, keys[0])
			}
			if err == nil && account != "" {
				u.Account, err = s.liveAccount(r.Context(), account)
				u.Session = "application"
			}
			if err == nil && u.ID == "" {
				trace := w.Header().Get("X-Request-ID")
				if trace == "" {
					var b [8]byte
					rand.Read(b[:])
					trace = hex.EncodeToString(b[:])
				}
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				common.WriteJSON(w, map[string]any{"code": 4011, "msg": "调用凭据无效", "data": []any{}, "traceId": trace, "schemaVersion": "1.0.0"})
				return
			}
		} else {
			u, err = s.identify(r)
		}
		r.Header.Del("xpftkey")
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
		w.Header().Set("X-PDA-Revision", strconv.FormatInt(u.Revision, 10))
		w.Header().Set("X-PDA-Scope", u.Scope)
		if knownModule && rest == "session/records" && (s.db.Partitioned() || !s.db.IsMySQL()) {
			r.Pattern = api + "/session/records"
			records.Serve(w, r, s.db, records.Scope{Provider: s.config.Mode, Account: u.ID, Stage: s.stage, Modules: u.Modules})
			return
		}
		if knownModule && (rest == "session/requests" || strings.HasPrefix(rest, "session/requests/")) {
			r.Pattern = api + "/session/requests"
			s.requests(w, r, u.Account, rest)
			return
		}
		if module == "pdq" && r.Method == "POST" && (rest == "queries" || strings.HasSuffix(rest, "/exports")) {
			*r = *r.WithContext(context.WithValue(r.Context(), approvalKey{}, s))
		}
		if knownModule && rest == "session/data-audit" {
			r.Pattern = api + "/session/data-audit"
			s.dataAudit(w, r, u.Account)
			return
		}
		if knownModule && rest == "session/access-audit" {
			r.Pattern = api + "/session/access-audit"
			s.accessAudit(w, r, u.Account)
			return
		}
		if knownModule && (rest == "session/accounts" || strings.HasPrefix(rest, "session/accounts/")) {
			r.Pattern = api + "/session/accounts"
			s.accounts(w, r, u, rest)
			return
		}
		if knownModule && (rest == "session/active" || strings.HasPrefix(rest, "session/active/")) {
			r.Pattern = api + "/session/active"
			s.activeSessions(w, r, u, rest)
			return
		}
		if knownModule && !u.allows(module, rest, r.Method) {
			http.Error(w, "无权限访问该模块，请联系平台管理员", 403)
			return
		}
		release := rest == "releases" || strings.HasPrefix(rest, "releases/")
		baselines := rest == "baseline-owners" || r.Method == http.MethodPut && strings.HasPrefix(rest, "workspace/") && strings.HasSuffix(rest, "/ops")
		if module == "pdg" && (release || baselines) {
			// 选择负责人只读当前环境。上线单还需核对相邻环境。
			stages := []string{s.stage}
			if release {
				at := slices.Index(s.config.Stages, s.stage)
				stages = s.config.Stages[at:min(at+2, len(s.config.Stages))]
			}
			directories := make(map[string][]Account, len(stages))
			for _, stage := range stages {
				users, err := s.environments[stage].directory(r.Context())
				if err != nil {
					accountError(w, r, err)
					return
				}
				directories[stage] = users
			}
			*r = *r.WithContext(context.WithValue(r.Context(), directoryKey{}, directories))
		}
		r.Header.Set("X-PDA-User", u.ID)
		next.ServeHTTP(w, r)
	})
}
