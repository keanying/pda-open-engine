/**
 * [INPUT]: 真实登录和订阅接口、现场计算来源、关系层级与独立 API 版本。
 * [OUTPUT]: 验证手动计算、刷新边界、密钥撤销、服务重启用和授权审计。
 * [POS]: 补齐独立服务场景。引用 PDT 任务的调用和调度恢复见 batch_scenarios_test.go。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStandaloneAPIRefreshAndReissue(t *testing.T) {
	h := newHierarchyFixture(t)
	h.post("pdt/metrics/hierarchies", row{"confirmed": true, "definition": h.plan.Hierarchy}, 200)
	const publish = "pdd/metrics/publish"
	const refresh = "pdd/metrics/refresh"
	const key = "pdd/metrics/key"
	const service = "region_view"
	q := h.plan.Query
	q.Hierarchy.Finest = "city"
	req := row{"apiId": service, "name": "省市简报", "mode": "precomputed", "method": "POST", "query": q}
	h.post(publish, req, 200)
	h.key = h.post(key, row{"action": "rotate"}, 200)["key"].(string)
	h.subscribe(200)
	h.invoke(row{}, 4091)
	h.post(refresh, row{"apiId": service, "revision": 2}, 409)
	latest := h.post(refresh, row{"apiId": service, "revision": 1}, 200)
	first := h.invoke(row{"level": "city", "path": row{"province": "贵州"}}, 0)
	if first["total"] != float64(2) || first["batch"] != latest["batch"] || first["batchState"] != "ready" {
		t.Fatal(first)
	}
	h.invoke(row{"level": "scenic"}, 4002)
	h.invoke(row{"level": "city", "path": row{"province": "未知"}}, 3001)
	h.invoke(row{"params": row{"site": []string{"A"}}}, 4002)
	if _, err := h.source.Exec("DELETE FROM region WHERE scenic='A'"); err != nil {
		t.Fatal(err)
	}
	h.post(refresh, row{"apiId": service, "revision": 1}, 422)
	prev := h.invoke(row{}, 0)
	if prev["batchState"] != "failed" || prev["batch"] != first["batch"] {
		t.Fatal(prev)
	}
	if _, err := h.source.Exec("INSERT INTO region VALUES ('A','贵阳','贵州')"); err != nil {
		t.Fatal(err)
	}
	h.post(refresh, row{"apiId": service, "revision": 1}, 200)
	h.invoke(row{"batch": first["batch"]}, 4091)

	old := h.key
	h.post(key, row{"action": "revoke"}, 200)
	h.post(key, row{"action": "revoke"}, 200)
	alice := h.cookie
	h.cookie = nil
	h.post("pdd/invoke", row{"apiId": service}, 401)
	h.cookie = alice
	h.key = h.post(key, row{"action": "rotate"}, 200)["key"].(string)
	h.invoke(row{}, 0)
	h.post(publish, row{"apiId": service, "revision": 1, "disabled": true}, 200)
	h.invoke(row{}, 4041)
	h.post(refresh, row{"apiId": service, "revision": 2}, 409)
	h.post(publish, row{"apiId": service, "revision": 2, "disabled": true}, 409)
	req["revision"] = 2
	h.post(publish, req, 200)
	h.invoke(row{}, 4031)
	h.cookie = h.admin
	h.post("pdd/metrics/subscription", row{"apiId": service, "revision": 3, "account": "alice"}, 200)
	h.cookie = alice
	h.invoke(row{}, 4091)
	h.post(refresh, row{"apiId": service, "revision": 3}, 200)
	if latest := h.invoke(row{}, 0); latest["revision"] != float64(3) || latest["batch"] == first["batch"] {
		t.Fatal(latest)
	}
	h.cookie = h.admin
	entries := h.call("GET", "pdd/metrics/history", "", 200)
	raw, _ := json.Marshal(entries)
	for _, v := range []string{"service.disable", "service.refresh", "key.revoke"} {
		if !strings.Contains(string(raw), v) {
			t.Error("缺少审计", v)
		}
	}
	if strings.Contains(string(raw), old) || strings.Contains(string(raw), h.key) || strings.Contains(string(raw), "贵州") {
		t.Error("审计中出现请求明细")
	}
}

func TestInvalidRefreshTarget(t *testing.T) {
	h := scheduledGeography(t)
	const refresh = "pdd/metrics/refresh"
	h.post(refresh, row{"apiId": "region_view", "revision": 1}, 422)
	h.post("pdd/metrics/publish", row{"apiId": "live", "method": "GET", "mode": "realtime", "name": "实时省市", "query": h.plan.Query}, 200)
	h.post(refresh, row{"apiId": "live", "revision": 1}, 422)
	h.post(refresh, row{"jobId": "regions", "revision": 1}, 400)
	h.post(refresh, row{"apiId": "live", "jobId": "regions", "revision": 1}, 400)
	h.post("pdt/metrics/jobs/refresh", row{"apiId": "region_view", "jobId": "regions", "revision": 1}, 400)
	h.post("pdt/metrics/jobs/refresh", row{"jobId": "regions"}, 400)
}

func TestInvalidAPIParametersCannotPublish(t *testing.T) {
	h := newHierarchyFixture(t)
	q := Query{Metrics: []string{"paid"}, Group: []string{"site"}}
	for _, tc := range []struct {
		mode   string
		params []string
		status int
	}{
		{"invalid", nil, 400}, {"materialized", nil, 400}, {"realtime", []string{"site", "site"}, 422},
		{"realtime", []string{"other"}, 422}, {"precomputed", []string{"site"}, 422}, {"scheduled", []string{"site"}, 422},
	} {
		h.post("pdd/metrics/publish", row{"apiId": "test", "name": "错误发布", "method": "POST", "mode": tc.mode, "query": q, "parameters": tc.params}, tc.status)
	}
	q.Where = map[string][]string{"site": {"A"}}
	h.post("pdd/metrics/publish", row{"apiId": "test", "name": "冲突", "method": "GET", "mode": "realtime", "query": q, "parameters": []string{"site"}}, 422)
	if n := len(h.call("GET", "pdd/metrics", "", 200)["services"].([]any)); n != 0 {
		t.Fatal("错误请求产生服务版本")
	}
}
