/**
 * [INPUT]: 景区隔离库、真实 PDS 会话、已登记指标、任务和两类服务的发布版本。
 * [OUTPUT]: 核对来源、反向连线、重名、追问、旧版引用、停用和撤权后的隔离。
 * [POS]: 指标口径的 HTTP 回归。真实模型选择与浏览器展示另由 pdtBrowser.js 复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
)

func TestLineageBothDirections(t *testing.T) {
	h := newHierarchyFixture(t)
	target := row{"kind": "metric", "code": "per"}
	got := h.post("pdt/metrics/lineage", target, 200)
	if !reflect.DeepEqual(got, h.post("pdq/metrics/lineage", target, 200)) {
		t.Fatal("两端口径不一致")
	}
	var view lineageView
	read := func(kind, code string) lineageView {
		t.Helper()
		out := h.post("pdq/metrics/lineage", lineageTarget{Kind: kind, Code: code}, 200)
		raw, _ := json.Marshal(out)
		var v lineageView
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	keys := func(nodes []lineageNode) []string {
		var result []string
		for _, node := range nodes {
			result = append(result, node.Code)
		}
		return result
	}
	view = read("metric", "per")
	if view.Definition.Formula.Op != "/" || view.Unit != "(分/人)" || len(view.Versions) != 5 ||
		!slices.Equal(keys(view.Upstream), []string{"net", "buyers"}) || len(view.Downstream) != 0 || len(view.Sources) != 3 {
		t.Fatal(view)
	}
	net := read("metric", "net")
	if !net.Definition.Formula.ZeroMissing || !slices.Equal(keys(net.Upstream), []string{"paid", "refund"}) ||
		!slices.Equal(keys(net.Downstream), []string{"per"}) {
		t.Fatal(net)
	}
	leaf := read("metric", "paid")
	if leaf.Upstream[0].Code != "ticket" || leaf.Upstream[0].Field != "cents" || leaf.Definition.Aggregate != "SUM" {
		t.Fatal(leaf)
	}
	model := read("model", "ticket")
	if !slices.Equal(keys(model.Downstream), []string{"buyers", "paid"}) || !slices.Contains(model.Downstream[1].Fields, "poi") {
		t.Fatal(model)
	}
	def := h.plan.Definitions["paid"]
	def.Filters = []Filter{{Field: "buyer", Op: "!=", Value: "sample"}}
	def.Description = "剔除样本买家"
	h.post("pdt/metrics", row{"revision": 1, "definition": def}, 200)
	if !slices.Contains(read("model", "ticket").Downstream[1].Fields, "buyer") || read("metric", "paid").Definition.Description != def.Description {
		t.Fatal("未保留筛选列与业务口径")
	}
	target["versions"] = view.Versions
	h.post("pdq/metrics/lineage", target, 409)
	h.post("pdt/metrics/lineage", row{"kind": "field", "code": "ticket"}, 400)
	h.post("pdt/metrics/lineage", row{"kind": "model", "code": "unknown"}, 403)
}

func TestLineagePublicationsAndRevocation(t *testing.T) {
	h := newHierarchyFixture(t)
	path := "pdt/metrics/lineage"
	query := Query{Metrics: []string{"net"}}
	h.post("pdt/metrics/jobs", row{"code": "frozen", "name": "冻结净额", "mode": "precomputed", "query": query}, 200)
	h.post("pdd/metrics/publish", row{"apiId": "live", "name": "实时净额", "method": "GET", "mode": "realtime", "query": query}, 200)
	spec := endpointSpec("POST", "")
	spec["params"] = []row{}
	spec["source"] = row{"kind": "tag", "tags": []string{"net"}}
	spec["fields"] = []row{{"name": "net"}}
	h.post("pdd/endpoints/save", row{"spec": spec}, 200)
	paid := row{"kind": "metric", "code": "paid"}
	net := row{"kind": "metric", "code": "net"}
	if uses := h.post(path, paid, 200)["uses"].([]any); len(uses) != 2 {
		t.Fatal("草稿计入下游", uses)
	}
	h.post("pdd/endpoints/publish", row{"apiId": "daily", "revision": 1}, 200)
	for _, use := range h.post(path, paid, 200)["uses"].([]any) {
		item := use.(map[string]any)
		if item["indirect"] != true || item["historical"] != false {
			t.Fatal(item)
		}
	}
	d := h.plan.Definitions["paid"]
	d.Aggregate = "MAX"
	h.post("pdt/metrics", row{"revision": 1, "definition": d}, 200)
	uses := h.post(path, net, 200)["uses"].([]any)
	if len(uses) != 3 {
		t.Fatal(uses)
	}
	for _, use := range uses {
		item := use.(map[string]any)
		if item["indirect"] != false || item["historical"] != true || item["metricRevision"] != float64(1) {
			t.Fatal(item)
		}
	}
	h.post("pdd/endpoints/disable", row{"apiId": "daily", "revision": 2}, 200)
	if uses := h.post(path, paid, 200)["uses"].([]any); len(uses) != 2 {
		t.Fatal(uses)
	}
	h.cookie = h.admin
	h.call("PUT", "pdg/session/accounts/alice", `{"revision":1,"roles":["developer"],"modules":["PDT","PDQ"],"data":{"allModels":true,"allTags":true}}`, 200)
	h.login("alice")
	if uses := h.post(path, paid, 200)["uses"].([]any); len(uses) != 1 || uses[0].(map[string]any)["kind"] != "job" {
		t.Fatal(uses)
	}
	h.cookie = h.admin
	h.call("PUT", "pdg/session/accounts/alice", `{"revision":2,"roles":["developer"],"modules":["PDT","PDQ","PDD"],"data":{"models":["ticket"],"fields":{"ticket":["poi","cents"]},"tags":["paid","net","buyers"]}}`, 200)
	h.login("alice")
	h.post(path, net, 403)
	h.post(path, row{"kind": "model", "code": "returned"}, 403)
	for _, subject := range []row{paid, {"kind": "model", "code": "ticket"}} {
		raw, _ := json.Marshal(h.post(path, subject, 200))
		for _, text := range []string{"net", "buyer", "refund", "returned", "冻结净额", "实时净额"} {
			if strings.Contains(string(raw), text) {
				t.Fatalf("越权显示 %s: %s", text, raw)
			}
		}
	}
}

func TestLineageQuestions(t *testing.T) {
	for _, text := range []string{"人均净支付怎么算的？", "买家数的口径是什么", "它来自哪里", "谁引用了它", "净支付的下游有哪些", "退款金额用到了哪张表", "查 ticket 的血缘", "谁使用它", "哪些 API 调用了净支付？"} {
		if !asksLineage(text) {
			t.Error(text)
		}
	}
	for _, text := range []string{"按月计算成交金额", "查看净支付", "按原口径统计各城市的退款金额", "加上买家数"} {
		if asksLineage(text) {
			t.Error(text)
		}
	}
}

func TestLineageChatReadsCatalogOnly(t *testing.T) {
	h := newHierarchyFixture(t)
	env := *h.runtime["dev"]
	env.catalog.Tags = map[string]string{"paid": "支付金额", "refund": "退款金额", "buyers": "买家数", "net": "净支付", "per": "人均净支付", "goal": "城市目标"}
	r := request{environment: &env, Request: httptest.NewRequest("POST", "/", nil), audit: &event{}, user: auth.Account{
		ID: "alice", Roles: []string{"developer"}, Modules: []string{"PDT", "PDQ"}, Data: &auth.DataAccess{AllModels: true, AllTags: true},
	}}
	read := func(in assistance) lineageView {
		t.Helper()
		got, err := r.planConversation(nil, in)
		if err != nil {
			t.Fatal(err)
		}
		reply, ok := got.(row)
		if !ok || len(reply) != 1 || reply["lineage"] == nil {
			t.Fatal(in.Question, got)
		}
		return reply["lineage"].(lineageView)
	}
	v := read(assistance{Question: "人均净支付怎么算的？"})
	if v.Focus.Code != "per" || len(v.Upstream) != 2 {
		t.Fatal(v)
	}
	// 即使模型不可用，来自目录的精确选择也能返回待确认的方案。
	in := assistance{Question: "查看人均净支付", Selected: &lineageTarget{Kind: "metric", Code: "per", Versions: v.Versions}}
	for _, input := range []assistance{in, {Question: in.Question}} {
		got, err := r.planConversation(nil, input)
		if err != nil {
			t.Fatal(err)
		}
		q := got.(row)["query"].(Query)
		if !slices.Equal(q.Metrics, []string{"per"}) || len(q.Group) != 0 || !reflect.DeepEqual(q.Versions, v.Versions) {
			t.Fatal(q)
		}
	}
	mismatch := in
	mismatch.Question = "查看净支付"
	if _, err := r.planConversation(nil, mismatch); err != conflict {
		t.Fatal(err)
	}
	follow := assistance{Question: "它的数据从哪里来？", History: []string{"查看人均净支付"},
		Previous: &previousPlan{Query: Query{Metrics: []string{"per"}, Versions: v.Versions}}}
	if item := read(follow); item.Focus.Code != "per" || len(item.Sources) != 3 {
		t.Fatal(item)
	}
	if item := read(assistance{Question: "ticket 的下游有哪些？"}); item.Focus.Kind != "model" || len(item.Downstream) != 2 {
		t.Fatal(item)
	}
	ask := func(in assistance) {
		t.Helper()
		got, err := r.planConversation(nil, in)
		reply, ok := got.(agent.Answer)
		if err != nil || !ok || reply.Ask == "" || reply.Draft != "" {
			t.Fatal(got, err)
		}
	}
	ask(assistance{Question: "净支付和退款金额怎么算"})
	for _, text := range []string{"另一个指标的口径是什么？", "那毛利额的口径呢？", "这个未登记指标怎么算"} {
		ask(assistance{Question: text, History: follow.History, Previous: follow.Previous})
	}
	for _, text := range []string{"那它的下游呢", "这个指标的来源", "哪些 API 引用了它？", "谁使用它"} {
		if item := read(assistance{Question: text, History: follow.History, Previous: follow.Previous}); item.Focus.Code != "per" {
			t.Fatal(text, item)
		}
	}
	follow.Previous.Query.Versions["paid"]++
	if _, err := r.planConversation(nil, follow); err != conflict {
		t.Fatal(err)
	}
	if _, err := r.planConversation(nil, in); err != conflict {
		t.Fatal(err)
	}
	r.user.Data = &auth.DataAccess{Models: []string{"ticket"}, Tags: []string{"paid"}}
	ask(assistance{Question: "人均净支付的口径是什么"})
	ask(follow)
	if item := read(assistance{Question: "支付金额的下游"}); len(item.Downstream) > 0 || len(item.Uses) > 0 {
		t.Fatal(item)
	}
}
