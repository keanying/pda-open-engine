/**
 * [INPUT]: 独立景区订单、退款、编码对照表与 PDS 权限。
 * [OUTPUT]: 验证只暴露授权来源。核对同名异义、异码归并、版本、空值、重复映射及单位约束。
 * [POS]: 分别验证编译和实际执行。拒绝丢失或放大记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"pda-open-engine/backend/common-open-engine/auth"
	"strings"
	"testing"
)

func TestConceptAlignment(t *testing.T) {
	w, c, u, _ := scene(t)
	ctx := context.Background()
	_, err := w.db.Exec(`CREATE TABLE ticket(poi_id TEXT,cents INTEGER);
 CREATE TABLE returned(scenic_id TEXT,cents INTEGER);
 CREATE TABLE codes(poi_id TEXT,scenic_id TEXT,area TEXT);
 INSERT INTO ticket VALUES('001',1500),('002',3000),('001',500),('003',700);
 INSERT INTO returned VALUES('A',300),('B',100);
 INSERT INTO codes VALUES('001','A','east'),('002','A','east'),('003','B','west');`)
	if err != nil {
		t.Fatal(err)
	}
	c.Models["ticket"] = auth.CatalogModel{Fields: []string{"poi_id", "cents"}}
	c.Models["returned"] = auth.CatalogModel{Fields: []string{"scenic_id", "cents"}}
	c.Models["codes"] = auth.CatalogModel{Fields: []string{"poi_id", "scenic_id", "area"}}
	scenic := Concept{Code: "scenic", Name: "景区", Kind: "entity", Meaning: "按景区标准编号归集", Space: "景区编码",
		Bindings: []Binding{{Model: "ticket", Field: "poi_id", Space: "POI"}, {Model: "returned", Field: "scenic_id", Space: "景区编码"}}}
	pay := Definition{Code: "paid", Model: "ticket", Dimensions: map[string]string{"scenic": "poi_id"}, Field: "cents", Aggregate: "SUM", Unit: "分"}
	refund := Definition{Code: "refund", Model: "returned", Dimensions: map[string]string{"scenic": "scenic_id"}, Field: "cents", Aggregate: "SUM", Unit: "分"}
	net := Definition{Code: "net", Formula: &Formula{Left: "paid", Right: "refund", Op: "-"}}
	p := Plan{Query: Query{Group: []string{"scenic"}, Metrics: []string{"net"}}, Definitions: map[string]Definition{"paid": pay, "refund": refund, "net": net}}
	if _, err := compile(c, u, p); err == nil || !strings.Contains(err.Error(), "本体映射") {
		t.Fatal("同名字段不能自动对齐", err)
	}
	p.Query.Concepts = map[string]int64{"scenic": 1}
	if _, err := compile(c, u, p); !errors.Is(err, staleConcept) {
		t.Fatal("未确认的概念", err)
	}
	if err := checkConcept(c, u, scenic); err == nil || !strings.Contains(err.Error(), "对照表") {
		t.Fatal("缺少对照表", err)
	}
	scenic.Bindings[0].Via = &Mapping{Model: "codes", From: "poi_id", To: "scenic_id"}
	c.Models["other"] = auth.CatalogModel{Fields: []string{"private_id", "unused"}}
	scenic.Bindings = append(scenic.Bindings, Binding{Model: "other", Field: "private_id", Space: scenic.Space})
	u.Data.Fields = map[string][]string{"other": {"unused"}}
	view := projectConcept(c, u, scenic)
	if len(view.Bindings) != 2 || len(scenic.Bindings) != 3 {
		t.Fatal("不应在目录暴露无权访问的字段", view)
	}
	p.Concepts = map[string]Concept{"scenic": scenic}
	frozen, err := compile(c, u, p)
	if err != nil || len(frozen.Concepts["scenic"].Bindings) != 2 {
		t.Fatalf("未使用的模型不应冻结或要求申请 %v", err)
	}
	run := func() (result, error) {
		exec, err := compile(c, u, p)
		if err != nil {
			return result{}, err
		}
		return w.compute(ctx, exec)
	}
	data, err := run()
	if err != nil || len(data.Rows) != 2 || data.Rows[0]["net"] != json.Number("4700") || data.Rows[1]["net"] != json.Number("600") || data.Units["net"] != "分" {
		t.Fatal(data, err)
	}
	// 对照表无权、或只有部分行权限时不能退回 POI 原始编码。
	u.Data.Fields = map[string][]string{"codes": {"poi_id"}}
	if _, err := run(); !errors.Is(err, denied) {
		t.Fatal("缺少目标字段授权", err)
	}
	u.Data.Fields = nil
	u.Data.Rows = map[string]auth.RowScope{"codes": {Field: "area", Values: []string{"east"}}}
	if _, err := run(); err == nil {
		t.Fatal("不应返回缺失西区对照的结果")
	}
	u.Data.Rows = nil
	p.Query.Where = map[string][]string{"scenic": {"A"}}
	if data, err := run(); err != nil || len(data.Rows) != 1 || data.Rows[0]["net"] != json.Number("4700") {
		t.Fatal(data, err)
	}
	p.Query.Periods = map[string]string{"scenic": "year"}
	if _, err := run(); err == nil {
		t.Fatal("实体不能按年分组")
	}
	p.Query.Periods = nil
	refund.Unit = "元"
	p.Definitions["refund"] = refund
	if _, err := run(); err == nil || !strings.Contains(err.Error(), "单位") {
		t.Fatal("金额单位未核对", err)
	}
	refund.Unit = "分"
	p.Definitions["refund"] = refund
	for _, stmt := range []string{"INSERT INTO codes VALUES('001','A','east')", "DELETE FROM codes WHERE poi_id='001'", "INSERT INTO codes VALUES('001',NULL,'east')"} {
		if _, err := w.db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
		if _, err := run(); err == nil || !strings.Contains(err.Error(), "对照") {
			t.Fatal("筛选不能隐藏异常映射", err)
		}
	}
}
