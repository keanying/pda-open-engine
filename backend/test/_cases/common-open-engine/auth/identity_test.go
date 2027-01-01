/**
 * [INPUT]: 显式授权目录、临时会话库、独立 MySQL 测试库与并发审批、进程隔离的测试账号和受信网关请求。
 * [OUTPUT]: 验证跨模块复用、身份失效、授权联系人、管理员建号授权、审批候选人、单库并发审批的审计事件、模块与数据边界、角色边界和网关头清除。
 * [POS]: 模拟主入口和独立服务共享会话，不依赖企业身份源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/test/testdb"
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
func TestAdminProvisionsAndRevokes(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Mode: "demo", Catalogs: testCatalogs(), Users: []Account{{ID: "root", Name: "管理员", Roles: []string{"admin"}}}}
	s, err := Open(dir, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	const base = "pdg/session/accounts"
	const body = `{"id":"new","name":"新成员"}`
	login := func(id string) *http.Cookie {
		return authRequest(t, s, "POST", "pdq/session", `{"id":"`+id+`"}`, nil, nil, 200).Result().Cookies()[0]
	}
	admin := login("root")
	authRequest(t, s, "POST", base, body, nil, nil, 401)
	authRequest(t, s, "POST", base, `{"id":"new","name":"用户","roles":["admin"]}`, admin, nil, 400)
	authRequest(t, s, "POST", base, body, admin, map[string]string{"Sec-Fetch-Site": "cross-site"}, 403)
	w := authRequest(t, s, "POST", base, body, admin, nil, 200)
	var a Account
	if json.Unmarshal(w.Body.Bytes(), &a) != nil || !a.Managed || a.Revision != 1 || len(a.Modules) != 0 || a.HasModule("PDQ") || len(a.Roles) != 1 || a.Roles[0] != "ordinary" || a.Data == nil || a.Data.Model("dim_store") || a.Data.Export || a.Data.DLC {
		t.Fatal(w.Body.String())
	}
	authRequest(t, s, "POST", base, body, admin, nil, 409)
	client := login("new")
	session := authRequest(t, s, "GET", "pdq/session", "", client, nil, 200)
	var reply struct {
		AccessContacts []string  `json:"accessContacts"`
		Users          []Account `json:"users"`
	}
	if err := json.Unmarshal(session.Body.Bytes(), &reply); err != nil || len(reply.Users) != 0 ||
		len(reply.AccessContacts) != 1 || reply.AccessContacts[0] != "管理员" {
		t.Fatalf("授权联系人应只展示管理员姓名 %s", session.Body)
	}
	authRequest(t, s, "POST", base, body, client, nil, 403)
	authRequest(t, s, "PUT", base+"/new", "{}", client, nil, 403)
	authRequest(t, s, "PUT", base+"/root", "{}", admin, nil, 403)
	check := func(path string, want int) {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/"+path, nil)
		req.AddCookie(client)
		w := httptest.NewRecorder()
		s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if Current(r).ID != "new" {
				t.Error("账号未绑定")
			}
			w.WriteHeader(204)
		})).ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %d %s", path, w.Code, w.Body)
		}
	}
	check("pdq/queries/options", 403)
	for _, path := range []string{"pdd/list", "pdt/list", "pdg/workspace", "pdg/task-policy", "pdg/releases", "pdg/audit", "pdg/environments"} {
		check(path, 403)
	}
	const grant = `{"revision":1,"roles":["analyst"],"modules":["PDT","PDQ"],"data":{"models":["dim_store"],"fields":{"dim_store":["store_id"]},"rows":{"dim_store":{"field":"store_id","values":["SH001"]}}}}`
	for _, bad := range []string{
		strings.Replace(grant, "analyst", "other", 1),
		strings.Replace(grant, "PDT", "OTHER", 1),
		strings.Replace(grant, "PDT", "PDQ", 1),
		strings.Replace(grant, "store_id", "unknown", 1),
		strings.Replace(grant, "dim_store", "absent", 1),
		strings.Replace(grant, "SH001", "", 1),
	} {
		authRequest(t, s, "PUT", base+"/new", bad, admin, nil, 400)
	}
	authRequest(t, s, "PUT", base+"/new", grant, admin, nil, 200)
	authRequest(t, s, "PUT", base+"/new", grant, admin, nil, 409)
	check("pdt/list", 204)
	check("pdg/releases", 403)
	check("pdg/workspace", 403)
	check("pdq/queries/options", 204)
	authRequest(t, s, "GET", base, "", client, nil, 403)
	authRequest(t, s, "POST", "pdg/releases/preview", "{}", client, nil, 403)
	s.Close()
	s, err = Open(dir, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	check("pdt/list", 204)
	user, err := s.lookup(context.Background(), "new")
	if err != nil || user.Revision != 2 || !user.Data.Field("dim_store", "store_id") || user.Data.Field("dim_store", "city") {
		t.Fatal(user, err)
	}
	authRequest(t, s, "PUT", base+"/new", `{"revision":2,"roles":["ordinary"],"modules":[],"data":{}}`, admin, nil, 200)
	check("pdt/list", 403)
	check("pdg/audit", 403)
}

func TestManagedPlatformPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("test-only"), 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PDA_TEST_HASH", string(hash))
	dir := t.TempDir()
	cfg := Config{Mode: "platform", Users: []Account{{ID: "root", Name: "管理员", Roles: []string{"admin"}, HashEnv: "PDA_TEST_HASH"}}}
	s, err := Open(dir, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const path = "pdq/session"
	admin := authRequest(t, s, "POST", path, `{"id":"root","password":"test-only"}`, nil, nil, 200).Result().Cookies()[0]
	authRequest(t, s, "POST", path+"/accounts", `{"id":"lee","name":"李"}`, admin, nil, 400)
	authRequest(t, s, "POST", path+"/accounts", `{"id":"lee","name":"李","password":"secret-test"}`, admin, nil, 200)
	authRequest(t, s, "POST", path, `{"id":"lee","password":"wrong"}`, nil, nil, 401)
	authRequest(t, s, "POST", path, `{"id":"lee","password":"secret-test"}`, nil, nil, 200)
	cfg.Mode = "demo"
	other, err := Open(dir, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	authRequest(t, other, "POST", path, `{"id":"lee"}`, nil, nil, 401)
}

// 验证真实迁移后的账号、口令和授权版本。两个服务同时写同一版本只能成功一次。
func TestMySQLManagedAccounts(t *testing.T) {
	pool, name := testdb.Open(t, "PDA_TEST_PDS_DATABASE")
	ctx := context.Background()
	db, err := storage.Open(ctx, pool, name)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("test-only"), 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PDA_TEST_HASH", string(hash))
	cfg := Config{Mode: "platform", Catalogs: testCatalogs(), Users: []Account{{ID: "director", Name: "测试管理员", Roles: []string{"admin"}, HashEnv: "PDA_TEST_HASH"}}}
	open := func() *Identity {
		t.Helper()
		s, err := OpenWithStore("", cfg, false, db)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		return s
	}
	s := open()
	const path = "pdg/session"
	admin := authRequest(t, s, "POST", path, `{"id":"director","password":"test-only"}`, nil, nil, 200).Result().Cookies()[0]
	authRequest(t, s, "POST", path+"/accounts", `{"id":"analyst.1","name":"数据分析","password":"test-pass"}`, admin, nil, 200)
	other := open()
	login := authRequest(t, other, "POST", "pdq/session", `{"id":"analyst.1","password":"test-pass"}`, nil, nil, 200)
	member := login.Result().Cookies()[0]
	authRequest(t, other, "GET", "pdt/models", "", member, nil, 403)
	u, err := other.lookup(ctx, "analyst.1")
	if err != nil || u.Name != "数据分析" || u.Revision != 1 || u.HasModule("PDQ") {
		t.Fatal(u, err)
	}
	u = configured(Account{ID: u.ID, Name: u.Name, Revision: u.Revision, Managed: true, Roles: []string{"analyst"}})
	u.Data = &DataAccess{Models: []string{"dim_store"}}
	u.Revision++
	results := make(chan error, 2)
	for _, service := range []*Identity{s, other} {
		go func(u Account) { results <- service.savePolicy(ctx, "director", &u, false, nil) }(u)
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, errConflict) {
		t.Fatalf("并发更新结果 %v / %v", first, second)
	}
	now := authRequest(t, s, "GET", path, "", member, nil, 200)
	var session struct{ User Account }
	if json.Unmarshal(now.Body.Bytes(), &session) != nil || session.User.Revision != 2 || !session.User.HasModule("PDT") ||
		session.User.Data == nil || !session.User.Data.Model("dim_store") {
		t.Fatal(now.Body.String())
	}
	users, err := s.directory(ctx)
	if err != nil || len(users) != 2 || users[1].Revision != 2 {
		t.Fatal(users, err)
	}
	checkAudit(t, other, admin, "analyst.1", "director")
	a := queueOne(t, other, member, tagBody)
	authRequest(t, s, "POST", requestPath, tagBody, member, nil, 409)
	decisions := make(chan int, 2)
	for _, service := range []*Identity{s, other} {
		go func() {
			r := httptest.NewRequest("POST", "/api/"+requestPath+"/"+a.ID+"/approve", strings.NewReader("{}"))
			r.Header.Set("Content-Type", "application/json")
			r.AddCookie(admin)
			w := httptest.NewRecorder()
			service.Wrap("/api", http.NotFoundHandler()).ServeHTTP(w, r)
			decisions <- w.Code
		}()
	}
	c1, c2 := <-decisions, <-decisions
	if (c1 != 200 || c2 != 409) && (c1 != 409 || c2 != 200) {
		t.Fatalf("并发审批结果 %d / %d", c1, c2)
	}
	if events := auditPage(t, s, admin, s.stage, "?key="+a.ID).Entries; len(events) != 2 || events[0].Action != "approve" || events[1].Action != "submit" {
		t.Fatal("并发审批只能记录一次成功", events)
	}
	live, err := other.liveAccount(ctx, "analyst.1")
	if err != nil || len(live.Data.Tags) != 1 || live.Data.Tags[0] != a.Asset {
		t.Fatal(live, err)
	}
	authRequest(t, s, "POST", requestPath+"/"+a.ID+"/revoke", `{"comment":"核对完成"}`, admin, nil, 200)
	if live, err = other.liveAccount(ctx, live.ID); err != nil || len(live.Data.Tags) != 0 || !live.Data.Model("dim_store") {
		t.Fatal(live, err)
	}
}
