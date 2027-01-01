/**
 * [INPUT]: 请求内的环境授权目录、统一身份中间件、临时 SQLite、独立 MySQL 与真实会话 Cookie。
 * [OUTPUT]: 核验空目录、范围收窄、八类角色、超级管理员旧快照和降级、开发本人发布入口、本人隔离、临时补列的版本与行限制、授权审计、审批竞争、导出投影和快照撤销。
 * [POS]: PDS 服务端回归用例。通过 overlay 访问认证包，不修改业务库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const requestPath = "pdg/session/requests"
const modelBody = `{"kind":"model","asset":"dim_store","fields":["city"],"row":{"field":"store_id","values":["SH001"]},"reason":"区域核对","days":7}`
const tagBody = `{"kind":"tag","asset":"TAG_PAY_AMT_SUM","reason":"金额对账","days":30}`
const opsBody = `{"kind":"ops","asset":"pre","days":1,"reason":"预发值班"}`

func testCatalogs() map[string]Catalog {
	c := Catalog{Models: map[string]CatalogModel{"dim_store": {Name: "门店", Level: "F2", Fields: []string{"store_id", "city"}}}, Tags: map[string]string{"TAG_PAY_AMT_SUM": "支付金额合计"}}
	return map[string]Catalog{"dev": c, "pre": c, "prod": c}
}

func TestOnlyConfiguredCatalogIsVisible(t *testing.T) {
	cfg := roleConfig()
	delete(cfg.Catalogs, "prod")
	s, err := Open(t.TempDir(), cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cookie := loginRole(t, s, "analyst")
	for _, stage := range cfg.Stages {
		headers := map[string]string{stageHeader: stage}
		w := authRequest(t, s, "GET", "pdg/session", "", cookie, headers, 200)
		var data struct{ Catalog Catalog }
		if json.Unmarshal(w.Body.Bytes(), &data) != nil || (len(data.Catalog.Models) != 0) != (stage != "prod") || (len(data.Catalog.Tags) != 0) != (stage != "prod") {
			t.Fatalf("环境 %s 的授权目录错误", stage)
		}
	}
	for _, body := range []string{modelBody, tagBody} {
		authRequest(t, s, "POST", requestPath, body, cookie, map[string]string{stageHeader: "prod"}, 422)
	}
	if w := authRequest(t, s, "GET", "pdg/session", "", nil, nil, 200); strings.Contains(w.Body.String(), "dim_store") {
		t.Fatal("匿名会话泄漏目录")
	}
	account, err := s.environments["prod"].effective(t.Context(), "analyst", "", 1, []byte(`{"roles":["analyst"],"modules":["PDQ"],"features":["query"],"data":{"models":["dim_store"],"fields":{"dim_store":["city"]},"tags":["TAG_PAY_AMT_SUM"]}}`))
	if err != nil || !account.HasModule("PDQ") || account.Data.Model("dim_store") || len(account.Data.Tags) > 0 {
		t.Fatal("已下架范围不能阻塞登录或继续生效", account, err)
	}
	rule := DataAccess{AllModels: true, Rows: map[string]RowScope{"dim_store": {Field: "removed", Values: []string{"A"}}}}
	s.catalog(t.Context()).restrict(&rule)
	if rule.Model("dim_store") || rule.AllModels {
		t.Fatal("行字段下架不能放宽权限")
	}
}

func roleConfig() Config {
	cfg := Config{Mode: "demo", Catalogs: testCatalogs(), Stages: []string{"dev", "pre", "prod"}}
	for _, role := range []string{"ordinary", "developer", "business", "product", "analyst", "admin", "superadmin", "ops"} {
		cfg.Users = append(cfg.Users, Account{ID: role, Name: role, Roles: []string{role}})
	}
	return cfg
}

func openRoles(t *testing.T, dir string) *Identity {
	t.Helper()
	s, err := Open(dir, roleConfig(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func loginRole(t *testing.T, s *Identity, role string) *http.Cookie {
	t.Helper()
	return authRequest(t, s, "POST", "pdt/session", `{"id":"`+role+`"}`, nil, nil, 200).Result().Cookies()[0]
}

func requestRows(t *testing.T, s *Identity, c *http.Cookie, box string) []requestView {
	t.Helper()
	w := authRequest(t, s, "GET", requestPath+"?box="+box, "", c, nil, 200)
	var rows []requestView
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil {
		t.Fatal(w.Body.String())
	}
	return rows
}

func queueOne(t *testing.T, s *Identity, c *http.Cookie, body string) application {
	t.Helper()
	w := authRequest(t, s, "POST", requestPath, body, c, nil, 200)
	var a application
	if json.Unmarshal(w.Body.Bytes(), &a) != nil || a.ID == "" || a.State != "pending" || len(a.Trail) != 1 || a.Trail[0].Actor != a.Owner {
		t.Fatal(w.Body.String())
	}
	return a
}

func TestEightRoleBoundaries(t *testing.T) {
	s := openRoles(t, t.TempDir())
	if len(profiles) != 8 {
		t.Fatal(profiles)
	}
	for _, u := range s.users {
		t.Run(u.ID, func(t *testing.T) {
			cookie := loginRole(t, s, u.ID)
			unlimited := u.ID == "superadmin"
			if u.Data == nil || u.Data.AllModels != unlimited || u.Data.AllTags != unlimited || len(u.Data.Models)+len(u.Data.Tags)+len(u.Data.Fields)+len(u.Data.Rows) > 0 || u.Data.DLC != unlimited || u.Data.Export != unlimited {
				t.Fatalf("角色默认数据范围不符 %+v", u.Data)
			}
			full := slices.Contains([]string{"developer", "ops", "admin", "superadmin"}, u.ID)
			daily := u.ID == "admin" || u.ID == "superadmin"
			ops := u.ID == "ops" || u.ID == "superadmin"
			if u.HasModule("PDA") != full || u.HasFeature("grant") != daily || u.HasFeature("system") != (u.ID == "superadmin") {
				t.Fatal(u)
			}
			for url, allowed := range map[string]bool{
				"pdq/queries": u.ID != "ordinary", "pdt/catalog": u.ID != "ordinary", "pdd/functions": full, "pdg/workspace": full,
				"pdg/audit": daily, "pdg/releases": daily || u.ID == "developer",
				"pdg/releases/id/approve": daily, "pdg/releases/id/deploy": daily || u.ID == "developer", "pdg/task-policy": u.ID == "superadmin",
			} {
				method := "GET"
				if strings.HasSuffix(url, "/approve") || strings.HasSuffix(url, "/deploy") || strings.HasSuffix(url, "task-policy") {
					method = "POST"
				}
				r := httptest.NewRequest(method, "/api/"+url, nil)
				r.AddCookie(cookie)
				w := httptest.NewRecorder()
				s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if Current(r).ID != u.ID {
						t.Error("身份丢失")
					}
					w.WriteHeader(204)
				})).ServeHTTP(w, r)
				if allowed && w.Code != 204 || !allowed && w.Code != 403 {
					t.Errorf("%s %s = %d", method, url, w.Code)
				}
			}
			for box, allowed := range map[string]bool{"mine": true, "review": daily, "ops": ops, "grants": daily || ops} {
				want := 403
				if allowed {
					want = 200
				}
				authRequest(t, s, "GET", requestPath+"?box="+box, "", cookie, nil, want)
			}
		})
	}
}

func TestDeveloperDeploymentScope(t *testing.T) {
	u := configured(Account{ID: "author", Roles: []string{"developer"}})
	if u.HasFeature("publish") || u.HasFeature("approveRelease") || !u.HasFeature("publishOwn") {
		t.Fatal("开发只能发布本人已获批的单")
	}
	for _, limited := range []Account{
		{Roles: u.Roles, Modules: u.Modules, Features: []string{"develop", "publishOwn"}},
		{Roles: u.Roles, Modules: []string{}, Features: u.Features},
		{Roles: []string{"admin"}, Modules: u.Modules, Features: []string{"pack", "approveRelease"}},
		{Roles: []string{"ops"}, Modules: u.Modules, Features: []string{"operate"}},
	} {
		if limited.HasFeature("publishOwn") || limited.allows("pdg", "releases/id/deploy", "POST") {
			t.Fatalf("授权不完整时仍能发布 %+v", limited)
		}
	}
}

func TestRoleAndFeatureCeilings(t *testing.T) {
	s := openRoles(t, t.TempDir())
	daily, root := loginRole(t, s, "admin"), loginRole(t, s, "superadmin")
	const accounts = "pdg/session/accounts"
	for _, role := range []string{"ops", "admin", "superadmin"} {
		body := `{"id":"test.` + role + `","name":"测试高权限","role":"` + role + `"}`
		authRequest(t, s, "POST", accounts, body, daily, nil, 403)
		authRequest(t, s, "POST", accounts, body, root, nil, 200)
		authRequest(t, s, "PUT", accounts+"/test."+role, "{}", daily, nil, 403)
	}
	authRequest(t, s, "POST", accounts, `{"id":"tester","name":"测试","role":"analyst"}`, daily, nil, 200)
	const prefix = `{"revision":1,"roles":["analyst"],"modules":["PDQ"],`
	for _, tail := range []string{`"features":["publish"],"data":{}}`, `"features":["query","query"],"data":{}}`, `"features":[],"data":{"rows":{"dim_store":{"field":"city","values":["上海"]}}}}`} {
		authRequest(t, s, "PUT", accounts+"/tester", prefix+tail, daily, nil, 400)
	}
	authRequest(t, s, "PUT", accounts+"/tester", `{"revision":1,"roles":["superadmin"],"modules":[],"features":[],"data":{}}`, daily, nil, 403)
	authRequest(t, s, "PUT", accounts+"/tester", prefix+`"features":[],"data":{}}`, daily, nil, 200)
	user := loginRole(t, s, "tester")
	authRequest(t, s, "POST", "pdq/queries", "{}", user, nil, 403)
	authRequest(t, s, "GET", "pdt/models", "", user, nil, 403)
	authRequest(t, s, "PUT", accounts+"/tester", prefix+`"features":["query"],"data":{}}`, daily, nil, 409)
	authRequest(t, s, "PUT", accounts+"/tester", `{"revision":2,"roles":["ordinary"],"modules":[],"features":[],"data":{"models":["dim_store"]}}`, daily, nil, 400)
}

func TestSuperadminAccessFollowsRole(t *testing.T) {
	s := openRoles(t, t.TempDir())
	// 旧配置的超级管理员曾保存受限快照，不得覆盖当前角色的完整权限。
	legacy := []byte(`{"roles":["superadmin"],"modules":["PDQ"],"features":["query"],"data":{"fields":{"dim_store":["city"]}}}`)
	user, err := s.effective(context.Background(), "superadmin", "", 7, legacy)
	if err != nil || user.Revision != 7 || !user.Data.AllTags || !user.Data.AllModels || !user.Data.Field("dim_store", "store_id") ||
		!user.Data.Export || !user.Data.DLC || !user.HasModule("PDT") || !user.HasFeature("elevate") {
		t.Fatal(user, err)
	}
	root := loginRole(t, s, "superadmin")
	const path = "pdg/session/accounts"
	authRequest(t, s, "POST", path, `{"id":"lead","name":"负责人","role":"superadmin"}`, root, nil, 200)
	for _, stage := range []string{"dev", "pre", "prod"} {
		u, err := s.Effective(context.Background(), stage, "lead")
		if err != nil || !u.Data.AllTags || !u.Data.AllModels || len(u.Data.Rows)+len(u.Data.Fields) != 0 {
			t.Fatal(stage, u, err)
		}
	}
	save := func(role string, data *DataAccess, status int) {
		t.Helper()
		raw, err := json.Marshal(map[string]any{"revision": 1, "roles": []string{role}, "modules": profiles[role].Modules, "data": data})
		if err != nil {
			t.Fatal(err)
		}
		authRequest(t, s, "PUT", path+"/lead", string(raw), root, nil, status)
	}
	save("superadmin", emptyData(), 400)
	save("admin", user.Data, 400)
	save("admin", emptyData(), 200)
	for _, stage := range []string{"dev", "pre", "prod"} {
		u, err := s.Effective(context.Background(), stage, "lead")
		if err != nil || u.Data.AllTags || u.Data.AllModels || u.Data.Export || u.Data.DLC || u.HasFeature("elevate") ||
			u.HasFeature("system") || u.HasFeature("approveOps") || !u.HasFeature("grant") || !u.HasFeature("publish") || !u.HasFeature("audit") {
			t.Fatal(stage, u, err)
		}
	}
}

func TestSameAccessKeepsRevision(t *testing.T) {
	s := openRoles(t, t.TempDir())
	actor := loginRole(t, s, "admin")
	const url = "pdg/session/accounts/product"
	const grant = `{"revision":0,"roles":["product"],"modules":["PDT","PDQ"],"features":["query"],"data":{"models":["dim_store"],"fields":{"dim_store":["city","store_id"]},"rows":{"dim_store":{"field":"store_id","values":["SH001","HZ002"]}}}}`
	authRequest(t, s, "PUT", url, grant, actor, nil, 200)
	equivalent := strings.NewReplacer(`"revision":0`, `"revision":1`, `"city","store_id"`, `"store_id","city"`, `"SH001","HZ002"`, `"HZ002","SH001"`).Replace(grant)
	authRequest(t, s, "PUT", url, equivalent, actor, nil, 200)
	authRequest(t, s, "PUT", url, grant, actor, nil, 409)
	authRequest(t, s, "PUT", url, strings.Replace(equivalent, "HZ002", "NJ003", 1), actor, nil, 200)
	user, err := s.lookup(context.Background(), "product")
	if err != nil || user.Revision != 2 || !slices.Contains(user.Data.Rows["dim_store"].Values, "NJ003") {
		t.Fatal("等价保存保留版本，实际改行权限才生成新版本", user, err)
	}
}

func TestApplicationScopeAndDecision(t *testing.T) {
	dir := t.TempDir()
	s := openRoles(t, dir)
	member, other := loginRole(t, s, "analyst"), loginRole(t, s, "developer")
	reviewer, ops := loginRole(t, s, "admin"), loginRole(t, s, "ops")
	authRequest(t, s, "POST", requestPath, modelBody, loginRole(t, s, "ordinary"), nil, 422)
	for _, body := range []string{modelBody, tagBody, opsBody} {
		authRequest(t, s, "POST", requestPath, body, ops, nil, 403)
	}
	for _, bad := range []string{
		strings.Replace(modelBody, "city", "invalid", 1),
		strings.Replace(modelBody, "dim_store", "missing", 1),
		strings.Replace(modelBody, "SH001", "", 1),
		strings.Replace(modelBody, `["city"]`, "[]", 1),
		strings.Replace(modelBody, "区域核对", " ", 1),
		strings.Replace(tagBody, "TAG_PAY_AMT_SUM", "bad code", 1),
		strings.Replace(tagBody, "TAG_PAY_AMT_SUM", "TAG_NOT_FOUND", 1),
		strings.Replace(tagBody, "30", "365", 1),
		strings.Replace(tagBody, "tag", "export", 1),
		opsBody,
	} {
		authRequest(t, s, "POST", requestPath, bad, member, nil, 422)
	}
	a := queueOne(t, s, member, modelBody)
	authRequest(t, s, "POST", requestPath, modelBody, member, nil, 409)
	if len(requestRows(t, s, other, "mine")) != 0 || len(requestRows(t, s, ops, "ops")) != 0 {
		t.Fatal("跨账号或跨队列读取")
	}
	rows := requestRows(t, s, member, "mine")
	if len(rows) != 1 || !slices.Equal(rows[0].Actions, []string{"withdraw"}) || len(rows[0].Handlers) != 2 {
		t.Fatal(rows)
	}
	path := requestPath + "/" + a.ID
	for _, cookie := range []*http.Cookie{member, ops, other} {
		authRequest(t, s, "POST", path+"/approve", "{}", cookie, nil, 403)
	}
	authRequest(t, s, "POST", path+"/reject", "{}", reviewer, nil, 422)
	authRequest(t, s, "POST", path+"/approve", `{"comment":"核对字段"}`, reviewer, nil, 200)
	authRequest(t, s, "POST", path+"/approve", "{}", reviewer, nil, 409)
	authRequest(t, s, "POST", requestPath, modelBody, member, nil, 422)
	// 保存相同的常规授权不能撤销当前已获批的临时权限。
	authRequest(t, s, "PUT", "pdg/session/accounts/analyst", `{"revision":0,"roles":["analyst"],"modules":["PDQ","PDT"],"features":["query"],"data":{"fields":{},"rows":{}}}`, reviewer, nil, 200)
	second := openRoles(t, dir)
	ctx := context.Background()
	u, err := second.liveAccount(ctx, "analyst")
	if err != nil || !u.Data.Field("dim_store", "city") || u.Data.Field("dim_store", "store_id") || !slices.Equal(u.Data.Rows["dim_store"].Values, []string{"SH001"}) || u.Expires <= 0 {
		t.Fatal(u, err)
	}
	if base, _ := second.lookup(ctx, u.ID); base.Data.Model("dim_store") {
		t.Fatal("临时授权写入固定策略")
	}
	authRequest(t, s, "POST", path+"/revoke", "{}", reviewer, nil, 422)
	authRequest(t, s, "POST", path+"/revoke", `{"comment":"用途变更"}`, reviewer, nil, 200)
	if v, err := second.liveAccount(ctx, u.ID); err != nil || v.Scope == u.Scope || v.Data.Model("dim_store") {
		t.Fatal(v, err)
	}
	grants := requestRows(t, s, reviewer, "grants")
	if len(grants) != 1 || grants[0].State != "revoked" || len(grants[0].Trail) != 3 || grants[0].Trail[1].Actor != "admin" {
		t.Fatal(grants)
	}
	next := queueOne(t, s, member, modelBody)
	authRequest(t, s, "POST", requestPath+"/"+next.ID+"/withdraw", "{}", member, nil, 200)
	last := queueOne(t, s, member, modelBody)
	authRequest(t, s, "POST", requestPath+"/"+last.ID+"/reject", `{"comment":"范围过大"}`, reviewer, nil, 200)
	self := queueOne(t, s, reviewer, tagBody)
	authRequest(t, s, "POST", requestPath+"/"+self.ID+"/approve", "{}", reviewer, nil, 403)
	if len(requestRows(t, s, member, "mine")) != 3 {
		t.Error("本人申请历史错误")
	}
}

func TestRequestAdditionalFields(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin := loginRole(t, s, "admin")
	const grant = `{"revision":0,"roles":["analyst"],"modules":["PDQ"],"features":["query"],"data":{"models":["dim_store"],"fields":{"dim_store":["city"]},"rows":{"dim_store":{"field":"store_id","values":["SH001"]}}}}`
	authRequest(t, s, "PUT", "pdg/session/accounts/analyst", grant, admin, nil, 200)
	member := loginRole(t, s, "analyst")
	const body = `{"kind":"model","asset":"dim_store","fields":["store_id"],"reason":"门店核对","days":7}`
	for _, invalid := range []string{
		strings.Replace(body, "store_id", "city", 1),
		strings.Replace(body, "store_id", "unknown", 1),
		strings.Replace(body, `["store_id"]`, `[]`, 1),
		strings.Replace(body, `"days":7`, `"days":7,"row":{"field":"city","values":["北京"]}`, 1),
	} {
		authRequest(t, s, "POST", requestPath, invalid, member, nil, 422)
	}
	authRequest(t, s, "POST", requestPath, strings.Replace(body, `"days":7`, `"days":7,"fieldOnly":false`, 1), member, nil, 400)
	check := func(allowed bool) Account {
		t.Helper()
		u, err := s.liveAccount(t.Context(), "analyst")
		rule := u.Data.Rows["dim_store"]
		if err != nil || !u.Data.Field("dim_store", "city") || u.Data.Field("dim_store", "store_id") != allowed ||
			rule.Field != "store_id" || !slices.Equal(rule.Values, []string{"SH001"}) || u.Data.Export || u.Data.DLC {
			t.Fatal("补列改变了原授权范围", u.Data, err)
		}
		return u
	}
	a := queueOne(t, s, member, body)
	if !a.FieldOnly || a.Row != nil {
		t.Fatal(a)
	}
	authRequest(t, s, "POST", requestPath, body, member, nil, 409)
	before := check(false)
	path := requestPath + "/" + a.ID
	authRequest(t, s, "POST", path+"/approve", "{}", member, nil, 403)
	authRequest(t, s, "POST", path+"/approve", "{}", admin, nil, 200)
	approved := check(true)
	if before.Scope == approved.Scope || before.Revision != approved.Revision {
		t.Fatal("补列未隔离旧快照")
	}
	base, err := s.lookup(t.Context(), "analyst")
	if err != nil || base.Data.Field("dim_store", "store_id") {
		t.Fatal("临时字段写入永久权限", err)
	}
	authRequest(t, s, "POST", path+"/revoke", `{"comment":"核对结束"}`, admin, nil, 200)
	if check(false).Scope == approved.Scope {
		t.Fatal("回收字段后旧快照仍有效")
	}
	pending := queueOne(t, s, member, body)
	changed := strings.NewReplacer(`"revision":0`, `"revision":1`, "SH001", "HZ002").Replace(grant)
	authRequest(t, s, "PUT", "pdg/session/accounts/analyst", changed, admin, nil, 200)
	authRequest(t, s, "POST", requestPath+"/"+pending.ID+"/approve", "{}", admin, nil, 409)
	latest, err := s.liveAccount(t.Context(), "analyst")
	if err != nil || latest.Data.Field("dim_store", "store_id") || !slices.Equal(latest.Data.Rows["dim_store"].Values, []string{"HZ002"}) {
		t.Fatal("旧补列申请改变了新版本的授权范围", latest.Data, err)
	}
}

func TestOperationsGrantExpiryAndIsolation(t *testing.T) {
	s := openRoles(t, t.TempDir()).environments["pre"]
	dev, admin, ops := loginRole(t, s, "developer"), loginRole(t, s, "admin"), loginRole(t, s, "ops")
	for _, bad := range []string{strings.Replace(opsBody, "pre", "dev", 1), strings.Replace(opsBody, "pre", "test", 1), strings.Replace(opsBody, "1", "30", 1)} {
		authRequest(t, s, "POST", requestPath, bad, dev, nil, 422)
	}
	a := queueOne(t, s, dev, opsBody)
	if len(requestRows(t, s, admin, "review")) != 0 || len(requestRows(t, s, ops, "ops")) != 1 {
		t.Fatal("运维与日常审批混用")
	}
	path := requestPath + "/" + a.ID
	authRequest(t, s, "POST", path+"/approve", "{}", admin, nil, 403)
	authRequest(t, s, "POST", path+"/approve", "{}", ops, nil, 200)
	row := requestRows(t, s, dev, "mine")[0]
	u := s.users["developer"]
	scope := applyGrants(u, []application{row.application}, row.Until-1)
	if !scope.CanOperate("pre") || scope.CanOperate("prod") || scope.HasFeature("publish") || scope.HasFeature("approveRelease") {
		t.Fatal(scope)
	}
	if applyGrants(u, []application{row.application}, row.Until).CanOperate("pre") {
		t.Fatal("到期临界仍可运维")
	}
	authRequest(t, s, "POST", path+"/revoke", `{"comment":"值班结束"}`, ops, nil, 200)
	if v, err := s.liveAccount(context.Background(), "developer"); err != nil || v.CanOperate("pre") {
		t.Fatal(v, err)
	}
}

func TestAccessAuditAndContacts(t *testing.T) {
	s := openRoles(t, t.TempDir())
	root, admin, user := loginRole(t, s, "superadmin"), loginRole(t, s, "admin"), loginRole(t, s, "business")
	const prefix = "pdg/session"
	const audit = prefix + "/access-audit"
	for _, cookie := range []*http.Cookie{user, loginRole(t, s, "ops")} {
		authRequest(t, s, "GET", audit, "", cookie, nil, 403)
	}
	authRequest(t, s, "GET", audit, "", nil, nil, 401)
	authRequest(t, s, "POST", audit, "{}", root, nil, 405)
	authRequest(t, s, "GET", audit+"?page=0", "", root, nil, 400)
	authRequest(t, s, "GET", audit+"?actor=%24%25", "", root, nil, 400)
	authRequest(t, s, "POST", prefix+"/accounts", `{"id":"audit.user","name":"第二管理员","role":"admin"}`, root, nil, 200)
	contacts := func(want bool) {
		w := authRequest(t, s, "GET", prefix, "", user, nil, 200)
		var data struct{ AccessContacts []string }
		if json.Unmarshal(w.Body.Bytes(), &data) != nil || slices.Contains(data.AccessContacts, "第二管理员") != want {
			t.Fatal(w.Body.String())
		}
	}
	contacts(true)
	authRequest(t, s, "PUT", prefix+"/accounts/audit.user", `{"revision":1,"roles":["analyst"],"modules":["PDQ"],"features":["query"],"data":{"models":["dim_store"],"fields":{"dim_store":["city"]},"rows":{"dim_store":{"field":"store_id","values":["HIDDEN_VALUE"]}}}}`, root, nil, 200)
	contacts(false)
	checkAudit(t, s, admin, "audit.user", "superadmin")
	w := authRequest(t, s, "GET", audit+"?actor=admin", "", root, nil, 200)
	if strings.Contains(w.Body.String(), "audit.user") {
		t.Fatal("未按操作者过滤")
	}
}

func checkAudit(t *testing.T, s *Identity, c *http.Cookie, id, actor string) {
	t.Helper()
	w := authRequest(t, s, "GET", "pdq/session/access-audit?account="+id+"&actor="+actor, "", c, nil, 200)
	var out struct {
		Entries []accessRecord
		Next    bool
	}
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Next || len(out.Entries) != 2 || out.Entries[0].Revision != 2 || out.Entries[1].Revision != 1 || out.Entries[0].At <= 0 ||
		!slices.Contains(out.Entries[0].Changes, "模型") || strings.Contains(w.Body.String(), "HIDDEN_VALUE") || strings.Contains(w.Body.String(), "password") {
		t.Fatal(w.Body.String())
	}
}

func TestLegacyRoleCeiling(t *testing.T) {
	cfg := roleConfig()
	cfg.Users = append(cfg.Users, Account{ID: "legacy", Name: "原审批人", Roles: []string{"reviewer"}})
	s, err := Open(t.TempDir(), cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, old := range []string{"reviewer", "admin"} {
		u, err := s.effective(t.Context(), "legacy", "", 1, []byte(`{"roles":["`+old+`"],"modules":["PDS","PDG"],"data":{}}`))
		if err != nil || u.HasFeature("grant") || u.HasFeature("publish") || !u.HasFeature("approveRelease") {
			t.Fatal(u, err)
		}
	}
	root := loginRole(t, s, "superadmin")
	authRequest(t, s, "PUT", "pdg/session/accounts/legacy", `{"revision":0,"roles":["admin"],"modules":["PDG"],"features":["grant"],"data":{}}`, root, nil, 400)
	u, err := s.effective(t.Context(), "ordinary", "", 1, []byte(`{"roles":["developer"],"modules":["PDQ"],"data":{"models":["dim_store"]}}`))
	if err != nil || u.HasModule("PDQ") || u.Data.Model("dim_store") {
		t.Fatal(u, err)
	}
	for _, roles := range [][]string{{"developer", "viewer"}, {"developer", "reviewer"}, {"publisher", "reviewer"}} {
		a := configured(Account{ID: "test", Managed: true, Roles: roles})
		p := accessPolicy{Roles: a.Roles, Modules: a.Modules, Features: a.Features, Data: a.Data}
		if p.validate(a, s.catalog(t.Context())) != nil || a.HasFeature("grant") || a.HasFeature("system") {
			t.Fatal(a)
		}
	}
}

func TestExportGrantSnapshot(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin, user, other := loginRole(t, s, "admin"), loginRole(t, s, "product"), loginRole(t, s, "analyst")
	const data = `{"columns":[1],"format":"CSV","reason":"门店核对"}`
	run := func(body string, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/pdq/queries/result/exports", strings.NewReader(body))
		r.AddCookie(user)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			QueueExport(w, r, "result", []string{"city", "store_id"}, [][]any{{"HIDDEN_CITY", "SH001"}})
		})).ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("导出申请 %d %s", w.Code, w.Body.String())
		}
		return w
	}
	run(data, 403)
	authRequest(t, s, "PUT", "pdg/session/accounts/product", `{"revision":0,"roles":["product"],"modules":["PDQ"],"features":["query"],"data":{"models":["dim_store"],"export":true}}`, admin, nil, 200)
	for _, columns := range []string{"[]", "[1,1]", "[-1]", "[2]"} {
		run(strings.Replace(data, "[1]", columns, 1), 422)
	}
	w := run(data, 200)
	var req application
	if json.Unmarshal(w.Body.Bytes(), &req) != nil || req.Until-req.Created != 7*dayMillis || !slices.Equal(req.Fields, []string{"store_id"}) {
		t.Fatal(w.Body.String())
	}
	path := requestPath + "/" + req.ID
	authRequest(t, s, "GET", path+"/download", "", user, nil, 403)
	authRequest(t, s, "POST", path+"/approve", "{}", admin, nil, 200)
	for _, c := range []*http.Cookie{admin, other} {
		authRequest(t, s, "GET", path+"/download", "", c, nil, 403)
	}
	for _, c := range []*http.Cookie{admin, user} {
		body := authRequest(t, s, "GET", requestPath+"?box=mine", "", c, nil, 200).Body.String()
		if strings.Contains(body, "SH001") || strings.Contains(body, "HIDDEN_CITY") {
			t.Fatal("列表返回了业务数据")
		}
	}
	file := authRequest(t, s, "GET", path+"/download", "", user, nil, 200).Body.String()
	if !strings.Contains(file, "SH001") || strings.Contains(file, "HIDDEN_CITY") || strings.Contains(file, "city") {
		t.Fatal(file)
	}
	authRequest(t, s, "PUT", "pdg/session/accounts/product", `{"revision":1,"roles":["product"],"modules":["PDQ"],"features":["query"],"data":{}}`, admin, nil, 200)
	authRequest(t, s, "GET", path+"/download", "", user, nil, 403)
	if requestRows(t, s, user, "mine")[0].State != "invalid" {
		t.Fatal("旧导出仍有效")
	}
	var count int
	if err := s.db.QueryRowContext(context.Background(), s.accountSQL("SELECT COUNT(*)"+requestWhere+"AND export_body IS NOT NULL"), s.config.Mode).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
