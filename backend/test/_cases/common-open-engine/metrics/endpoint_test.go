/**
 * [INPUT]: 景区样本、PDS 真实会话、版本路径与本地只读分析库。
 * [OUTPUT]: 覆盖普通 API 创建、试跑、订阅、调用、权限收窄和失效。复核全外连接和条件表达式的权限与空值。
 * [POS]: 与 StarRocks 脚本共用正式契约。通过 overlay 注入 metrics 包。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

func TestAssistantJoinsAndMissingRows(t *testing.T) {
	w, c, _, _ := geoScene(t)
	scope := draftScope("main", c)
	for _, sql := range []string{
		"SELECT IF(1, 2) AS value",
		"SELECT IF(1, 2, 3, 4) AS value",
		"SELECT t.poi FROM ticket t FULL JOIN returned r",
		"SELECT IF(t.poi IS NULL,0,r.hidden) AS amount FROM ticket t FULL JOIN returned r ON t.poi=r.scenic",
		"SELECT t.poi FROM ticket t FULL OUTER JOIN secret s ON s.id=t.poi",
	} {
		if _, err := endpoint.CompileStatement(sql, scope); err == nil {
			t.Fatal("不应通过", sql)
		}
	}
	statement, err := endpoint.CompileStatement("SELECT IF(1 = 1, NULL, 8) AS explicit_null, IF(2 = 2, 0, NULL) AS missing_row", scope)
	if err != nil {
		t.Fatal(err)
	}
	var null, zero any
	if err = w.db.QueryRow(statement.PreviewSQL(1), statement.Args...).Scan(&null, &zero); err != nil || null != nil || fmt.Sprint(zero) != "0" {
		t.Fatal(null, zero, err)
	}
}

func endpointSpec(method, sql string) row {
	return row{"id": "daily", "name": "售票点销售", "path": "/v1/tickets/sales", "method": method, "paging": true,
		"source": row{"kind": "sql", "sql": sql}, "fields": []row{{"name": "poi"}, {"name": "sales"}},
		"params": []row{{"name": "min", "type": "number", "nullable": true}}}
}

func expectAPI(t *testing.T, out row, code int, expected string) {
	t.Helper()
	if out["code"] != float64(code) || out["traceId"] == "" || out["schemaVersion"] != "1.0.0" {
		t.Fatalf("期望 %d，收到 %+v", code, out)
	}
	raw, _ := json.Marshal(out["data"])
	if expected != "" && string(raw) != expected {
		t.Fatalf("期望 %s，收到 %s", expected, raw)
	}
}

func TestEndpointLifecycle(t *testing.T) {
	h := newHierarchyFixture(t)
	const base = "pdd/endpoints/"
	const route = "v1/tickets/sales"
	spec := endpointSpec("GET", "SELECT poi, SUM(cents) AS sales FROM ticket WHERE cents >= :min GROUP BY poi ORDER BY sales DESC")
	h.post(base+"inspect", spec, 200)
	save := func(revision int, status int) row {
		return h.post(base+"save", row{"spec": spec, "revision": revision}, status)
	}
	if a := save(0, 200); a["revision"] != float64(1) || a["online"] != false {
		t.Fatal(a)
	}
	save(0, 409)
	expectAPI(t, h.post(base+"debug", row{"apiId": "daily", "revision": 1, "args": row{"apiId": "daily", "min": 5001}}, 200), 0, `[{"poi":"001","sales":10000},{"poi":"003","sales":7000}]`)
	h.call("GET", route+"?apiId=daily", "", 401)
	h.key = h.post("pdd/metrics/key", row{"action": "create"}, 200)["key"].(string)
	h.post("pdd/metrics/key", row{"action": "create"}, 409)
	call := func(query string) row { return h.call("GET", route+"?"+query, "", 200) }
	expectAPI(t, call("apiId=daily"), 4041, "[]")
	h.post(base+"publish", row{"apiId": "daily", "revision": 1}, 200)
	expectAPI(t, call("apiId=daily"), 4031, "[]")
	h.post(base+"subscription", row{"apiId": "daily", "version": 1}, 200)
	cookie := h.cookie
	h.cookie = nil
	expectAPI(t, h.call("GET", "v1/other?apiId=daily", "", 200), 4041, "[]")
	expectAPI(t, h.post(route, row{"apiId": "daily"}, 200), 4005, "[]")
	h.call("GET", "pdd/serve/"+route+"?apiId=daily", "", 404)
	expectAPI(t, call("min=100"), 4001, "[]")
	for _, query := range []string{"min=3abc", "min=1&min=2", "other=x", "page=0", "pageSize=501"} {
		expectAPI(t, call("apiId=daily&"+query), 4002, "[]")
	}
	page := call("apiId=daily&page=2&pageSize=2")
	expectAPI(t, page, 0, `[{"poi":"003","sales":7000},{"poi":"002","sales":5000}]`)
	if page["total"] != float64(5) || page["pageSize"] != float64(2) {
		t.Fatal(page)
	}
	past := call("apiId=daily&page=6&pageSize=1")
	expectAPI(t, past, 3001, "[]")
	if past["total"] != float64(5) {
		t.Fatal(past)
	}
	h.stage = "pre"
	h.call("GET", route+"?apiId=daily", "", 401)
	h.stage = "dev"
	h.cookie = cookie
	spec["source"] = row{"kind": "sql", "sql": "SELECT poi, COUNT(*) AS sales FROM ticket WHERE cents >= :min GROUP BY poi"}
	save(2, 200)
	expectAPI(t, call("apiId=daily&min=9999"), 0, `[{"poi":"001","sales":10000}]`)
	expectAPI(t, h.post(base+"debug", row{"apiId": "daily", "revision": 3, "args": row{"apiId": "daily", "min": 9999}}, 200), 0, `[{"poi":"001","sales":1}]`)
	h.post(base+"publish", row{"apiId": "daily", "revision": 3}, 200)
	expectAPI(t, call("apiId=daily"), 4031, "[]")
	h.post(base+"subscription", row{"apiId": "daily", "version": 1}, 409)
	h.post(base+"subscription", row{"apiId": "daily", "version": 2}, 200)
	h.cookie = h.admin
	h.grant(1, `,"rows":{"ticket":{"field":"poi","values":["004"]}}`)
	expectAPI(t, call("apiId=daily"), 0, `[{"poi":"004","sales":2}]`)
	h.grant(2, `,"fields":{"ticket":["poi"]}`)
	expectAPI(t, call("apiId=daily"), 4031, "[]")
	h.grant(3, "")
	h.login("alice")
	h.post(base+"subscription", row{"apiId": "daily", "version": 2, "remove": true}, 200)
	expectAPI(t, call("apiId=daily"), 4031, "[]")
	h.post(base+"delete", row{"apiId": "daily", "revision": 4}, 422)
	h.post(base+"disable", row{"apiId": "daily", "revision": 4}, 200)
	expectAPI(t, call("apiId=daily"), 4041, "[]")
	h.post(base+"delete", row{"apiId": "daily", "revision": 5}, 200)
	if list := h.call("GET", "pdd/endpoints", "", 200); len(list["items"].([]any)) != 0 {
		t.Fatal(list)
	}
	save(0, 409)
}

func TestEndpointNestedModel(t *testing.T) {
	h := newHierarchyFixture(t)
	spec := endpointSpec("POST", "")
	spec["paging"] = false
	spec["source"] = row{"kind": "model", "models": []string{"ticket"}, "joins": []row{
		{"model": "codes", "conditions": []row{{"left": "poi", "right": "poi"}}},
	}}
	spec["fields"] = []row{{"name": "poi"}, {"name": "buyer"}, {"name": "scenic"}}
	spec["params"] = []row{{"name": "pairs", "type": "array", "itemType": "object", "children": []row{
		{"name": "site", "type": "string", "field": "poi"}, {"name": "name", "type": "string", "field": "buyer"},
	}}}
	h.post("pdd/endpoints/save", row{"spec": spec, "publish": true}, 200)
	h.post("pdd/endpoints/subscription", row{"apiId": "daily", "version": 1}, 200)
	h.key = h.post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	const route = "v1/tickets/sales"
	post := func(items string) row { return h.call("POST", route, `{"apiId":"daily","pairs":`+items+`}`, 200) }
	out := post(`[{"site":"001","name":"U1"},{"site":"004","name":"U3"}]`)
	expectAPI(t, out, 0, `[{"buyer":"U1","poi":"001","scenic":"A"},{"buyer":"U3","poi":"004","scenic":"C"}]`)
	if out["page"] != nil {
		t.Fatal("不分页的接口不应返回 page")
	}
	expectAPI(t, post("[]"), 4001, "[]")
	bad := post(`[{"site":"001","name":"U1"},{"site":2,"name":"x"}]`)
	expectAPI(t, bad, 4002, "[]")
	if !strings.Contains(fmt.Sprint(bad["msg"]), "pairs[1].site") {
		t.Fatal(bad)
	}
	expectAPI(t, h.call("POST", route, `{"apiId":"daily","apiId":"other"}`, 200), 4002, "[]")
}

func TestEndpointSQLAndTag(t *testing.T) {
	h := newHierarchyFixture(t)
	spec := endpointSpec("POST", `WITH tickets AS (SELECT poi,cents FROM ticket WHERE poi IN (:items[].site))
 SELECT a.poi, SUM(a.cents) AS sales FROM tickets a INNER JOIN codes b ON a.poi=b.poi
 WHERE b.scenic = :filter.scenic AND a.cents > 0 GROUP BY a.poi ORDER BY sales DESC`)
	spec["params"] = []row{
		{"name": "items", "type": "array", "itemType": "object", "children": []row{{"name": "site", "type": "string"}}},
		{"name": "filter", "type": "object", "nullable": true, "children": []row{{"name": "scenic", "type": "string"}}},
	}
	h.post("pdd/endpoints/save", row{"spec": spec, "publish": true}, 200)
	debug := func(revision int, args row) row {
		return h.post("pdd/endpoints/debug", row{"apiId": "daily", "revision": revision, "args": args}, 200)
	}
	args := row{"apiId": "daily", "items": []row{{"site": "004"}, {"site": "001"}}}
	expectAPI(t, debug(1, args), 0, `[{"poi":"001","sales":10000},{"poi":"004","sales":8000}]`)
	args["filter"] = row{"scenic": "C"}
	expectAPI(t, debug(1, args), 0, `[{"poi":"004","sales":8000}]`)
	args["filter"] = row{"scenic": "未知景区"}
	expectAPI(t, debug(1, args), 3001, "[]")
	spec["source"] = row{"kind": "tag", "tags": []string{"net", "buyers"}, "dimensions": []string{"scenic"}, "concepts": row{"scenic": 1}}
	spec["params"] = []row{{"name": "places", "type": "array", "itemType": "string", "field": "scenic"}}
	spec["fields"] = []row{{"name": "scenic"}, {"name": "net"}}
	h.post("pdd/endpoints/save", row{"spec": spec, "revision": 1, "publish": true}, 200)
	expectAPI(t, debug(2, row{"apiId": "daily", "places": []string{"A"}}), 0, `[{"net":13000,"scenic":"A"}]`)
}

func TestEndpointRejectsUnsupportedInputs(t *testing.T) {
	h := newHierarchyFixture(t)
	for _, sql := range []string{
		"SELECT poi,cents AS sales FROM unavailable_table",
		"SELECT poi,unknown AS sales FROM ticket",
		"SELECT poi,cents AS sales FROM other.ticket",
		"SELECT poi,:missing AS sales FROM ticket",
		"SELECT poi,:min AS sales FROM ticket",
		"SELECT a.poi,a.cents AS sales FROM ticket a JOIN codes b ON a.poi=b.poi AND a.cents>=:min",
	} {
		spec := endpointSpec("POST", sql)
		status := 422
		if strings.Contains(sql, "unavailable") || strings.Contains(sql, "unknown") || strings.Contains(sql, "other.ticket") {
			status = 403
		}
		h.post("pdd/endpoints/save", row{"spec": spec}, status)
	}
	if v, err := endpointValue([]byte("9007199254740993.25"), "DECIMAL"); err != nil || v != json.Number("9007199254740993.25") {
		t.Fatal(v, err)
	}
	if _, err := endpoint.ReadObject(strings.NewReader(`{"filters":{"a":1,"a":2}}`)); err == nil {
		t.Fatal("重复字段未拒绝")
	}
}

func TestEndpointTagConditions(t *testing.T) {
	h := newHierarchyFixture(t)
	spec := endpointSpec("POST", "")
	spec["source"] = row{"kind": "tag", "tags": []string{"net", "buyers"}, "dimensions": []string{"scenic"}, "concepts": row{"scenic": 1}}
	spec["fields"] = []row{{"name": "scenic"}, {"name": "net"}, {"name": "buyers"}}
	spec["params"] = []row{
		{"name": "exclude", "type": "array", "itemType": "string", "op": "!=", "field": "scenic", "nullable": true},
		{"name": "ranges", "type": "array", "itemType": "object", "children": []row{
			{"name": "start", "type": "string", "field": "scenic", "op": ">="},
			{"name": "end", "type": "string", "field": "scenic", "op": "<="},
		}},
	}
	h.post("pdd/endpoints/save", row{"spec": spec, "publish": true}, 200)
	check := func(args row) row {
		return h.post("pdd/endpoints/debug", row{"apiId": "daily", "revision": 1, "args": args}, 200)
	}
	args := row{"apiId": "daily", "ranges": []row{{"start": "A", "end": "A"}, {"start": "C", "end": "C"}}}
	expectAPI(t, check(args), 0, `[{"buyers":2,"net":13000,"scenic":"A"},{"buyers":2,"net":7500,"scenic":"C"}]`)
	args["exclude"] = []string{"A", "D"}
	expectAPI(t, check(args), 0, `[{"buyers":2,"net":7500,"scenic":"C"}]`)
	args["exclude"] = false
	expectAPI(t, check(args), 4002, "[]")
}

func TestEndpointRetainsColumnOwnerAndBindings(t *testing.T) {
	scope := endpoint.Scope{Database: "dev", Models: map[string]endpoint.Model{
		"orders": {Fields: []string{"id", "cents"}, AllFields: []string{"id", "city", "cents"}},
		"stores": {Fields: []string{"id", "city"}},
	}}
	spec := endpoint.Spec{ID: "report", Name: "订单", Path: "/v1/orders", Method: "POST", Source: endpoint.Source{
		Kind: "model", Models: []string{"orders"}, Joins: []endpoint.Join{{Model: "stores", Conditions: []endpoint.Condition{{Left: "id", Right: "id"}}}},
	}, Params: []endpoint.Param{{Name: "city", Type: "string", Field: "city"}}}
	if _, err := endpoint.Compile(spec, scope, nil); !errors.Is(err, endpoint.ErrScope) {
		t.Fatalf("授权收窄后不能改用门店的同名字段: %v", err)
	}
	spec.Source = endpoint.Source{Kind: "sql", SQL: "SELECT city FROM orders o JOIN stores s ON o.id=s.id"}
	spec.Params = nil
	if _, err := endpoint.Compile(spec, scope, nil); !errors.Is(err, endpoint.ErrScope) {
		t.Fatalf("SQL 同名列不能自动改绑: %v", err)
	}
	spec.Source.SQL = "SELECT id FROM orders WHERE COALESCE(:min,10) < cents AND id = 'abc'"
	spec.Params = []endpoint.Param{{Name: "min", Type: "number", Nullable: true}}
	q, err := endpoint.Compile(spec, scope, endpoint.Args{})
	if err != nil || len(q.Args) != 1 || q.Args[0] != "abc" || strings.Count(q.SQL, "?") != 1 {
		t.Fatalf("省略筛选后占位符错位: %+v, %v", q, err)
	}
	for _, body := range []string{`{"apiId":"report","min":[]}`, `{"apiId":"report","min":""}`} {
		args, err := endpoint.ReadObject(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if _, p := spec.Arguments(args); p == nil || p.Code != 4002 {
			t.Fatalf("不应把错误类型当作空值: %v", p)
		}
	}
}
