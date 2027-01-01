/**
 * [INPUT]: 空库和显式载入的脱敏数据、内存 HTTP 服务、独立会话与可取消上下文。
 * [OUTPUT]: 覆盖聚合、关联、语句边界、超时、取消、跨环境并发、配额、快照与云端隔离、StarRocks 环境绑定和模式切换、模型与字段授权、申请目标与伪列排除、审计终态与失败隔离、行过滤、撤权、过期和分页。
 * [POS]: PDQ 在无腾讯云凭据与外部数据库时的执行回归。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package query

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/shared/samples"
)

func queryFixture(t *testing.T) *Service {
	t.Helper()
	s := New()
	if err := json.Unmarshal(samples.PDQ, &s.tables); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLocalStartsWithoutBusinessTables(t *testing.T) {
	s := New()
	ctx := context.Background()
	out, err := s.localQuery(ctx, auth.DataAccess{}, "SELECT 42", 1)
	if err != nil || len(out.Rows) != 1 || out.Rows[0][0] != "42" {
		t.Fatal("无表查询失败", out, err)
	}
	if _, err = s.localQuery(ctx, auth.DataAccess{AllModels: true}, "SELECT * FROM dwd_order_detail", 1); err == nil || !strings.Contains(err.Error(), "未接入业务表") {
		t.Fatal("本地查询不应隐式接入订单数据", err)
	}
}

func TestLocalQueries(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	sql, err := execution.Statement(`# 文件   : 测试
-- 注释
WITH paid AS (SELECT * FROM dwd_order_detail WHERE pay_status='SUCCESS')
SELECT s.city, SUM(o.pay_amt), COUNT(*), NULL, 'a;--#', 9007199254740993
FROM paid o JOIN dim_store s ON s.store_id=o.store_id
GROUP BY s.city ORDER BY SUM(o.pay_amt) DESC; -- end`, true)
	if err != nil {
		t.Fatal(err)
	}
	result, err := queryFixture(t).localQuery(ctx, auth.DataAccess{AllModels: true}, sql, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 2 || !result.Truncated {
		t.Fatalf("%#v", result)
	}
	r := result.Rows[0]
	if r[0] != "上海" || r[1] != "1548" || r[2] != "2" || r[3] != nil || r[4] != "a;--#" || r[5] != "9007199254740993" {
		t.Fatal(r)
	}
	out, err := queryFixture(t).localQuery(ctx, auth.DataAccess{AllModels: true}, "SELECT buyer_mobile FROM dwd_order_detail ORDER BY order_id LIMIT 1", 10)
	if err != nil || out.Rows[0][0] != "138****1024" {
		t.Fatal(out, err)
	}
	out, err = queryFixture(t).localQuery(ctx, auth.DataAccess{AllModels: true}, "SELECT * FROM dim_store WHERE 0", 10)
	if err != nil || len(out.Columns) != 6 || len(out.Rows) != 0 || out.Truncated {
		t.Fatal(out, err)
	}
	for _, q := range []string{"DELETE FROM dim_store", "ATTACH DATABASE 'x' AS externaldb", "PRAGMA table_info(dim_store)", "SELECT name FROM sqlite_master", "SELECT * FROM pragma_table_info('dim_store')", "SELECT randomblob(100000000)", "SELECT * FROM not_a_table", "SELECT 1;SELECT 2", "SELECT ?"} {
		if _, err = queryFixture(t).localQuery(ctx, auth.DataAccess{AllModels: true}, q, 10); err == nil {
			t.Errorf("unexpected local access %s", q)
		}
	}
}

func TestQueryPolicy(t *testing.T) {
	for _, q := range []string{"UPDATE a SET a=2", ";", "SELECT 'oops", "select 1; --x\n select 2", "with a as (select 1) delete from b", "select 1 into outfile 'a'", "select 2 /*! DROP TABLE x */", "select char(0)\x00", "-- nothing", "LOAD DATA", "select reflect('x')"} {
		if _, err := execution.Statement(q, true); err == nil {
			t.Errorf("accepted %s", q)
		}
	}
	for _, q := range []string{"SELECT 'DELETE FROM table'", "SELECT REPLACE('abc','a','')", "select 1 /* ; */;# x", "select \";\", '#', 'x'';x'"} {
		if _, err := execution.Statement(q, true); err != nil {
			t.Error(err)
		}
	}
}

