/**
 * [INPUT]: 内嵌脱敏样例、内存 HTTP 服务、独立会话与可取消上下文。
 * [OUTPUT]: 覆盖聚合、关联、语句边界、超时、取消、读取隔离、过期和分页。
 * [POS]: PDQ 在无腾讯云凭据与外部数据库时的执行回归。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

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
	result, err := localQuery(ctx, sql, 2)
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
	out, err := localQuery(ctx, "SELECT buyer_mobile FROM dwd_order_detail ORDER BY order_id LIMIT 1", 10)
	if err != nil || out.Rows[0][0] != "138****1024" {
		t.Fatal(out, err)
	}
	out, err = localQuery(ctx, "SELECT * FROM dim_store WHERE 0", 10)
	if err != nil || len(out.Columns) != 6 || len(out.Rows) != 0 || out.Truncated {
		t.Fatal(out, err)
	}
	for _, q := range []string{"DELETE FROM dim_store", "ATTACH DATABASE 'x' AS externaldb", "PRAGMA table_info(dim_store)", "SELECT name FROM sqlite_master", "SELECT * FROM pragma_table_info('dim_store')", "SELECT randomblob(100000000)", "SELECT * FROM not_a_table", "SELECT 1;SELECT 2", "SELECT ?"} {
		if _, err = localQuery(ctx, q, 10); err == nil {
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
	s := newQueries()
	s.maxRows = 3
	m := http.NewServeMux()
	s.register(m, nil)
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
	s := newQueries()
	const long = "WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n) SELECT sum(x) FROM n"
	v, err := s.submit("me", long)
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
	v, err = s.submit("me", long)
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
	s := newQueries()
	v, err := s.submit("dev", "SELECT COUNT(*) FROM dwd_order_detail WHERE store_id=${store} AND pay_amt>${min}", execution.Parameter{Name: "store", Type: "string", Value: "SH001"}, execution.Parameter{Name: "min", Type: "number", Value: "1000"})
	if err != nil {
		t.Fatal(err)
	}
	s.wg.Wait()
	got, table, ok := s.get(v.ID, "dev", false)
	if !ok || got.Status != "success" || table.Rows[0][0] != "1" {
		t.Fatal(got, table)
	}
	v, err = s.submit("dev", "SELECT '${unknown}'")
	if err != nil {
		t.Fatal(err)
	}
	s.wg.Wait()
	if got, _, _ := s.get(v.ID, "dev", false); got.Status != "failed" {
		t.Fatal("未绑定参数不应执行", got)
	}
}
