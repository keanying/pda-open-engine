/**
 * [INPUT]: 景区、售票点、行政区宽表、退款和跨城市买家，使用独立 SQLite 连接。
 * [OUTPUT]: 对账每一层的去重和公式，验证口径、粒度、权限、坏码和固定批次。
 * [POS]: 执行 PDQ 与 PDD 共用的生产查询计划。HTTP 与版本检查见层级集成用例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
)

const geographySQL = `CREATE TABLE ticket(poi TEXT,buyer TEXT,cents INTEGER);
CREATE TABLE returned(scenic TEXT,cents INTEGER);
CREATE TABLE codes(poi TEXT,scenic TEXT);
CREATE TABLE region(scenic TEXT,city TEXT,province TEXT);
CREATE TABLE target(city TEXT,amount INTEGER);
INSERT INTO region VALUES('A','贵阳','贵州'),('B','贵阳','贵州'),('C','安顺','贵州'),('D','昆明','云南');
INSERT INTO codes VALUES('001','A'),('002','A'),('003','B'),('004','C'),('005','D');
INSERT INTO ticket VALUES('001','U1',10000),('002','U2',5000),('003','U1',7000),('004','U1',3000),('004','U3',5000),('005','U1',4000);
INSERT INTO returned VALUES('A',2000),('C',500),('D',1000);
INSERT INTO target VALUES('贵阳',30000),('安顺',20000),('昆明',9000);`

func geography() (auth.Catalog, Plan) {
	c := auth.Catalog{Models: map[string]auth.CatalogModel{
		"ticket":   {Name: "售票", Level: "F2", Fields: []string{"poi", "buyer", "cents"}},
		"returned": {Name: "退款", Level: "F2", Fields: []string{"scenic", "cents"}},
		"codes":    {Name: "景区码", Level: "F2", Fields: []string{"poi", "scenic"}},
		"region":   {Name: "行政归属", Level: "F2", Fields: []string{"scenic", "city", "province"}},
		"target":   {Name: "城市目标", Level: "F2", Fields: []string{"city", "amount"}},
	}, Tags: map[string]string{"paid": "支付", "buyers": "支付人数", "refund": "退款", "net": "净支付", "per": "人均", "goal": "目标"}}
	h := &Hierarchy{Code: "geo", Name: "行政区划", Levels: []Level{
		{"scenic", 1, &Mapping{"region", "scenic", "city"}},
		{"city", 1, &Mapping{"region", "city", "province"}},
		{"province", 1, nil},
	}}
	concepts := map[string]Concept{
		"scenic":   {Code: "scenic", Name: "景区", Kind: "entity", Space: "景区码", Meaning: "风景区", Bindings: []Binding{{"ticket", "poi", "售票点", &Mapping{"codes", "poi", "scenic"}}, {"returned", "scenic", "景区码", nil}}},
		"city":     {Code: "city", Name: "城市", Kind: "entity", Space: "市", Meaning: "行政市", Bindings: []Binding{{"region", "city", "市", nil}, {"target", "city", "市", nil}}},
		"province": {Code: "province", Name: "省份", Kind: "category", Space: "省", Meaning: "省级行政区", Bindings: []Binding{{"region", "province", "省", nil}}},
	}
	defs := map[string]Definition{
		"paid":   {Code: "paid", Model: "ticket", Field: "cents", Aggregate: "SUM", Unit: "分", Dimensions: map[string]string{"site": "poi"}},
		"buyers": {Code: "buyers", Model: "ticket", Field: "buyer", Aggregate: "COUNT_DISTINCT", Unit: "人", Dimensions: map[string]string{"site": "poi"}},
		"refund": {Code: "refund", Model: "returned", Field: "cents", Aggregate: "SUM", Unit: "分", Dimensions: map[string]string{"site": "scenic"}},
		"net":    {Code: "net", Formula: &Formula{"paid", "-", "refund", true}},
		"per":    {Code: "per", Formula: &Formula{"net", "/", "buyers", false}},
		"goal":   {Code: "goal", Model: "target", Field: "amount", Aggregate: "SUM", Unit: "分", Dimensions: map[string]string{"city": "city"}},
	}
	return c, Plan{Hierarchy: h, Concepts: concepts, Definitions: defs, Query: Query{
		Metrics: []string{"paid", "buyers", "net", "per"}, Hierarchy: &HierarchyRef{Code: "geo", Revision: 1, Level: "province"},
	}}
}

func geoScene(t *testing.T) (warehouse, auth.Catalog, auth.Account, Plan) {
	t.Helper()
	w, _, u, _ := scene(t)
	if _, err := w.db.Exec(geographySQL); err != nil {
		t.Fatal(err)
	}
	c, p := geography()
	return w, c, u, p
}

func TestHierarchyRollup(t *testing.T) {
	ctx := context.Background()
	w, c, u, plan := geoScene(t)
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compile(c, u, p.Plan); err != nil {
		t.Fatal("冻结计划无法复用", err)
	}
	batch, err := w.rollup(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	run := func(n Navigation) result {
		t.Helper()
		v, err := p.view(n)
		if err != nil {
			t.Fatal(err)
		}
		cached, err := batch.selectLevel(v)
		if err != nil {
			t.Fatal(err)
		}
		live, err := w.compute(ctx, p.atLevel(p.levelIndex(v.Level), v.Path))
		if err != nil || !reflect.DeepEqual(cached.Rows, live.Rows) {
			t.Fatal(n, cached, live, err)
		}
		return cached
	}
	provinces := run(Navigation{})
	if len(provinces.Rows) != 2 || provinces.View.Down != "city" || provinces.View.Up != "" {
		t.Fatal(provinces)
	}
	var gz row
	for _, r := range provinces.Rows {
		if r["province"] == "贵州" {
			gz = r
		}
	}
	if gz["buyers"] != json.Number("3") || gz["paid"] != json.Number("30000") || gz["net"] != json.Number("27500") || gz["per"] != json.Number("9166.6666666667") {
		t.Fatal(gz)
	}
	cities := run(Navigation{"city", map[string]string{"province": "贵州"}})
	if len(cities.Rows) != 2 || cities.View.Up != "province" || cities.View.Down != "scenic" {
		t.Fatal(cities)
	}
	for _, r := range cities.Rows {
		if r["buyers"] != json.Number("2") || r["province"] != "贵州" {
			t.Fatal(r)
		}
	}
	sites := run(Navigation{"scenic", map[string]string{"province": "贵州", "city": "贵阳"}})
	if len(sites.Rows) != 2 || sites.Rows[0]["net"] != json.Number("13000") || sites.Rows[1]["net"] != json.Number("7000") || sites.View.Down != "" {
		t.Fatal(sites)
	}
	if len(run(Navigation{"scenic", map[string]string{"province": "贵州", "city": "昆明"}}).Rows) != 0 {
		t.Fatal("跨省路径不应匹配")
	}
	if len(run(Navigation{"city", nil}).Rows) != 3 {
		t.Fatal("下钻条件污染后续查询")
	}
	for _, n := range []Navigation{{"other", nil}, {"province", map[string]string{"city": "昆明"}}, {"city", map[string]string{"province": ""}}, {"city", map[string]string{"unknown": "贵州"}}} {
		if _, err := p.view(n); !errors.Is(err, invalidView) {
			t.Fatal(n, err)
		}
	}
}

func TestHierarchyWithTimeAndRowScopes(t *testing.T) {
	w, c, u, plan := geoScene(t)
	if _, err := w.db.Exec(`ALTER TABLE ticket ADD COLUMN paid_day TEXT DEFAULT '2026-12-01';
UPDATE ticket SET paid_day='2026-11-30' WHERE poi='003';`); err != nil {
		t.Fatal(err)
	}
	ticket := c.Models["ticket"]
	ticket.Fields = append(ticket.Fields, "paid_day")
	c.Models["ticket"] = ticket
	plan.Query.Metrics = []string{"paid", "buyers"}
	plan.Query.Group = []string{"day"}
	plan.Query.Periods = map[string]string{"day": "month"}
	for _, code := range plan.Query.Metrics {
		plan.Definitions[code].Dimensions["day"] = "paid_day"
	}
	u.Data.Rows = map[string]auth.RowScope{
		"ticket": {Field: "poi", Values: []string{"001", "002", "003", "004"}},
		"codes":  {Field: "scenic", Values: []string{"A", "B", "C"}},
		"region": {Field: "province", Values: []string{"贵州"}},
	}
	ctx := context.Background()
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := w.rollup(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	province := batch.Layers["province"]
	if len(province) != 2 || province[0]["day"] != "2026-11" || province[0]["paid"] != json.Number("7000") ||
		province[1]["day"] != "2026-12" || province[1]["paid"] != json.Number("23000") || province[1]["buyers"] != json.Number("3") {
		t.Fatal(province)
	}
	v, err := p.view(Navigation{"scenic", map[string]string{"province": "贵州", "city": "贵阳"}})
	if err != nil {
		t.Fatal(err)
	}
	cached, err := batch.selectLevel(v)
	if err != nil {
		t.Fatal(err)
	}
	live, err := w.compute(ctx, p.atLevel(p.levelIndex(v.Level), v.Path))
	if err != nil || len(live.Rows) != 2 || !reflect.DeepEqual(live.Rows, cached.Rows) {
		t.Fatal(live, cached, err)
	}
	if len(batch.Layers["city"]) != 3 || len(batch.Layers["scenic"]) != 3 {
		t.Fatal("切换层级时须保留时间分组及 PDS 行范围", batch.Layers)
	}
}

func TestHierarchyMixedGrain(t *testing.T) {
	w, c, u, plan := geoScene(t)
	plan.Query.Metrics = append(plan.Query.Metrics, "goal")
	plan.Query.Where = map[string][]string{"province": {"贵州"}}
	p, err := compile(c, u, plan)
	if err != nil || p.Query.Hierarchy.Finest != "city" {
		t.Fatal(p.finest, err)
	}
	if _, err = p.view(Navigation{Level: "scenic"}); !errors.Is(err, invalidView) {
		t.Fatal("城市指标不允许下发到景区")
	}
	if _, err = p.view(Navigation{"city", map[string]string{"province": "云南"}}); !errors.Is(err, invalidView) {
		t.Fatal("下钻不能覆盖固定筛选")
	}
	batch, err := w.rollup(context.Background(), p)
	if err != nil || len(batch.Layers) != 2 || len(batch.Layers["province"]) != 1 || batch.Layers["province"][0]["goal"] != json.Number("50000") {
		t.Fatal(batch, err)
	}
	plan.Query.Hierarchy.Level = "scenic"
	if _, err = compile(c, u, plan); err == nil {
		t.Fatal("不能强制选择过细的默认层级")
	}
	plan.Query.Hierarchy.Level = "province"
	plan.Query.Hierarchy.Finest = "province"
	p, err = compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.view(Navigation{Level: "city"}); err == nil {
		t.Fatal("未开放下钻")
	}
}

func TestHierarchyLimitsCannotUseAliases(t *testing.T) {
	_, c, u, plan := geoScene(t)
	plan.Query.Metrics = []string{"paid"}
	plan.Query.Hierarchy.Finest = "city"
	plan.Query.Group = []string{"site"}
	if _, err := compile(c, u, plan); err == nil {
		t.Fatal("别名不能重新引入更细的字段")
	}
	plan.Query.Group = nil
	plan.Query.Where = map[string][]string{"site": {"001"}}
	if _, err := compile(c, u, plan); err == nil {
		t.Fatal("不能按更细的字段筛选")
	}
	plan.Query.Where = nil
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.rawField("site"); err == nil {
		t.Fatal("不能通过公开参数绕开层级")
	}
}

func TestHierarchyWideTableGrouping(t *testing.T) {
	_, c, u, plan := geoScene(t)
	plan.Query.Metrics = []string{"paid"}
	plan.Query.Hierarchy.Finest = "province"
	ticket := c.Models["ticket"]
	ticket.Fields = append(ticket.Fields, "scenic_code", "city")
	c.Models["ticket"] = ticket
	plan.Definitions["paid"].Dimensions["town"] = "city"
	city := plan.Concepts["city"]
	via := &Mapping{"ticket", "scenic_code", "city"}
	plan.Hierarchy.Levels[0].Via = via
	for _, bound := range []bool{false, true} {
		if bound {
			plan.Hierarchy.Levels[0].Via = &Mapping{"region", "scenic", "city"}
			city.Bindings = append(city.Bindings, Binding{Model: "ticket", Field: "city", Space: "市"})
			plan.Concepts["city"] = city
		}
		p, err := compile(c, u, plan)
		if err != nil {
			t.Fatal(err)
		}
		if p.rawField("town") == nil {
			t.Fatal("不应公开表内上级码别名", bound)
		}
		plan.Query.Group = []string{"town"}
		if _, err := compile(c, u, plan); err == nil {
			t.Fatal("不能绕开省级限制按城市别名分组")
		}
		plan.Query.Group = nil
		alt := city
		alt.Code = "other_city"
		alt.Bindings = []Binding{{Model: "ticket", Field: "city", Space: "市"}}
		plan.Concepts[alt.Code] = alt
		plan.Query.Concepts = map[string]int64{alt.Code: 1}
		plan.Query.Where = map[string][]string{alt.Code: {"贵阳"}}
		if _, err := compile(c, u, plan); err == nil {
			t.Fatal("不能通过同字段的另一个概念筛选城市")
		}
		plan.Query.Where, plan.Query.Concepts = nil, nil
	}
}

func TestHierarchyMappingGuards(t *testing.T) {
	w, c, u, plan := geoScene(t)
	ctx := context.Background()
	plan.Query.Where = map[string][]string{"city": {"昆明"}}
	run := func() error {
		p, err := compile(c, u, plan)
		if err != nil {
			return err
		}
		_, err = w.compute(ctx, p.atLevel(2, nil))
		return err
	}
	if err := run(); err != nil {
		t.Fatal("同城多景区应安全归并", err)
	}
	u.Data.Fields = map[string][]string{"region": {"city", "scenic"}}
	if err := run(); !errors.Is(err, denied) {
		t.Fatal("缺少省字段授权", err)
	}
	u.Data.Fields = nil
	u.Data.Rows = map[string]auth.RowScope{"region": {Field: "province", Values: []string{"云南"}}}
	if err := run(); err == nil {
		t.Fatal("行授权造成缺失时不能静默丢失事实行")
	}
	u.Data.Rows = nil
	for _, stmt := range []string{
		"INSERT INTO region VALUES('A','安顺','贵州')",
		"UPDATE region SET city='贵阳',province='其它' WHERE scenic='A' AND city='安顺'",
		"UPDATE region SET province=NULL WHERE province='其它'",
		"DELETE FROM region WHERE scenic='A'",
	} {
		if _, err := w.db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
		if err := run(); err == nil || !strings.Contains(err.Error(), "对照") {
			t.Fatal("无效归属被筛选掩盖", err)
		}
	}
}