func queryRequest(t *testing.T, h http.Handler, method, path, body string, session *http.Cookie, code int, out any) *http.Cookie {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if session != nil {
		req.AddCookie(session)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != code {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	cookies := w.Result().Cookies()
	if len(cookies) > 0 {
		return cookies[0]
	}
	return session
}

func TestQuerySnapshotAndAccess(t *testing.T) {
	s := queryFixture(t)
	s.maxRows = 3
	m := http.NewServeMux()
	s.Register(m)
	var v snapshot
	queryRequest(t, m, "POST", "/queries", `{"sql":"SELECT 1","mode":"dlc"}`, nil, 409, nil)
	session := queryRequest(t, m, "POST", "/queries", `{"sql":"SELECT store_id FROM dim_store ORDER BY store_id"}`, nil, 202, &v)
	if session == nil || !session.HttpOnly || v.Status != "running" {
		t.Fatal(v, session)
	}
	path := "/queries/" + v.ID
	queryRequest(t, m, "GET", path, "", nil, 404, nil)
	queryRequest(t, m, "POST", path+"/cancel", "{}", nil, 404, nil)
	s.wg.Wait()
	queryRequest(t, m, "GET", path, "", session, 200, &v)
	if v.Status != "success" || v.Total != 3 || !v.Truncated {
		t.Fatalf("%+v", v)
	}
	var page struct {
		Columns []string
		Rows    [][]string
		Total   int
	}
	for i := 0; i < 2; i++ {
		queryRequest(t, m, "GET", path+"/rows?offset=1&limit=1", "", session, 200, &page)
		if page.Total != 3 || len(page.Rows) != 1 || page.Rows[0][0] != "NJ003" {
			t.Fatal(page)
		}
	}
	queryRequest(t, m, "GET", path+"/rows", "", nil, 404, nil)
	queryRequest(t, m, "GET", path+"/rows?limit=100000", "", session, 400, nil)
	queryRequest(t, m, "GET", path+"/rows?offset=-1", "", session, 400, nil)
	queryRequest(t, m, "POST", path+"/cancel", "{}", session, 200, &v)
	if v.Status != "success" {
		t.Fatal(v)
	}
	s.jobs[v.ID].expires = time.Now().Add(-time.Minute)
	queryRequest(t, m, "GET", path+"/rows", "", session, 404, nil)
	queryRequest(t, m, "POST", "/queries", `{"sql":"select 1","taskId":"foreign"}`, session, 400, nil)
	queryRequest(t, m, "POST", "/queries", `{"sql":"DELETE FROM dim_store"}`, session, 202, &v)
	s.wg.Wait()
	queryRequest(t, m, "GET", "/queries/"+v.ID, "", session, 200, &v)
	if v.Status != "failed" {
		t.Fatal(v)
	}
	queryRequest(t, m, "GET", "/queries/"+v.ID+"/rows", "", session, 409, nil)
}

func TestQueryCancellation(t *testing.T) {
	s := New()
	const long = "WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n) SELECT sum(x) FROM n"
	v, err := s.submit("me", querySource{local: auth.DataAccess{AllModels: true}}, long)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, _, ok := s.get(v.ID, "other", true); ok {
		t.Fatal("wrong owner canceled query")
	}
	s.get(v.ID, "me", true)
	s.wg.Wait()
	v, rows, _ := s.get(v.ID, "me", false)
	if v.Status != "canceled" || rows != nil {
		t.Fatal(v)
	}
	s.timeout = 25 * time.Millisecond
	v, err = s.submit("me", querySource{local: auth.DataAccess{AllModels: true}}, long)
	if err != nil {
		t.Fatal(err)
	}
	s.wg.Wait()
	v, _, _ = s.get(v.ID, "me", false)
	if v.Status != "failed" || v.Error != "查询已超时" {
		t.Fatal(v)
	}
}

func TestParameterizedQuery(t *testing.T) {
	s := queryFixture(t)
	v, err := s.submit("dev", querySource{local: auth.DataAccess{AllModels: true}}, "SELECT COUNT(*) FROM dwd_order_detail WHERE store_id=${store} AND pay_amt>${min}", execution.Parameter{Name: "store", Type: "string", Value: "SH001"}, execution.Parameter{Name: "min", Type: "number", Value: "1000"})
	if err != nil {
		t.Fatal(err)
	}
	s.wg.Wait()
	got, table, ok := s.get(v.ID, "dev", false)
	if !ok || got.Status != "success" || table.Rows[0][0] != "1" {
		t.Fatal(got, table)
	}
	v, err = s.submit("dev", querySource{local: auth.DataAccess{AllModels: true}}, "SELECT '${unknown}'")
	if err != nil {
		t.Fatal(err)
	}
	s.wg.Wait()
	if got, _, _ := s.get(v.ID, "dev", false); got.Status != "failed" {
		t.Fatal("未绑定参数不应执行", got)
	}
}
func TestAccountDataRestrictions(t *testing.T) {
	ctx := context.Background()
	access := auth.DataAccess{
		Models: []string{"dwd_order_detail"},
		Fields: map[string][]string{"dwd_order_detail": {"pay_amt"}},
		Rows:   map[string]auth.RowScope{"dwd_order_detail": {Field: "store_id", Values: []string{"SH001"}}},
	}
	result, err := queryFixture(t).localQuery(ctx, access, "SELECT SUM(pay_amt), COUNT(*) FROM dwd_order_detail", 5)
	if err != nil || len(result.Rows) != 1 || result.Rows[0][0] != "1548" || result.Rows[0][1] != "2" {
		t.Fatalf("行过滤必须早于聚合 %v %v", result, err)
	}
	for _, sql := range []string{
		"SELECT * FROM dwd_order_detail",
		"SELECT pay_amt FROM dwd_order_detail WHERE store_id='SH001'",
		"SELECT COUNT(*) FROM dim_store",
		"SELECT o.pay_amt FROM dwd_order_detail o JOIN dim_store s ON s.store_id='SH001'",
		"WITH m AS (SELECT buyer_mobile FROM dwd_order_detail) SELECT * FROM m",
		"SELECT pay_amt FROM dwd_order_detail ORDER BY member_id",
		"SELECT (SELECT COUNT(*) FROM dim_store) FROM dwd_order_detail",
	} {
		if _, err := queryFixture(t).localQuery(ctx, access, sql, 10); err == nil || !strings.Contains(err.Error(), "无权") {
			t.Errorf("未拒绝 %s: %v", sql, err)
		}
	}
	if _, err := queryFixture(t).localQuery(ctx, auth.DataAccess{}, "SELECT 1", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := queryFixture(t).localQuery(ctx, auth.DataAccess{}, "SELECT COUNT(*) FROM dwd_order_detail", 1); err == nil {
		t.Fatal("未授权账号不应获得行数")
	}
}

func TestQueryAccessSnapshot(t *testing.T) {
	s := queryFixture(t)
	src := querySource{local: auth.DataAccess{Models: []string{"dim_store"}, Fields: map[string][]string{"dim_store": {"city"}}, Rows: map[string]auth.RowScope{"dim_store": {Field: "store_id", Values: []string{"SH001"}}}}}
	for _, tc := range []struct{ sql, status, kind, asset string }{
		{"SELECT COUNT(*) FROM dwd_order_detail", "failed", "model", "dwd_order_detail"},
		{"SELECT store_id FROM dim_store", "failed", "field", "dim_store"},
		{"SELECT * FROM dim_store", "failed", "field", "dim_store"},
		{"SELECT store_id,typo FROM dim_store", "failed", "", ""},
		{"SELECT * FROM typo", "failed", "", ""},
		{"SELECT store_id FROM dim_store WHERE", "failed", "", ""},
		{"SELECT store_id FROM dim_store; SELECT 1", "failed", "", ""},
		{"SELECT rowid FROM dim_store", "failed", "", ""},
		{"SELECT city FROM dim_store WHERE city='北京'", "success", "", ""},
	} {
		v, err := s.submit("one", src, tc.sql)
		if err != nil {
			t.Fatal(err)
		}
		s.Wait()
		got, rows, ok := s.get(v.ID, "one", false)
		if !ok || got.Status != tc.status || (got.Access == nil) != (tc.kind == "") || got.Status == "failed" && rows != nil {
			t.Fatal(tc.sql, got)
		}
		if got.Access != nil && (got.Access.Kind != tc.kind || got.Access.Asset != tc.asset) {
			t.Fatal(tc.sql, got.Access)
		}
		if tc.kind == "field" {
			want := "store_id"
			if tc.sql == "SELECT * FROM dim_store" {
				want = "store_id,store_name,region,open_date,status"
			}
			if strings.Join(got.Access.Fields, ",") != want {
				t.Fatal("待申请字段与所选未授权列不一致", tc.sql, got.Access.Fields)
			}
		}
		if tc.status == "success" && (len(rows.Models) != 1 || rows.Models[0] != "dim_store") {
			t.Fatal("缺少审计模型", rows.Models)
		}
		body, _ := json.Marshal(got)
		if strings.Contains(string(body), "SH001") || strings.Contains(string(body), tc.sql) {
			t.Fatal("快照泄露行条件或 SQL")
		}
		if _, _, ok := s.get(v.ID, "other", false); ok {
			t.Fatal("跨会话读取申请目标")
		}
	}
}

func TestQueryAuditBeforePublish(t *testing.T) {
	s := queryFixture(t)
	for _, tc := range []struct {
		text, status string
		fail         bool
	}{
		{"SELECT 1 AS private_alias", "success", false},
		{"SELECT city FROM dim_store", "denied", false},
		{"SELECT FROM", "failed", false},
		{"SELECT 1", "success", true},
	} {
		calls := 0
		src := querySource{audit: func(e auth.QuerySummary) error {
			calls++
			if e.Status != tc.status || e.Mode != "local" || e.ID == "" {
				t.Errorf("查询终态不符 %+v", e)
			}
			if e.Status == "success" && (e.Fields != 1 || e.Rows != 1) {
				t.Errorf("查询结果计数不符 %+v", e)
			}
			if e.Status == "denied" && (len(e.Models) != 1 || e.Models[0] != "dim_store") {
				t.Errorf("缺少拒绝对象 %+v", e)
			}
			raw, _ := json.Marshal(e)
			if strings.Contains(string(raw), "private_alias") || strings.Contains(string(raw), "SELECT") {
				t.Error("审计泄露原文")
			}
			// 写审计时可轮询，不允许提前取数或覆盖已确定的执行结果。
			v, table, ok := s.get(e.ID, "one", true)
			if !ok || v.Status != "running" || table != nil {
				t.Error("审计之前已暴露快照或被取消")
			}
			if tc.fail {
				return errors.New("不公开的存储错误")
			}
			return nil
		}}
		v, err := s.submit("one", src, tc.text)
		if err != nil {
			t.Fatal(err)
		}
		s.Wait()
		got, table, _ := s.get(v.ID, "one", false)
		if calls != 1 {
			t.Fatal("终态审计次数", calls)
		}
		if tc.fail && (got.Status != "failed" || got.Total != 0 || table != nil || got.Error != "无法记录查询审计，请稍后重试") {
			t.Fatal("审计失败仍暴露结果或内部错误", got)
		}
	}
}

func TestEnvironmentIsolatesResults(t *testing.T) {
	s := queryFixture(t)
	defer s.Wait()
	m := http.NewServeMux()
	s.Register(m)
	u := auth.Principal{Account: auth.Account{ID: "test", Revision: 1, Data: &auth.DataAccess{AllModels: true}}, Session: "same"}
	stage := func(name string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set("X-PDA-Environment", name)
			m.ServeHTTP(w, auth.WithPrincipal(r, u))
		})
	}
	var v snapshot
	queryRequest(t, stage("dev"), "POST", "/queries", `{"sql":"SELECT store_id FROM dim_store"}`, nil, 202, &v)
	s.Wait()
	url := "/queries/" + v.ID
	for _, other := range []string{"pre", "prod"} {
		h := stage(other)
		queryRequest(t, h, "GET", url, "", nil, 404, nil)
		queryRequest(t, h, "GET", url+"/rows", "", nil, 404, nil)
		queryRequest(t, h, "POST", url+"/cancel", "", nil, 404, nil)
		queryRequest(t, h, "POST", url+"/exports", "", nil, 409, nil)
	}
	queryRequest(t, stage("dev"), "GET", url+"/rows", "", nil, 200, nil)
	// 只验证入口。空客户端不允许发出任何网络调用。
	s.cloud, s.runtime = new(execution.DLC), "prod"
	queryRequest(t, stage("pre"), "GET", "/queries/options", "", nil, 403, nil)
	queryRequest(t, stage("dev"), "POST", "/queries", `{"sql":"SELECT 1","mode":"dlc"}`, nil, 403, nil)
}

func TestRevisionIsolatesResults(t *testing.T) {
	s := queryFixture(t)
	defer s.Wait()
	m := http.NewServeMux()
	s.Register(m)
	u := auth.Principal{Account: auth.Account{ID: "test", Revision: 1, Data: &auth.DataAccess{AllModels: true}}, Session: "same"}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { m.ServeHTTP(w, auth.WithPrincipal(r, u)) })
	var v snapshot
	queryRequest(t, h, "POST", "/queries", `{"sql":"SELECT store_id FROM dim_store"}`, nil, 202, &v)
	s.Wait()
	url := "/queries/" + v.ID
	queryRequest(t, h, "GET", url+"/rows", "", nil, 200, nil)
	u.Revision++
	u.Data = &auth.DataAccess{}
	queryRequest(t, h, "GET", url+"/rows", "", nil, 404, nil)
	queryRequest(t, h, "GET", url, "", nil, 404, nil)
	queryRequest(t, h, "POST", "/queries", `{"sql":"SELECT store_id FROM dim_store"}`, nil, 202, &v)
	s.Wait()
	queryRequest(t, h, "GET", "/queries/"+v.ID, "", nil, 200, &v)
	if v.Status != "failed" || !strings.Contains(v.Error, "无权") {
		t.Fatal(v)
	}
}

