/**
 * [INPUT]: 临时会话库、进程隔离的测试账号和受信网关请求。
 * [OUTPUT]: 验证跨模块复用、身份失效、管理员账号目录与审批候选人、角色边界和网关头清除。
 * [POS]: 模拟主入口和独立服务共享会话，不依赖企业身份源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func authRequest(t *testing.T, s *Identity, verb, path, body string, cookie *http.Cookie, headers map[string]string, want int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(verb, "/api/"+path, strings.NewReader(body))
	if cookie != nil {
		r.AddCookie(cookie)
	}
	r.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-PDA-SSO-Key") != "" {
			t.Error("网关密钥被传递至业务层")
		}
		u := Current(r)
		if !strings.HasSuffix(path, "/health") && (u.ID != "test" || !u.Can("developer") || u.Can("publisher") || u.Session == "" || r.Header.Get("X-PDA-User") != u.ID) {
			t.Errorf("未正确传递服务端身份 %q", u.ID)
		}
		w.WriteHeader(204)
	})).ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s 返回 %d，期望 %d", verb, path, w.Code, want)
	}
	if strings.Contains(w.Body.String(), "PDA_TEST_HASH") || strings.Contains(w.Body.String(), "$2a$") {
		t.Fatal("泄露哈希或环境变量名")
	}
	return w
}

func TestPlatformSession(t *testing.T) {
	dir := t.TempDir()
	hash, err := bcrypt.GenerateFromPassword([]byte("test-only"), 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PDA_TEST_HASH", string(hash))
	c := Config{Mode: "platform", Secure: true, Users: []Account{{ID: "test", Name: "测试", HashEnv: "PDA_TEST_HASH", Roles: []string{"developer"}}}}
	open := func() *Identity {
		s, err := Open(dir, c, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		return s
	}
	p := open()
	authRequest(t, p, "GET", "pdg/health", "", nil, nil, 204)
	authRequest(t, p, "GET", "pdg/workspace", "", nil, map[string]string{"X-PDA-User": "test"}, 401)
	const path = "pdg/session"
	const body = `{"id":"test","password":"test-only"}`
	if w := authRequest(t, p, "GET", path, "", nil, nil, 200); strings.Contains(w.Body.String(), "test") {
		t.Fatal("匿名请求获取了平台账号列表")
	}
	authRequest(t, p, "POST", path, body, nil, map[string]string{"Sec-Fetch-Site": "cross-site"}, 403)
	authRequest(t, p, "POST", path, `{"id":"test","password":"wrong"}`, nil, nil, 401)
	w := authRequest(t, p, "POST", path, body, nil, nil, 200)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("应只签发平台会话")
	}
	token := cookies[0]
	if !token.Secure || !token.HttpOnly || token.MaxAge != 480*60 || token.SameSite != http.SameSiteStrictMode || token.Path != "/" || len(token.Value) != 64 {
		t.Fatal("会话属性错误")
	}
	var count int
	if err := p.db.QueryRow("SELECT count(*) FROM sessions WHERE token=?", token.Value).Scan(&count); err != nil || count != 0 {
		t.Fatal("不能在库中保存会话明文", err)
	}
	other := open()
	authRequest(t, other, "GET", "pdq/queries/options", "", token, map[string]string{"X-PDA-User": "other"}, 204)
	authRequest(t, other, "GET", "pdg/workspace", "", token, map[string]string{"X-PDA-Account": "different"}, 401)
	authRequest(t, p, "GET", "pdg/workspace", "", token, map[string]string{"X-PDA-Environment": "prod"}, 204)
	second := authRequest(t, other, "POST", path, body, nil, nil, 200).Result().Cookies()[0]
	devices := authRequest(t, p, "GET", "pdg/session/active", "", token, nil, 200)
	var active []activeSession
	if err := json.Unmarshal(devices.Body.Bytes(), &active); err != nil || len(active) != 2 {
		t.Fatal("会话列表缺少设备", err)
	}
	for _, row := range active {
		endpoint := "pdg/session/active/" + row.ID
		if row.Current {
			authRequest(t, p, "DELETE", endpoint, "", token, nil, 409)
		} else {
			authRequest(t, p, "DELETE", endpoint, "", token, nil, 200)
			authRequest(t, other, "GET", "pdg/workspace", "", second, nil, 401)
		}
	}
	authRequest(t, other, "GET", "pdg/workspace", "", token, nil, 204)
	authRequest(t, other, "DELETE", "pdq/session", "", token, nil, 200)
	authRequest(t, p, "GET", "pdg/workspace", "", token, nil, 401)
	token = authRequest(t, p, "POST", path, body, nil, nil, 200).Result().Cookies()[0]
	if _, err := p.db.Exec("UPDATE sessions SET expires=0"); err != nil {
		t.Fatal(err)
	}
	authRequest(t, other, "GET", "pdg/workspace", "", token, nil, 401)
}

func TestIdentityModes(t *testing.T) {
	c := Config{Mode: "demo", Users: []Account{{ID: "test", Name: "测试", Roles: []string{"developer"}}}}
	dir := t.TempDir()
	if _, err := Open(dir, c, true); err == nil {
		t.Fatal("演示账号不应开启云执行")
	}
	c.Mode = "platform"
	if _, err := Open(dir, c, false); err == nil {
		t.Fatal("无密码哈希应拒绝启动")
	}
	c.Mode = "gateway"
	c.GatewayEnv = "PDA_TEST_GATEWAY"
	t.Setenv(c.GatewayEnv, "")
	if _, err := Open(dir, c, false); err == nil {
		t.Fatal("无网关配置应拒绝启动")
	}
	key := strings.Repeat("x", 32)
	t.Setenv(c.GatewayEnv, key)
	s, err := Open(dir, c, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	headers := map[string]string{"X-PDA-User": "test"}
	authRequest(t, s, "GET", "pdg/workspace", "", nil, headers, 401)
	headers["X-PDA-SSO-Key"] = key
	authRequest(t, s, "GET", "pdg/workspace", "", nil, headers, 204)
	authRequest(t, s, "POST", "pdg/session", "{}", nil, headers, 405)
	headers["X-PDA-User"] = "unregistered"
	authRequest(t, s, "GET", "pdg/workspace", "", nil, headers, 401)
}

func TestAccountDirectory(t *testing.T) {
	c := Config{Mode: "demo", Users: []Account{
		{ID: "director", Name: "管理员", Roles: []string{"admin"}, HashEnv: "PDA_TEST_HASH"},
		{ID: "test", Name: "开发", Roles: []string{"developer"}},
	}}
	s, err := Open(t.TempDir(), c, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const path = "pdq/session/accounts"
	authRequest(t, s, "GET", path, "", nil, nil, 401)
	login := func(id string) *http.Cookie {
		w := authRequest(t, s, "POST", "pdg/session", `{"id":"`+id+`"}`, nil, nil, 200)
		return w.Result().Cookies()[0]
	}
	authRequest(t, s, "GET", path, "", login("test"), nil, 403)
	admin := login("director")
	authRequest(t, s, "PUT", path, "{}", admin, nil, 405)
	w := authRequest(t, s, "GET", path, "", admin, nil, 200)
	if strings.Contains(w.Body.String(), "PDA_TEST_HASH") {
		t.Fatal("账号目录不应带出口令配置")
	}
	var rows []Account
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != 2 || rows[0].ID != "director" || rows[1].ID != "test" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("账号目录与统一身份配置不符")
	}
}

func TestRoleMembers(t *testing.T) {
	cfg := Config{Mode: "demo", Users: []Account{
		{ID: "test", Name: "开发", Roles: []string{"developer"}},
		{ID: "review", Name: "审批人", Roles: []string{"reviewer"}},
	}}
	s, err := Open(t.TempDir(), cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	login := authRequest(t, s, "POST", "pdg/session", `{"id":"test"}`, nil, nil, 200)
	req := httptest.NewRequest("GET", "/api/pdg/releases", nil)
	req.AddCookie(login.Result().Cookies()[0])
	w := httptest.NewRecorder()
	s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		users := RoleMembers(r, "reviewer")
		if len(users) != 1 || users[0] != (Member{ID: "review", Name: "审批人"}) || len(RoleMembers(r, "publisher")) != 0 {
			t.Fatal("未按目标角色提供可处理人", users)
		}
		w.WriteHeader(204)
	})).ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatalf("未进入业务接口 %d", w.Code)
	}
}
