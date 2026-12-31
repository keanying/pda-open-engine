/**
 * [INPUT]: 跨城市购票样例、PDS 行授权、PDG 调度时间与 PDD 当前订阅。
 * [OUTPUT]: 验证坏批次恢复、授权收窄、版本变更、翻页一致性、超长筛选与审计。
 * [POS]: 使用 hierarchy_http_test 的隔离服务，从真实 HTTP 请求检查三模块的状态一致性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"strings"
	"testing"
	"time"
)

func scheduledGeography(t *testing.T) *hierarchyFixture {
	t.Helper()
	h := newHierarchyFixture(t)
	h.post("pdt/metrics/hierarchies", row{"definition": h.plan.Hierarchy, "confirmed": true}, 200)
	h.post("pdt/metrics/jobs", row{"code": "regions", "name": "每五分钟汇总", "mode": "scheduled", "interval": 5, "query": h.plan.Query}, 200)
	h.post("pdd/metrics/publish", row{"apiId": "region_view", "name": "分级报表", "method": "POST", "mode": "materialized", "job": JobRef{"regions", 1}}, 200)
	h.key = h.post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	h.subscribe(200)
	return h
}

func (h *hierarchyFixture) subscribe(want int) {
	h.t.Helper()
	prev := h.cookie
	h.cookie = h.admin
	defer func() { h.cookie = prev }()
	h.post("pdd/metrics/subscription", row{"apiId": "region_view", "revision": 1, "account": "alice"}, want)
}

func (h *hierarchyFixture) invoke(data row, want int) row {
	h.t.Helper()
	prev := h.cookie
	h.cookie = nil
	defer func() { h.cookie = prev }()
	if data["apiId"] == nil {
		data["apiId"] = "region_view"
	}
	res := h.post("pdd/invoke", data, 200)
	if res["code"] != float64(want) {
		h.t.Fatalf("期望业务码 %d，得到 %v", want, res)
	}
	return res
}

func (h *hierarchyFixture) tick(at time.Time, success bool) {
	h.t.Helper()
	err := h.runtime.Tick(context.Background(), "dev", at)
	if (err == nil) != success {
		h.t.Fatalf("调度预期成功 %v，实际 %v", success, err)
	}
}

func (h *hierarchyFixture) bookItem(kind string) row {
	h.t.Helper()
	items := h.call("GET", "pdd/metrics", "", 200)[kind].([]any)
	if len(items) != 1 {
		h.t.Fatalf("目录不完整 %s: %v", kind, items)
	}
	return items[0].(map[string]any)
}

func TestScheduledRecoveryAcrossLevels(t *testing.T) {
	h := scheduledGeography(t)
	at := time.Now().Add(-30 * time.Minute).Truncate(time.Minute)
	h.tick(at, true)
	first := h.invoke(row{}, 0)
	batch := first["batch"]
	for _, level := range []string{"province", "city", "scenic"} {
		if r := h.invoke(row{"level": level}, 0); r["batch"] != batch {
			t.Fatal("切换层级时换批", r)
		}
	}
	if _, err := h.source.Exec("UPDATE ticket SET cents=20000 WHERE poi='001'; INSERT INTO region VALUES('A','安顺','贵州')"); err != nil {
		t.Fatal(err)
	}
	h.tick(at.Add(4*time.Minute), true)
	h.tick(at.Add(5*time.Minute), false)
	state := h.bookItem("services")["refresh"].(map[string]any)
	if state["state"] != "failed" || state["batch"] != batch {
		t.Fatal(state)
	}
	args := row{"level": "scenic", "path": row{"province": "贵州", "city": "贵阳"}, "batch": batch}
	previous := h.invoke(args, 0)
	if previous["batch"] != batch || previous["data"].([]any)[0].(map[string]any)["net"] != float64(13000) {
		t.Fatal(previous)
	}
	old := h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1, "batch": batch}, 200)
	if old["batchState"] != "failed" || previous["batchState"] != "failed" {
		t.Error("失败后必须标明沿用旧批次", old["batchState"], previous["batchState"])
	}
	if _, err := h.source.Exec("DELETE FROM region WHERE scenic='A' AND city='安顺'"); err != nil {
		t.Fatal(err)
	}
	h.tick(at.Add(10*time.Minute), true)
	h.invoke(args, 4091)
	delete(args, "batch")
	next := h.invoke(args, 0)
	if next["batch"] == batch || next["data"].([]any)[0].(map[string]any)["net"] != float64(23000) || next["batchState"] != "ready" {
		t.Fatal(next)
	}
	h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1, "batch": batch}, 409)
}

func TestScopeChangeDoesNotAdvertiseOldBatch(t *testing.T) {
	h := scheduledGeography(t)
	h.tick(time.Now().Add(-time.Hour), true)
	old := h.invoke(row{}, 0)["batch"]
	h.cookie = h.admin
	h.grant(1, `,"rows":{"ticket":{"field":"poi","values":["001","002"]},"returned":{"field":"scenic","values":["A"]}}`)
	h.login("alice")
	h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1}, 409)
	h.invoke(row{}, 4091)
	for _, kind := range []string{"jobs", "services"} {
		state := h.bookItem(kind)["refresh"].(map[string]any)
		if state["state"] != "scope_changed" || state["batch"] == old || state["ready"] != float64(0) {
			t.Errorf("范围变化后目录仍显示旧批次 %v", state)
		}
	}
	h.post("pdt/metrics/jobs/refresh", row{"jobId": "regions", "revision": 1}, 200)
	live := h.invoke(row{"level": "city"}, 0)
	if live["batch"] == old || live["total"] != float64(1) || live["data"].([]any)[0].(map[string]any)["net"] != float64(13000) {
		t.Fatal(live)
	}
}

func TestFixedPageRequiresBatch(t *testing.T) {
	h := scheduledGeography(t)
	h.tick(time.Now().Add(-time.Hour), true)
	first := h.invoke(row{"pageSize": 1}, 0)
	h.invoke(row{"page": 2, "pageSize": 1}, 4002)
	h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1, "page": 2, "pageSize": 1}, 400)
	next := h.invoke(row{"page": 2, "pageSize": 1, "batch": first["batch"]}, 0)
	if next["data"].([]any)[0].(map[string]any)["province"] == first["data"].([]any)[0].(map[string]any)["province"] {
		t.Fatal(next)
	}
}

func TestRebindServiceRequiresCurrentJob(t *testing.T) {
	h := scheduledGeography(t)
	h.post("pdt/metrics/jobs", row{"code": "regions", "revision": 1, "name": "按城市", "mode": "precomputed", "query": h.plan.Query}, 200)
	if h.bookItem("services")["stale"] != true {
		t.Fatal("应显示旧引用")
	}
	h.invoke(row{}, 4091)
	h.cookie = h.admin
	h.post("pdd/metrics/subscription", row{"apiId": "region_view", "revision": 1, "account": "alice", "remove": true}, 200)
	h.subscribe(409)
	h.invoke(row{}, 4031)
}

func TestInvocationFilterErrors(t *testing.T) {
	h := newHierarchyFixture(t)
	h.post("pdd/metrics/publish", row{"apiId": "region_view", "name": "按售票点查询", "method": "POST", "mode": "realtime", "parameters": []string{"site"}, "query": Query{Metrics: []string{"paid"}, Group: []string{"site"}}}, 200)
	h.key = h.post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	h.subscribe(200)
	h.invoke(row{"params": row{"site": []string{strings.Repeat("A", 513)}}}, 4002)
	h.invoke(row{"params": row{"site": []string{}}}, 4002)
	h.invoke(row{"params": row{"other": []string{"A"}}}, 4002)
	h.invoke(row{"level": "city"}, 4002)
	h.invoke(row{"batch": "older"}, 4002)
	h.invoke(row{"params": row{"site": []string{"001", "002"}}, "page": 2, "pageSize": 1}, 0)
}