func TestStageQueryPools(t *testing.T) {
	var cfg execution.Config
	cfg.PDG.Environments = []string{"pre", "prod"}
	cfg.PDG.Runtime = "pre"
	var prod execution.Stage
	prod.PDG.Timezone = "UTC"
	prod.PDQ.MaxRows = 7
	prod.PDQ.Timeout = 19
	prod.PDQ.Retention = 3
	cfg.Stages = map[string]execution.Stage{"prod": prod}
	ctx, cancel := context.WithCancel(context.Background())
	s := New()
	if err := s.Start(ctx, cfg); err != nil {
		cancel()
		t.Fatal(err)
	}
	defer func() { cancel(); s.Wait() }()
	h := http.NewServeMux()
	s.Register(h)
	for _, stage := range []string{"", "dev", "pre", "prod"} {
		r := httptest.NewRequest("GET", "/queries/options", nil)
		r.Header.Set("X-PDA-Environment", stage)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if stage == "dev" {
			if w.Code != 404 {
				t.Error("未开启环境被放行")
			}
			continue
		}
		var out struct {
			MaxRows, TTLMinutes int
			Timezone            string
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(stage, w.Code, w.Body.String())
		}
		if stage == "prod" && (out.MaxRows != 7 || out.TTLMinutes != 3 || out.Timezone != "UTC") || stage != "prod" && (out.MaxRows != 1000 || out.TTLMinutes != 10 || out.Timezone != "Asia/Shanghai") {
			t.Fatal("查询配置串用", stage, out)
		}
	}
	pre, live := s.stages["pre"], s.stages["prod"]
	if pre == live || live.timeout != 19*time.Second {
		t.Fatal("查询池未分离")
	}
	pre.mu.Lock()
	for i := range 8 {
		pre.jobs[string(rune('a'+i))] = &query{cancel: func() {}}
	}
	pre.mu.Unlock()
	access := auth.DataAccess{AllModels: true}
	if _, err := pre.submit("user", querySource{local: access}, "SELECT 1"); err == nil {
		t.Fatal("预发并发上限未生效")
	}
	q, err := live.submit("user", querySource{local: access}, "SELECT 1")
	if err != nil {
		t.Fatal("生产被预发占用查询名额", err)
	}
	if _, _, ok := pre.get(q.ID, "user", false); ok {
		t.Fatal("预发可见生产快照")
	}
}

func TestStarRocksNeedsBoundEnvironment(t *testing.T) {
	var cfg execution.Config
	cfg.PDG.Environments = []string{"dev", "pre"}
	cfg.PDG.Runtime = "dev"
	cfg.PDQ.Mode = "starrocks"
	ctx, cancel := context.WithCancel(context.Background())
	s := New()
	defer func() { cancel(); s.Wait() }()
	if err := s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if s.stages["dev"].mode != "starrocks" || s.stages["pre"].mode != "local" {
		t.Fatal("查询模式跨环境串用")
	}
	h := http.NewServeMux()
	s.Register(h)
	queryRequest(t, h, "GET", "/queries/options", "", nil, 403, nil)
	for _, body := range []string{`{"sql":"SELECT 1"}`, `{"sql":"SELECT 1","mode":"local"}`} {
		queryRequest(t, h, "POST", "/queries", body, nil, 409, nil)
	}
	queryRequest(t, h, "POST", "/queries", `{"mode":"starrocks","sql":"SELECT 1"}`, nil, 403, nil)
}
