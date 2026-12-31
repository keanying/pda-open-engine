/**
 * [INPUT]: 已登记的净支付及人均净支付、一级和多级依赖版本、单位冲突与旧架构请求。
 * [OUTPUT]: 验证编辑期间的版本冲突、无关改版、受限复核与修复、旧请求兼容和已冻结任务。
 * [POS]: PDT 预览与保存共用版本约束，PDQ 查询继续核对全部版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import "testing"

func TestDraftDependencyVersions(t *testing.T) {
	h := newHierarchyFixture(t)
	save, preview := "pdt/metrics", "pdt/metrics/preview"
	versions := row{"paid": 1, "refund": 1, "net": 1, "buyers": 1}
	per := h.plan.Definitions["per"]
	draft := row{"definition": per, "versions": versions}
	h.post(preview, draft, 200)
	h.post(save, row{"revision": 1, "definition": h.plan.Definitions["goal"]}, 200)
	h.post(preview, draft, 200)
	// 展开的依赖中支付金额已改版。人均净支付没有直接引用它。
	paid := h.plan.Definitions["paid"]
	paid.Aggregate = "MAX"
	h.post(save, row{"definition": paid, "revision": 1}, 200)
	h.post(preview, draft, 409)
	draft["revision"] = 1
	h.post(save, draft, 409)
	versions["paid"] = 2
	delete(versions, "refund")
	h.post(save, draft, 409)
	versions["refund"] = 1
	versions["goal"] = 2
	h.post(save, draft, 409)
	delete(versions, "goal")
	if got := h.post(save, draft, 200)["revision"]; got != float64(2) {
		t.Fatal(got)
	}
	delete(draft, "revision")
	h.post(preview, draft, 200)
	h.post(preview, row{"definition": per}, 200)
	h.post(save, row{"definition": per, "revision": 2}, 200)
}

func TestFormulaChangeKeepsFrozenJob(t *testing.T) {
	h := newHierarchyFixture(t)
	h.post("pdt/metrics/jobs", row{"code": "before", "name": "改版前净额", "mode": "precomputed", "query": Query{Metrics: []string{"net"}}}, 200)
	revised := h.plan.Definitions["paid"]
	revised.Aggregate = "MAX"
	h.post("pdt/metrics", row{"definition": revised, "revision": 1}, 200)
	h.post("pdt/metrics/jobs/refresh", row{"jobId": "before", "revision": 1}, 200)
	fixed := h.post("pdq/metrics/batch", row{"code": "before", "revision": 1}, 200)
	newest := h.post("pdq/metrics/query", row{"query": Query{Metrics: []string{"net"}}}, 200)
	amount := func(v row) any { return v["data"].([]any)[0].(map[string]any)["net"] }
	if amount(fixed) != float64(30500) || amount(newest) != float64(6500) {
		t.Fatal(fixed, newest)
	}
}

func TestUnitMismatchCanBeRepairedWithoutLosingVersion(t *testing.T) {
	h := newHierarchyFixture(t)
	def := h.plan.Definitions["refund"]
	def.Unit = "元"
	h.post("pdt/metrics", row{"definition": def, "revision": 1}, 200)
	counts := func(module string, valid, issues int) row {
		t.Helper()
		book := h.call("GET", module+"/metrics", "", 200)
		review, _ := book["reviewMetrics"].([]any)
		if len(book["metrics"].([]any)) != valid || len(review) != issues {
			t.Fatalf("%s 可用 %d 应为 %d，需复核 %d 应为 %d", module, len(book["metrics"].([]any)), valid, len(review), issues)
		}
		return book
	}
	book := counts("pdt", 4, 2)
	for _, item := range book["reviewMetrics"].([]any) {
		m := item.(map[string]any)
		if (m["code"] != "net" && m["code"] != "per") || m["revision"] != float64(1) || m["problem"] == "" || m["body"] == nil {
			t.Fatal(m)
		}
	}
	counts("pdq", 4, 0)
	counts("pdd", 4, 0)
	h.post("pdq/metrics/query", row{"query": Query{Metrics: []string{"net"}}}, 422)
	// 失去退款字段后不能借复核列表继续看组合定义。
	h.cookie = h.admin
	h.grant(1, `,"fields":{"returned":["scenic"]}`)
	h.login("alice")
	counts("pdt", 3, 0)
	h.cookie = h.admin
	h.grant(2, "")
	h.login("alice")
	fix := h.plan.Definitions["net"]
	fix.Formula.Right = "goal"
	h.post("pdt/metrics", row{"definition": fix, "revision": 1, "versions": row{"paid": 1, "goal": 1}}, 200)
	counts("pdt", 6, 0)
	counts("pdq", 6, 0)
}
