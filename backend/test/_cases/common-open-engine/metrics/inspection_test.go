/**
 * [INPUT]: 分环境的概念版本、宽表和分表归属、行授权、未登记的指标草稿。
 * [OUTPUT]: 检验画布只读核对、空码与多重归属提示、跨表断点、预览上下钻取和授权撤回。
 * [POS]: 覆盖 PDT 编辑过程。复用实际接口与临时 SQLite 来源，不写业务实例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"strings"
	"testing"
)

func (h *hierarchyFixture) inspect(want int) []any {
	h.t.Helper()
	r := h.post("pdt/metrics/hierarchies/check", row{"definition": h.plan.Hierarchy}, want)
	if want != 200 {
		return nil
	}
	edges, ok := r["edges"].([]any)
	if !ok || len(edges) != 2 {
		h.t.Fatal(r)
	}
	return edges
}

func TestHierarchyCheckBeforeSave(t *testing.T) {
	h := newHierarchyFixture(t)
	check := func(item any, rows, children, parents, emptyRows, bad, missing int) {
		t.Helper()
		edge := item.(map[string]any)
		for key, want := range map[string]int{"rows": rows, "children": children, "parents": parents, "emptyRows": emptyRows, "invalidParents": bad, "missingNext": missing} {
			if edge[key] != float64(want) {
				t.Fatalf("%s 期望 %d，实际 %v", key, want, edge)
			}
		}
	}
	items := h.inspect(200)
	check(items[0], 4, 4, 3, 0, 0, 0)
	check(items[1], 4, 3, 2, 0, 0, 0)
	if len(h.call("GET", "pdt/metrics", "", 200)["hierarchies"].([]any)) != 0 {
		t.Fatal("检查不应发布层级")
	}
	if _, err := h.source.Exec(`INSERT INTO region VALUES
 ('A','安顺','贵州'),('E',NULL,'贵州'),('F','  ','贵州'),(NULL,'贵阳','贵州'),('','安顺','贵州'),('G','贵阳','错误省份');`); err != nil {
		t.Fatal(err)
	}
	items = h.inspect(200)
	check(items[0], 10, 7, 3, 2, 3, 0)
	check(items[1], 10, 3, 2, 2, 1, 0)
	raw, _ := json.Marshal(items)
	if strings.Contains(string(raw), "错误省份") {
		t.Fatal("检测摘要不得带出真实编码")
	}
	h.cookie = h.admin
	h.grant(1, `,"rows":{"region":{"field":"province","values":["云南"]}}`)
	h.login("alice")
	items = h.inspect(200)
	check(items[0], 1, 1, 1, 0, 0, 0)
	check(items[1], 1, 1, 1, 0, 0, 0)
	h.cookie = h.admin
	h.grant(2, `,"fields":{"region":["city","scenic"]}`)
	h.login("alice")
	h.inspect(403)
}

func TestHierarchyCheckDisconnectedModels(t *testing.T) {
	h := newHierarchyFixture(t)
	// 改用两张表。城市码在上级模型内缺失，不能被内连接吞掉。
	h.plan.Hierarchy.Levels[0].Via = &Mapping{Model: "codes", From: "scenic", To: "poi"}
	if _, err := h.source.Exec(`DELETE FROM codes;
 INSERT INTO codes VALUES ('贵阳','A'),('贵阳','B'),('未登记','C'),('昆明','D');`); err != nil {
		t.Fatal(err)
	}
	items := h.inspect(200)
	if items[0].(map[string]any)["missingNext"] != float64(1) {
		t.Fatal(items)
	}
	if _, err := h.source.Exec("DELETE FROM region"); err != nil {
		t.Fatal(err)
	}
	items = h.inspect(200)
	if items[0].(map[string]any)["missingNext"] != float64(4) || items[1].(map[string]any)["rows"] != float64(0) {
		t.Fatal(items)
	}
}

func TestPDTPreviewMatchesQuery(t *testing.T) {
	h := newHierarchyFixture(t)
	h.post("pdt/metrics/hierarchies", row{"definition": h.plan.Hierarchy, "confirmed": true}, 200)
	preview := row{"definition": h.plan.Definitions["net"], "hierarchy": h.plan.Query.Hierarchy}
	q := h.plan.Query
	q.Metrics = []string{"net"}
	for _, n := range []Navigation{{Level: "province"}, {Level: "city", Path: map[string]string{"province": "贵州"}}, {Level: "scenic", Path: map[string]string{"province": "贵州", "city": "贵阳"}}} {
		preview["level"], preview["path"] = n.Level, n.Path
		mock := h.post("pdt/metrics/preview", preview, 200)
		live := h.post("pdq/metrics/query", row{"query": q, "level": n.Level, "path": n.Path}, 200)
		for _, k := range []string{"data", "hierarchy", "units", "total"} {
			a, _ := json.Marshal(mock[k])
			b, _ := json.Marshal(live[k])
			if string(a) != string(b) {
				t.Fatal("预览与查询结果不一致", n, k, string(a), string(b))
			}
		}
	}
	draft := Definition{Code: "net", Formula: &Formula{Left: "paid", Op: "-", Right: "goal"}}
	preview["definition"] = draft
	h.post("pdt/metrics/preview", preview, 422)
	preview["level"], preview["path"] = "city", map[string]string{"province": "贵州"}
	cities := h.post("pdt/metrics/preview", preview, 200)
	if cities["hierarchy"].(map[string]any)["down"] != nil || cities["total"] != float64(2) {
		t.Fatal("组合口径不应拆出城市以下的目标", cities)
	}
	check := h.post("pdq/metrics/query", row{"query": q, "level": "scenic"}, 200)
	if check["total"] != float64(4) {
		t.Fatal("预览不得覆盖已登记定义", check)
	}
	h.post("pdt/metrics/hierarchies", row{"definition": h.plan.Hierarchy, "revision": 1, "confirmed": true}, 200)
	h.post("pdt/metrics/preview", preview, 409)
}
