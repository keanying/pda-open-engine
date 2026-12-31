/**
 * [INPUT]: 独立内存库中的支付、退款、渠道与买家，模拟两个模型的不同日期字段。
 * [OUTPUT]: 显式登记标准门店码及统计日。核验多片结果、行范围和公式精度。核对多维分组、组合、权限、过滤顺序、空值和回算。
 * [POS]: 直接验证 PDQ、PDD、PDG 共用的计划和 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"pda-open-engine/backend/common-open-engine/storage"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3/driver"
	"pda-open-engine/backend/common-open-engine/auth"
)

func scene(t *testing.T) (warehouse, auth.Catalog, auth.Account, Plan) {
	t.Helper()
	db, err := driver.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE payment(store TEXT,dt TEXT,channel TEXT,buyer TEXT,cents INTEGER,state TEXT);
 INSERT INTO payment VALUES
 ('A','2026-07-01','web','U1',10000,'ok'),
 ('A','2026-07-01','app','U2',5000,'ok'),
 ('A','2026-07-02','web','U1',7000,'ok'),
 ('B','2026-07-02','app','U1',3000,'ok'),
 ('B','2026-07-02','web','U3',5000,'ok'),
 ('B','2026-07-02','web','U3',99999,'void');
 CREATE TABLE refund(shop TEXT,ref_date TEXT,cents INTEGER);
 INSERT INTO refund VALUES('A','2026-07-02',2000),('B','2026-07-03',500);`)
	if err != nil {
		t.Fatal(err)
	}
	c := auth.Catalog{Models: map[string]auth.CatalogModel{
		"payment": {Fields: []string{"store", "dt", "channel", "buyer", "cents", "state"}},
		"refund":  {Fields: []string{"shop", "ref_date", "cents"}},
	}, Tags: map[string]string{}}
	u := auth.Account{ID: "alice", Roles: []string{"developer"}, Modules: []string{"PDT", "PDQ", "PDD"}, Data: &auth.DataAccess{AllModels: true, AllTags: true}}
	pay := Definition{Code: "paid", Aggregate: "SUM", Field: "cents", Model: "payment", Dimensions: map[string]string{"store": "store", "date": "dt", "channel": "channel"}, Filters: []Filter{{"state", "=", "ok"}}}
	buyers := pay
	buyers.Code, buyers.Field, buyers.Aggregate = "buyers", "buyer", "COUNT_DISTINCT"
	refund := Definition{Code: "refund", Aggregate: "SUM", Model: "refund", Field: "cents", Dimensions: map[string]string{"store": "shop", "date": "ref_date"}}
	net := Definition{Code: "net", Formula: &Formula{"paid", "-", "refund", true}}
	per := Definition{Code: "per", Formula: &Formula{"net", "/", "buyers", false}}
	p := Plan{Definitions: map[string]Definition{}, Query: Query{Metrics: []string{"paid", "buyers", "net", "per"}, Group: []string{"date"}, Periods: map[string]string{"date": "month"}}}
	for _, d := range []Definition{pay, buyers, refund, net, per} {
		p.Definitions[d.Code] = d
		c.Tags[d.Code] = d.Code
	}
	p.Concepts = map[string]Concept{
		"store": {Code: "store", Name: "门店", Kind: "entity", Space: "店号", Meaning: "统一店号", Bindings: []Binding{{Model: "payment", Field: "store", Space: "店号"}, {Model: "refund", Field: "shop", Space: "店号"}}},
		"date":  {Code: "date", Name: "业务日", Kind: "time", Space: "ISO", Meaning: "各自发生日", Bindings: []Binding{{Model: "payment", Field: "dt", Space: "ISO"}, {Model: "refund", Field: "ref_date", Space: "ISO"}}},
	}
	p.Query.Concepts = map[string]int64{"store": 1, "date": 1}
	return warehouse{db, "main", true}, c, u, p
}

func TestGrain(t *testing.T) {
	w, c, u, p := scene(t)
	run := func() []row {
		t.Helper()
		plan, err := compile(c, u, p)
		if err != nil {
			t.Fatal(err)
		}
		res, err := w.compute(context.Background(), plan)
		if err != nil {
			t.Fatal(err)
		}
		return res.Rows
	}
	rows := run()
	if len(rows) != 1 || rows[0]["date"] != "2026-07" || rows[0]["paid"] != json.Number("30000") || rows[0]["buyers"] != json.Number("3") || rows[0]["net"] != json.Number("27500") || rows[0]["per"] != json.Number("9166.6666666667") {
		t.Fatal(rows)
	}
	p.Query.Group = []string{"store", "date"}
	p.Query.Periods = nil
	rows = run()
	if len(rows) != 4 || rows[3]["net"] != json.Number("-500") || rows[3]["per"] != nil {
		t.Fatal(rows)
	}
	p.Query.Group = []string{"channel", "store"}
	if _, err := compile(c, u, p); err == nil || !strings.Contains(err.Error(), "调整分组") {
		t.Fatal(err)
	}
	p.Query.Metrics = []string{"buyers", "paid"}
	if rows = run(); len(rows) != 4 {
		t.Fatal(rows)
	}
	p.Query.Group = nil
	p.Query.Where = map[string][]string{"channel": {"web"}}
	u.Data.Rows = map[string]auth.RowScope{"payment": {Field: "store", Values: []string{"A"}}}
	if rows = run(); rows[0]["paid"] != json.Number("17000") || rows[0]["buyers"] != json.Number("1") {
		t.Fatal(rows)
	}
	p.Query.Where["channel"] = []string{"web' or '1'='1"}
	if rows = run(); rows[0]["buyers"] != json.Number("0") {
		t.Fatal(rows)
	}
}
func TestPlanBoundaries(t *testing.T) {
	_, c, u, p := scene(t)
	u.Data.Fields = map[string][]string{"payment": {"store", "buyer", "dt"}}
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal(err)
	}
	u.Data.Fields = nil
	delete(c.Tags, "refund")
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal(err)
	}
	c.Tags["refund"] = "refund"
	p.Definitions["net"].Formula.Right = "per"
	if _, err := compile(c, u, p); err == nil || !strings.Contains(err.Error(), "net → per → net") {
		t.Fatal(err)
	}
}

// 分片数超过单次写入上限。删除中间片后不能返回不完整数据。
func TestBatchScopeAndMissingPart(t *testing.T) {
	w, c, u, plan := scene(t)
	ctx := context.Background()
	e := &environment{warehouse: w, store: store{db: &storage.Database{DB: w.db}, stage: "dev", provider: "demo"}}
	if _, err := w.db.Exec(localSchema); err != nil {
		t.Fatal(err)
	}
	u.Data.Rows = map[string]auth.RowScope{"payment": {Field: "store", Values: []string{"B", "A"}}}
	compiled, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	payload := strings.Repeat("x", chunk*(partsPerInsert+1))
	input := result{Rows: []row{{"detail": payload}}, AsOf: 12345}
	if err := e.writeBatch(ctx, "batch", input); err != nil {
		t.Fatal(err)
	}
	v := refreshState{Scope: e.signature(compiled), Batch: "batch", Ready: 12345}
	u.Data.Rows["payment"] = auth.RowScope{Field: "store", Values: []string{"A", "B"}}
	normalized, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := e.readBatch(ctx, v, normalized); err != nil || r.Rows[0]["detail"] != payload {
		t.Fatalf("读取相同范围的多片结果 %v", err)
	}
	u.Data.Rows["payment"] = auth.RowScope{Field: "store", Values: []string{"A"}}
	restricted, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.readBatch(ctx, v, restricted); !errors.Is(err, notReady) {
		t.Fatalf("不能返回更大范围的结果 %v", err)
	}
	if _, err = w.db.Exec("DELETE FROM main.src_opr_pdt_result_f WHERE part_no=1"); err != nil {
		t.Fatal(err)
	}
	if _, err = e.readBatch(ctx, v, compiled); !errors.Is(err, notReady) {
		t.Fatal("分片缺失时返回了结果")
	}
}

func TestExactFormula(t *testing.T) {
	r := row{"one": json.Number("1"), "three": json.Number("3")}
	third, err := calculate(r, &Formula{Left: "one", Op: "/", Right: "three"})
	if err != nil {
		t.Fatal(err)
	}
	r["third"] = third
	v, err := calculate(r, &Formula{Left: "third", Op: "*", Right: "three"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := outputNumber(v); err != nil || got != json.Number("1") {
		t.Fatal("中间结果丢失精度", got)
	}
	if _, err := calculate(row{"a": json.Number("1e2000")}, &Formula{Left: "a", Op: "*", Right: "a"}); err == nil {
		t.Fatal("超大数值未被拒绝")
	}
}
