/**
 * [INPUT]: 独立实例或同实例的隔离账号、同一登录会话和多个环境下的业务请求。
 * [OUTPUT]: 验证全站基础角色、环境授权、申请与历史归属、账号切换与无效环境拒绝。
 * [POS]: 通过统一身份入口测试。不依赖浏览器或云端实例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/test/testdb"
)

func TestEnvironmentSession(t *testing.T) {
	c := roleConfig()
	c.Stages = []string{"pre", "prod"}
	s, err := Open(t.TempDir(), c, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for stage, env := range s.environments {
		if _, err = env.directory(context.Background()); err != nil {
			t.Fatal(stage, err)
		}
		if _, err = env.liveAccount(context.Background(), "admin"); err != nil {
			t.Fatal(stage, err)
		}
	}
	token := loginRole(t, s, "admin")
	for _, module := range []string{"pdg", "pdq", "pdd", "pdt", "pdk"} {
		for _, stage := range []string{"pre", "prod"} {
			w := authRequest(t, s, "GET", module+"/session", "", token, map[string]string{stageHeader: stage}, 200)
			var info struct {
				User                         Account
				Stages                       []string
				Environment, Editor, Runtime string
			}
			if err = json.Unmarshal(w.Body.Bytes(), &info); err != nil || info.User.ID != "admin" || info.Environment != stage || len(info.Stages) != 2 || info.Editor != "pre" || info.Runtime != "pre" || w.Header().Get(stageHeader) != stage {
				t.Fatal(module, stage, err, info)
			}
		}
	}
	for _, stages := range [][]string{{"dev"}, {""}, {"pda_prod"}, {"pre", "prod"}, {"prod,pre"}} {
		req := httptest.NewRequest("GET", "/api/pdq/session", nil)
		req.AddCookie(token)
		for _, stage := range stages {
			req.Header.Add(stageHeader, stage)
		}
		w := httptest.NewRecorder()
		s.Wrap("/api", http.NotFoundHandler()).ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatalf("无效环境 %v 未被拒绝 %d", stages, w.Code)
		}
	}
}

func TestLegacyRequestsByEnvironment(t *testing.T) {
	dir := t.TempDir()
	conf := roleConfig()
	conf.Stages = []string{"dev"}
	s, err := Open(dir, conf, false)
	if err != nil {
		t.Fatal(err)
	}
	// 构造旧版单表。预发采用开发职责时不能继承旧的通用申请。
	_, err = s.db.Exec(`ALTER TABLE main.src_opr_pds_request_dev_f RENAME TO src_opr_pds_request_f;
	INSERT INTO main.src_opr_pds_request_f VALUES
	('demo','a','developer',0,'ops',NULL,'pending','{"id":"a","asset":"pre"}',1,0,NULL),
	('demo','b','developer',0,'model',NULL,'pending','{"id":"b","asset":"dim_store"}',1,0,NULL)`)
	s.Close()
	if err != nil {
		t.Fatal(err)
	}
	for _, enabled := range [][]string{{"pre", "prod"}, {"dev", "pre", "prod"}, {"dev", "pre", "prod"}} {
		conf.Stages = enabled
		s, err = Open(dir, conf, false)
		if err != nil {
			t.Fatal(err)
		}
		for stage, env := range s.environments {
			rows, e := env.readRequests(context.Background(), "AND account_id=?", "developer")
			id := map[string]string{"dev": "b", "pre": "a"}[stage]
			if e != nil || (id == "" && len(rows) != 0) || (id != "" && (len(rows) != 1 || rows[0].ID != id)) {
				s.Close()
				t.Fatalf("历史申请归属不符 %s %v %v", stage, rows, e)
			}
		}
		s.Close()
	}
}

func TestLocalEnvironmentGrants(t *testing.T) {
	checkEnvironmentGrants(t, openRoles(t, t.TempDir()))
}

func TestMySQLEnvironmentGrants(t *testing.T) {
	pool, name, names, pools := testdb.Topology(t, "access")
	cfg := roleConfig()
	db, err := storage.OpenInstances(context.Background(), pool, name, cfg.Stages, names, pools)
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenWithStore("", cfg, false, db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	checkEnvironmentGrants(t, s)
}

func checkEnvironmentGrants(t *testing.T, s *Identity) {
	t.Helper()
	admin := loginRole(t, s, "admin")
	dev, pre, prod := map[string]string{stageHeader: "dev"}, map[string]string{stageHeader: "pre"}, map[string]string{stageHeader: "prod"}
	const accounts = "pdg/session/accounts"
	authRequest(t, s, "POST", accounts, `{"id":"writer","name":"业务开发","role":"developer"}`, admin, dev, 200)
	user := loginRole(t, s, "writer")
	read := func(env map[string]string) Account {
		w := authRequest(t, s, "GET", "pdt/session", "", user, env, 200)
		var reply struct{ User Account }
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || reply.User.ID != "writer" {
			t.Fatalf("登录未复用 %s", w.Body)
		}
		return reply.User
	}
	for _, env := range []map[string]string{dev, pre, prod} {
		u := read(env)
		if u.Revision != 1 || !u.HasModule("PDG") || len(u.Data.Models) > 0 {
			t.Fatalf("全站基础角色不符 %+v", u)
		}
	}
	const grant = `{"revision":1,"roles":["developer"],"modules":["PDQ"],"data":{"models":["dim_store"],"fields":{"dim_store":["store_id"]}}}`
	authRequest(t, s, "PUT", accounts+"/writer", grant, admin, dev, 200)
	if u := read(dev); u.Revision != 2 || u.HasModule("PDG") || !slices.Equal(u.Data.Models, []string{"dim_store"}) {
		t.Fatal("开发授权未生效", u)
	}
	if u := read(pre); u.Revision != 1 || !u.HasModule("PDG") || len(u.Data.Models) > 0 {
		t.Fatal("开发授权泄漏到预发", u)
	}
	authRequest(t, s, "POST", requestPath, opsBody, user, prod, 422)
	w := authRequest(t, s, "POST", requestPath, modelBody, user, pre, 200)
	var req application
	if err := json.Unmarshal(w.Body.Bytes(), &req); err != nil || req.ID == "" {
		t.Fatal(w.Body.String())
	}
	other := authRequest(t, s, "GET", requestPath+"?box=mine", "", user, prod, 200)
	var rows []requestView
	if json.Unmarshal(other.Body.Bytes(), &rows) != nil || len(rows) != 0 {
		t.Fatal("生产环境出现预发申请", other.Body.String())
	}
	path := requestPath + "/" + req.ID + "/approve"
	authRequest(t, s, "POST", path, "{}", admin, prod, 404)
	authRequest(t, s, "POST", path, "{}", admin, pre, 200)
	if !slices.Equal(read(pre).Data.Models, []string{"dim_store"}) || len(read(prod).Data.Models) > 0 {
		t.Fatal("临时权限未按环境隔离")
	}
	authRequest(t, s, "PUT", accounts+"/writer", grant, admin, prod, 200)
	if read(prod).Revision != 3 || read(dev).Revision != 2 || read(pre).Revision != 1 {
		t.Fatal("各环境版本应独立生效")
	}
	authRequest(t, s, "PUT", accounts+"/writer", grant, admin, prod, 409)
	authRequest(t, s, "PUT", accounts+"/writer", `{"revision":2,"roles":["analyst"],"modules":["PDT","PDQ"],"data":{}}`, admin, dev, 200)
	for _, env := range []map[string]string{dev, pre, prod} {
		u := read(env)
		if u.Revision != 4 || !slices.Equal(u.Roles, []string{"analyst"}) || u.HasModule("PDG") || len(u.Data.Models) > 0 {
			t.Fatalf("全局角色变化后应清除旧授权 %+v", u)
		}
	}
	// 单环境注销令全站同一会话失效。
	authRequest(t, s, "DELETE", "pdt/session", "", user, pre, 200)
	authRequest(t, s, "GET", requestPath+"?box=mine", "", user, prod, 401)
}
