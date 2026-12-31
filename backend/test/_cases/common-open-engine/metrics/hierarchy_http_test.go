/**
 * [INPUT]: samples.GeographySQL、真实登录中间件、按环境隔离的计算任务、实时与固定批次的发布版本。
 * [OUTPUT]: 从画布确认到查询、订阅、上下钻取、授权收窄、改版和停用的 HTTP 回归。提供多场景测试共用的区域样例。
 * [POS]: 复用 lifecycle_test.go 的隔离服务。覆盖用户构造的非法路径和过期版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"pda-open-engine/shared/samples"
)

type hierarchyFixture struct {
	*metricClient
	source  *sql.DB
	runtime Runtime
	plan    Plan
	admin   *http.Cookie
}

func (c *metricClient) post(path string, data any, code int) row {
	c.t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		c.t.Fatal(err)
	}
	return c.call("POST", path, string(raw), code)
}

func (c *metricClient) login(name string) {
	c.t.Helper()
	c.cookie = nil
	c.post("pdg/session", row{"id": name}, 200)
}

func (h *hierarchyFixture) grant(revision int, fields string) {
	h.t.Helper()
	h.call("PUT", "pdg/session/accounts/alice", `{"revision":`+strconv.Itoa(revision)+`,"roles":["developer"],"modules":["PDD","PDT","PDQ"],"data":{"allModels":true,"allTags":true`+fields+`}}`, 200)
}

func newHierarchyFixture(t *testing.T) *hierarchyFixture {
	t.Helper()
	c, p := geography()
	client, source, runtime := setupMetrics(t, samples.GeographySQL, c)
	client.login("admin")
	h := &hierarchyFixture{client, source, runtime, p, client.cookie}
	h.grant(0, "")
	h.login("alice")
	for _, code := range []string{"paid", "buyers", "refund", "net", "per", "goal"} {
		h.post("pdt/metrics", row{"definition": p.Definitions[code]}, 200)
	}
	for _, v := range p.Concepts {
		h.post("pdt/metrics/concepts", row{"confirmed": true, "definition": v}, 200)
	}
	return h
}

func TestHierarchyService(t *testing.T) {
	client := newHierarchyFixture(t)
	p, source, admin := client.plan, client.source, client.admin
	call, post, grant, login := client.call, client.post, client.grant, client.login
	save := func(def any, rev, want int) {
		t.Helper()
		post("pdt/metrics/hierarchies", row{"confirmed": true, "revision": rev, "definition": def}, want)
	}
	post("pdt/metrics/hierarchies", row{"definition": p.Hierarchy}, 422)
	invalid := *p.Hierarchy
	invalid.Levels = []Level{p.Hierarchy.Levels[0], {Code: "scenic", Revision: 1}}
	save(invalid, 0, 422)
	invalid.Levels = []Level{{Code: "scenic", Revision: 1}, p.Hierarchy.Levels[2]}
	save(invalid, 0, 422)
	save(p.Hierarchy, 0, 200)
	save(p.Hierarchy, 0, 409)
	book := call("GET", "pdq/metrics", "", 200)
	if len(book["hierarchies"].([]any)) != 1 {
		t.Fatal(book)
	}
	path := map[string]string{"province": "贵州", "city": "贵阳"}
	live := post("pdq/metrics/query", row{"query": p.Query, "level": "scenic", "path": path, "pageSize": 1}, 200)
	if live["total"] != float64(2) || live["hierarchy"].(map[string]any)["up"] != "city" {
		t.Fatal(live)
	}
	post("pdq/metrics/query", row{"query": p.Query, "level": "city", "path": path}, 422)
	post("pdt/metrics/jobs", row{"code": "regional", "name": "区域批次", "mode": "precomputed", "query": p.Query}, 200)
	post("pdt/metrics/jobs/refresh", row{"jobId": "regional", "revision": 1}, 200)
	first := post("pdq/metrics/batch", row{"code": "regional", "revision": 1}, 200)
	batch := first["batch"]
	second := post("pdq/metrics/batch", row{"code": "regional", "revision": 1, "level": "scenic", "path": path, "batch": batch, "pageSize": 1, "page": 2}, 200)
	if second["batch"] != batch || second["data"].([]any)[0].(map[string]any)["scenic"] != "B" {
		t.Fatal(second)
	}
	post("pdq/metrics/batch", row{"code": "regional", "revision": 1, "level": "city", "batch": "changed"}, 409)
	post("pdd/metrics/publish", row{"apiId": "fixed", "name": "区域批次", "mode": "materialized", "job": JobRef{"regional", 1}, "method": "GET"}, 200)
	post("pdd/metrics/publish", row{"apiId": "live", "name": "区域实时", "mode": "realtime", "query": p.Query, "method": "POST"}, 200)
	client.key = post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	client.cookie = admin
	for _, api := range []string{"live", "fixed"} {
		post("pdd/metrics/subscription", row{"apiId": api, "revision": 1, "account": "alice"}, 200)
	}
	client.cookie = nil
	check := func(res row, code int) row {
		t.Helper()
		if res["code"] != float64(code) {
			t.Fatalf("预期 %d，获得 %v", code, res)
		}
		return res
	}
	fixed := func(extra string, code int) row {
		t.Helper()
		return check(call("GET", "pdd/invoke?apiId=fixed"+extra, "", 200), code)
	}
	tail := "&level=city&path.province=" + url.QueryEscape("贵州")
	if res := fixed(tail, 0); res["total"] != float64(2) || res["batch"] != batch {
		t.Fatal(res)
	}
	fixed(tail+"&path.province=other", 4002)
	fixed("&level=buyer", 4002)
	check(post("pdd/invoke", row{"apiId": "live", "level": "city", "path": path}, 200), 4002)
	if _, err := source.Exec("UPDATE ticket SET cents=20000 WHERE poi='001'"); err != nil {
		t.Fatal(err)
	}
	one := check(post("pdd/invoke", row{"apiId": "live", "level": "scenic", "path": path}, 200), 0)
	if one["data"].([]any)[0].(map[string]any)["net"] != float64(23000) {
		t.Fatal(one)
	}
	old := fixed("&level=scenic&path.city="+url.QueryEscape("贵阳"), 0)
	if old["data"].([]any)[0].(map[string]any)["net"] != float64(13000) {
		t.Fatal("批次下钻不应读取当前明细", old)
	}
	client.cookie = admin
	grant(1, `,"fields":{"region":["scenic","city"]}`)
	client.cookie = nil
	fixed("", 4031)
	client.cookie = admin
	grant(2, "")
	login("alice")
	alice := client.cookie
	save(p.Hierarchy, 1, 200)
	post("pdq/metrics/query", row{"query": p.Query}, 409)
	post("pdq/metrics/batch", row{"code": "regional", "revision": 1}, 409)
	client.cookie = nil
	fixed("", 4091)
	check(post("pdd/invoke", row{"apiId": "live"}, 200), 4091)
	client.cookie = alice
	p.Query.Hierarchy.Revision = 2
	post("pdq/metrics/query", row{"query": p.Query}, 200)
	post("pdt/metrics/concepts", row{"confirmed": true, "revision": 1, "definition": p.Concepts["city"]}, 200)
	post("pdq/metrics/query", row{"query": p.Query}, 409)
	list := call("GET", "pdt/metrics", "", 200)["hierarchies"].([]any)
	if list[0].(map[string]any)["stale"] != true {
		t.Fatal("节点改版应要求复核连线")
	}
	save(row{"code": "geo", "disabled": true}, 2, 200)
	p.Query.Hierarchy.Revision = 3
	post("pdq/metrics/query", row{"query": p.Query}, 409)
}
