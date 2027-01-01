/**
 * [INPUT]: 临时只读数据文件、分环境账号、真实认证中间件、普通 API 和指标路由。
 * [OUTPUT]: 为开发者、运维和管理员复用真实 HTTP 测试环境。验证本体变更、审计隔离、任务共用批次、发布快照、订阅、调度去重、批次更新、撤销与跨环境隔离。
 * [POS]: 从 HTTP 登录进入，不绕过 PDS，不需要外部数仓。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	"pda-open-engine/backend/common-open-engine/auth"
)

type metricClient struct {
	t          *testing.T
	handler    http.Handler
	stage, key string
	cookie     *http.Cookie
}

func setupMetrics(t *testing.T, sourceSQL string, catalog auth.Catalog) (*metricClient, *sql.DB, Runtime) {
	t.Helper()
	base := t.TempDir()
	file := filepath.Join(base, "rows.db")
	source, err := driver.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { source.Close() })
	if _, err = source.Exec(sourceSQL); err != nil {
		t.Fatal(err)
	}
	cfg := auth.Config{Mode: "demo", Stages: []string{"dev", "pre"}, Users: []auth.Account{
		{ID: "admin", Name: "管理员", Roles: []string{"superadmin"}}, {ID: "alice", Name: "开发者", Roles: []string{"developer"}},
		{ID: "maintainer", Name: "运维", Roles: []string{"ops"}},
	}, Catalogs: map[string]auth.Catalog{"dev": catalog}}
	id, err := auth.Open(base, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { id.Close() })
	rt, err := Open(base, map[string]Source{"dev": {File: "rows.db"}}, cfg, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rt.Close)
	id.ResolveKey = rt.Identify
	mux := http.NewServeMux()
	for mod, reg := range map[string]func(*http.ServeMux){"pdt": RegisterPDT, "pdq": RegisterPDQ, "pdd": RegisterPDD} {
		inner := http.NewServeMux()
		reg(inner)
		if mod == "pdd" {
			RegisterEndpoints(inner)
		}
		mux.Handle("/api/"+mod+"/", http.StripPrefix("/api/"+mod, inner))
	}
	handler := id.Wrap("/api", rt.Wrap(mux))
	return &metricClient{t: t, handler: handler, stage: "dev"}, source, rt
}

func (s *metricClient) call(method, path, body string, want int) row {
	t := s.t
	t.Helper()
	req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PDA-Environment", s.stage)
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	if s.key != "" {
		req.Header.Set("xpftkey", s.key)
	}
	w := httptest.NewRecorder()
	s.handler.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s => %d want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	if want != 200 {
		return nil
	}
	if cookies := w.Result().Cookies(); len(cookies) > 0 {
		s.cookie = cookies[0]
	}
	var out row
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestServiceLifecycle(t *testing.T) {
	client, source, rt := setupMetrics(t, `CREATE TABLE payment(store TEXT,channel TEXT,amount INTEGER);
 INSERT INTO payment VALUES('SH001','app',26800),('SH001','web',128000),('B','app',1500);`, auth.Catalog{Models: map[string]auth.CatalogModel{"payment": {Name: "支付", Level: "F2", Fields: []string{"store", "channel", "amount"}}}, Tags: map[string]string{"paid": "实付"}})
	call := client.call
	login := func(name string) { client.cookie = nil; call("POST", "pdg/session", `{"id":"`+name+`"}`, 200) }
	login("admin")
	admin := client.cookie
	policy := `{"revision":0,"roles":["developer"],"modules":["PDD","PDT","PDQ","PDG"],"data":{"allModels":true,"allTags":true,"rows":{"payment":{"field":"store","values":["SH001"]}}}}`
	call("PUT", "pdg/session/accounts/alice", policy, 200)
	login("alice")
	alice := client.cookie
	def := `{"revision":0,"definition":{"code":"paid","model":"payment","field":"amount","aggregate":"SUM","dimensions":{"store":"store","channel":"channel"}}}`
	call("POST", "pdt/metrics", def, 200)
	call("POST", "pdt/metrics", def, 409)
	ask := `{"query":{"metrics":["paid"],"group":["store","channel"]}}`
	call("POST", "pdq/metrics/query", `{"query":{"metrics":["paid"],"versions":{"paid":2}}}`, 409)
	initial := call("POST", "pdq/metrics/query", ask, 200)
	if initial["total"] != float64(2) {
		t.Fatal(initial)
	}
	concept := `{"confirmed":true,"definition":{"code":"outlet","kind":"entity","name":"门店","space":"门店码","meaning":"统一门店编码","bindings":[{"model":"payment","field":"store","space":"门店码"}]}}`
	call("POST", "pdt/metrics/concepts", strings.Replace(concept, "true", "false", 1), 422)
	call("POST", "pdt/metrics/concepts", concept, 200)
	job := `{"code":"daily","name":"门店汇总","mode":"precomputed","query":{"metrics":["paid"],"group":["outlet"],"concepts":{"outlet":1}}}`
	call("POST", "pdt/metrics/jobs", job, 200)
	call("POST", "pdt/metrics/jobs/refresh", `{"jobId":"daily","revision":1}`, 200)
	batchResult := call("POST", "pdq/metrics/batch", `{"code":"daily","revision":1}`, 200)
	if batchResult["total"] != float64(1) || batchResult["data"].([]any)[0].(map[string]any)["paid"] != float64(154800) {
		t.Fatal(batchResult)
	}
	linked := `{"apiId":"daily","name":"门店汇总","method":"GET","mode":"materialized","job":{"code":"daily","revision":1}}`
	call("POST", "pdd/metrics/publish", linked, 200)
	services := call("GET", "pdd/metrics", "", 200)
	if len(services["jobs"].([]any)) != 1 || len(services["services"].([]any)) != 1 {
		t.Fatal(services)
	}
	publication := `{"apiId":"storeDaily","revision":0,"name":"门店","mode":"scheduled","method":"POST","interval":5,"query":{"metrics":["paid"],"group":["store","channel"]}}`
	call("POST", "pdd/metrics/publish", publication, 200)
	rotate := func() string { return call("POST", "pdd/metrics/key", `{"action":"rotate"}`, 200)["key"].(string) }
	subscription := `{"apiId":"storeDaily","account":"alice","revision":1}`
	call("POST", "pdd/metrics/subscription", subscription, 403)
	const args = `{"apiId":"storeDaily","pageSize":1}`
	call("POST", "pdd/invoke", args, 401)
	client.key = rotate()
	firstKey := client.key
	client.cookie = nil
	invoke := func(code int) row {
		t.Helper()
		out := call("POST", "pdd/invoke", args, 200)
		if out["code"] != float64(code) {
			t.Fatalf("应返回 %d: %v", code, out)
		}
		return out
	}
	invoke(4031)
	client.cookie = admin
	call("POST", "pdd/metrics/subscription", subscription, 200)
	call("POST", "pdd/metrics/subscription", `{"apiId":"daily","account":"alice","revision":1}`, 200)
	client.cookie = nil
	replay := call("GET", "pdd/invoke?apiId=daily", "", 200)
	if replay["batch"] != batchResult["batch"] || replay["data"].([]any)[0].(map[string]any)["paid"] != float64(154800) {
		t.Fatal(replay)
	}
	client.cookie = alice
	call("POST", "pdt/metrics/concepts", `{"confirmed":true,"revision":1,"definition":{"code":"outlet","disabled":true}}`, 200)
	call("POST", "pdq/metrics/batch", `{"code":"daily","revision":1}`, 409)
	call("POST", "pdt/metrics/jobs/refresh", `{"jobId":"daily","revision":1}`, 409)
	client.cookie = nil
	if x := call("GET", "pdd/invoke?apiId=daily", "", 200); x["code"] != float64(4091) {
		t.Fatal("停用映射后应暂停服务", x)
	}
	client.cookie = alice
	call("POST", "pdt/metrics/jobs", `{"code":"daily","revision":1,"disabled":true}`, 200)
	call("POST", "pdq/metrics/batch", `{"code":"daily","revision":1}`, 409)
	client.cookie = nil
	if x := call("GET", "pdd/invoke?apiId=daily", "", 200); x["code"] != float64(4091) {
		t.Fatal(x)
	}
	invoke(4091)
	client.stage = "pre"
	call("POST", "pdd/invoke", args, 401)
	client.stage = "dev"
	at := time.Now().Truncate(time.Minute)
	tick := func(mins int) {
		t.Helper()
		if err := rt.Tick(context.Background(), "dev", at.Add(time.Duration(mins)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	tick(0)
	first := invoke(0)
	if first["total"] != float64(2) || first["data"].([]any)[0].(map[string]any)["paid"] != float64(26800) {
		t.Fatal(first)
	}
	if _, err := source.Exec("UPDATE payment SET amount=27000 WHERE channel='app'"); err != nil {
		t.Fatal(err)
	}
	tick(1)
	if invoke(0)["batch"] != first["batch"] {
		t.Fatal("同一周期重复计算")
	}
	tick(5)
	next := invoke(0)
	if next["batch"] == first["batch"] || next["data"].([]any)[0].(map[string]any)["paid"] != float64(27000) {
		t.Fatal(next)
	}
	if x := call("POST", "pdd/invoke", `{"apiId":"storeDaily","batch":"`+first["batch"].(string)+`"}`, 200); x["code"] != float64(4091) {
		t.Fatal(x)
	}
	client.cookie = alice
	client.key = rotate()
	currentKey := client.key
	client.key = firstKey
	call("POST", "pdd/invoke", args, 401)
	client.key = currentKey
	call("POST", "pdt/metrics", strings.Replace(strings.Replace(def, "SUM", "COUNT", 1), "revision\":0", "revision\":1", 1), 200)
	tick(10)
	if invoke(0)["data"].([]any)[0].(map[string]any)["paid"] != float64(27000) {
		t.Fatal("冻结口径被新定义替换")
	}
	live := `{"apiId":"storeDaily","revision":1,"name":"实时","mode":"realtime","method":"GET","parameters":["channel"],"query":{"metrics":["paid"],"group":["store"]}}`
	call("POST", "pdd/metrics/publish", live, 200)
	invoke(4031)
	client.cookie = admin
	sub2 := strings.Replace(subscription, "revision\":1", "revision\":2", 1)
	call("POST", "pdd/metrics/subscription", sub2, 200)
	client.cookie = nil
	livePath := "pdd/invoke?apiId=storeDaily&params.channel=web"
	if x := call("GET", livePath, "", 200); x["code"] != float64(0) || x["data"].([]any)[0].(map[string]any)["paid"] != float64(1) {
		t.Fatal(x)
	}
	client.cookie = alice
	call("GET", "pdd/metrics/history?actor=admin", "", 403)
	call("GET", "pdd/metrics/history?action=key.rotate", "", 403)
	records := call("GET", "pdd/metrics/history?subject=storeDaily", "", 200)
	if len(records["entries"].([]any)) == 0 {
		t.Fatal("缺少调用监控")
	}
	for _, entry := range records["entries"].([]any) {
		row := entry.(map[string]any)
		if row["actor"] != "alice" || row["action"] != "invoke" || row["subject"] != "storeDaily" {
			t.Fatal(row)
		}
	}
	client.cookie = admin
	audit := call("GET", "pdd/metrics/history", "", 200)
	raw, _ := json.Marshal(audit)
	if !strings.Contains(string(raw), "key.rotate") || strings.Contains(string(raw), currentKey) || strings.Contains(string(raw), "SH001") {
		t.Fatal("审计记录缺失或者包含敏感值")
	}
	call("PUT", "pdg/session/accounts/alice", `{"revision":1,"roles":["developer"],"modules":["PDD","PDT","PDQ","PDG"],"data":{}}`, 200)
	client.cookie = nil
	if x := call("GET", livePath, "", 200); x["code"] != float64(4031) {
		t.Fatal(x)
	}
}
