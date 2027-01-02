/**
 * [INPUT]: 支付样本、PDS 授权范围、独立 MySQL 测试库和模型结构。
 * [OUTPUT]: 核对元数据、标签版本和目录快照。复核 PDT 追问授权与 PDQ 临时聚合。为问数混查提供物理列目录。
 * [POS]: 不向模型发送测试数据。真实表和批次另由 StarRocks 联调用例验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
	"pda-open-engine/backend/common-open-engine/storage"
)

func TestPDTProjectionAndDependencies(t *testing.T) {
	columns := []modelColumn{
		{Name: "store", Type: "VARCHAR(32)"}, {Name: "buyer", Type: "VARCHAR(32)", Comment: "不可见"},
		{Name: "state", Type: "INT"}, {Name: "cents", Type: "DECIMAL(32,2)"},
	}
	stored := physicalModel{Business: "景区", Domain: "交易", Columns: columns}
	scope := endpoint.Model{Fields: []string{"store", "cents"}}
	now := map[string]modelColumn{"cents": columns[3], "store": columns[0], "state": columns[2]}
	if got := projectModel(scope, now, stored, true); got.Status != "registered" || len(got.Differences) != 0 || !reflect.DeepEqual(got.Columns, []modelColumn{columns[0], columns[3]}) {
		t.Fatal("泄露未授权字段变动", got)
	}
	if got := projectModel(scope, now, physicalModel{}, false); got.Status != "available" {
		t.Fatal(got)
	}
	d := Definition{Model: "payment", ModelRevision: 1, Field: "cents", Aggregate: "SUM", Dimensions: map[string]string{"shop": "store"}, Filters: []Filter{{"state", "=", "1"}}}
	schema, err := inputSchema(d, columns)
	if err != nil || !maps.Equal(schema, map[string]string{"store": "VARCHAR(32)", "cents": "DECIMAL(32,2)", "state": "INT"}) {
		t.Fatal("没有精确冻结依赖", err)
	}
	d.Schema = schema
	defs := map[string]Definition{"paid": d}
	physical := map[string]map[string]modelColumn{"payment": now}
	if checkSchema(defs, physical) != nil {
		t.Fatal("无关字段变化阻断了查询")
	}
	now["cents"] = modelColumn{Name: "cents", Type: "INT"}
	if got := projectModel(scope, now, stored, true); got.Status != "changed" || len(got.Differences) != 1 {
		t.Fatal(got)
	}
	if !errors.Is(checkSchema(defs, physical), staleModel) {
		t.Fatal("计量类型变化未阻止执行")
	}
	now["cents"] = columns[3]
	delete(now, "state")
	if !errors.Is(checkSchema(defs, physical), staleModel) {
		t.Fatal("未冻结条件列")
	}
	delete(now, "store")
	if got := projectModel(scope, now, stored, true); got.Status != "missing" {
		t.Fatal(got)
	}
	if _, err := inputSchema(d, columns[:2]); !errors.Is(err, staleModel) {
		t.Fatal("缺少来源字段")
	}
	d.Field = "buyer"
	if _, err := inputSchema(d, columns); err == nil {
		t.Fatal("对文本求和")
	}
	d.Aggregate = "COUNT_DISTINCT"
	if _, err := inputSchema(d, columns); err != nil {
		t.Fatal(err)
	}
}

func TestAssistantPriorModels(t *testing.T) {
	_, catalog, u, _ := scene(t)
	u.Data = &auth.DataAccess{Models: []string{"payment", "refund"}}
	req := request{environment: &environment{catalog: catalog, warehouse: warehouse{name: "analytics"}}, user: u}
	const prior = "SELECT store, SUM(cents) AS total FROM payment GROUP BY store"
	task, err := req.sqlTask(assistance{Chat: true, PriorSQL: prior, Question: "只看前两名"}, false)
	if err != nil || !strings.Contains(task.Metadata, "payment") || strings.Contains(task.Metadata, "refund") {
		t.Fatal("追问不应包含无关模型", task.Metadata, err)
	}
	if task.Validate(prior+" ORDER BY total DESC LIMIT 2") != nil || task.Validate("SELECT cents FROM refund") == nil {
		t.Fatal("改排序不能换到另一个同名金额列")
	}
	if task.Validate("SELECT store FROM payment GROUP BY store ORDER BY store DESC LIMIT 2") == nil {
		t.Fatal("取前两名时丢失汇总列")
	}
	if other, err := req.sqlTask(assistance{Model: "refund"}, false); err != nil || other.Validate("SELECT cents FROM refund") != nil {
		t.Fatal("用户显式切换模型后应能查询退款", err)
	}
}

func TestAssistantUsesCurrentScope(t *testing.T) {
	_, catalog, u, _ := scene(t)
	u.Data = &auth.DataAccess{Models: []string{"payment"}, Fields: map[string][]string{"payment": {"store", "cents"}}, Rows: map[string]auth.RowScope{"payment": {Field: "channel", Values: []string{"web"}}}}
	req := request{environment: &environment{catalog: catalog, warehouse: warehouse{name: "analytics"}}, user: u}
	for _, in := range []assistance{{Model: "refund"}, {Model: "payment", Current: "DELETE FROM payment"}, {Model: "payment", Current: "select buyer from payment"}} {
		if _, err := req.sqlTask(in, false); err == nil {
			t.Fatal("未拒绝越权上下文", in)
		}
	}
	if _, err := req.sqlTask(assistance{}, true); err == nil {
		t.Fatal("标签需要指定唯一模型")
	}
	for _, draft := range []string{"SELECT store FROM payment; SELECT 1", "SELECT buyer FROM payment", "SELECT store FROM refund", "SELECT store FROM payment WHERE"} {
		if _, err := req.sqlTask(assistance{Chat: true, PriorSQL: draft}, false); err == nil {
			t.Fatalf("复用草稿前必须重新检查字段、模型和语法 %q", draft)
		}
	}
	if task, err := req.sqlTask(assistance{Chat: true, PriorSQL: "SELECT store FROM payment"}, false); err != nil || task.Current != "SELECT store FROM payment" {
		t.Fatal("未复用合法草稿", err)
	}
	for _, metric := range []bool{false, true} {
		task, err := req.sqlTask(assistance{Model: "payment", Question: "按门店统计", Current: "/* 不发往模型 */ SELECT store FROM payment;"}, metric)
		if err != nil || task.Current != "SELECT store FROM payment" || !strings.Contains(task.Metadata, "store, cents") {
			t.Fatal("授权上下文", err)
		}
		for _, private := range []string{"buyer", "channel", "web", "refund", "analytics", "不发往模型"} {
			if strings.Contains(task.Metadata+task.Current, private) {
				t.Fatal("敏感信息进入提示", private)
			}
		}
		for _, sql := range []string{"SELECT store, SUM(cents) AS total FROM payment GROUP BY store", "select count(distinct store) as n from payment where cents >= 1 AND store != 'A';"} {
			if err := task.Validate(sql); err != nil {
				t.Fatal("合法草稿", sql, err)
			}
		}
		for _, sql := range []string{"SELECT buyer FROM payment", "DELETE FROM payment", "SELECT cents FROM refund", "SELECT store FROM payment; SELECT cents FROM payment"} {
			if task.Validate(sql) == nil {
				t.Fatal("越权草稿通过", sql)
			}
		}
		if metric {
			if !strings.HasPrefix(task.Metadata, "表名 payment（") || !strings.Contains(task.Metadata, "\n可用字段 store, cents\n") {
				t.Fatal("标签提示须分开标记表名和可见列", task.Metadata)
			}
			prior := "SELECT store, SUM(cents) AS tag_value FROM payment WHERE cents >= 100 GROUP BY store"
			next, err := req.sqlTask(assistance{Model: "payment", Current: prior, Question: "改成至少 150 分"}, true)
			if err != nil || next.Current != prior || next.Validate(strings.Replace(prior, "100", "150", 1)+";") != nil {
				t.Fatal("合法的单表追问应保留原分组和条件", err)
			}
			for _, sql := range []string{
				"SELECT store FROM payment",
				"SELECT SUM(cents) AS a, COUNT(store) AS b FROM payment",
				"SELECT store,SUM(cents) AS total FROM payment GROUP BY cents",
				"SELECT SUM(cents) AS total FROM payment LIMIT 1",
				"SELECT store, SUM(cents) AS tag_value FROM store GROUP BY store",
				"SELECT SUM(cents) AS tag_value FROM payment WHERE buyer = 'A'",
			} {
				if task.Validate(sql) == nil {
					t.Fatal("标签草稿未受限", sql)
				}
			}
		}
	}
}

func checkDynamicPDTLabels(t *testing.T, db *storage.Database) {
	t.Helper()
	ctx := t.Context()
	_, base, u, _ := scene(t)
	base.StarRocks = true
	stages := Runtime{}
	for _, stage := range []string{"dev", "pre"} {
		part, err := db.In(stage)
		if err != nil {
			t.Fatal(err)
		}
		stages[stage] = &environment{store: store{part, stage, "demo"}, catalog: base, labels: &labelIndex{}}
	}
	r := request{environment: stages["dev"], Request: httptest.NewRequest("POST", "/metrics", nil), user: u}
	label := Definition{Code: "income", Name: "实收", Model: "payment", Field: "cents", Aggregate: "SUM"}
	invalid := label
	if r.bindDefinition(&invalid, Definition{}) == nil {
		t.Fatal("未登记模型就创建标签")
	}
	r.environment = stages["dev"]
	model := physicalModel{Business: "景区", Domain: "支付", Columns: []modelColumn{{Name: "cents", Type: "DECIMAL(20,2)"}}}
	if _, err := r.appendPlan(ctx, "model", "payment", u.ID, 0, model, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.appendPlan(ctx, "model", "payment", u.ID, 0, model, false, nil); !errors.Is(err, conflict) {
		t.Fatal("重复建模未按版本拒绝")
	}
	if _, err := r.appendPlan(ctx, "model", "payment", "other", 1, model, false, nil); !errors.Is(err, denied) {
		t.Fatal("其他人修改模型")
	}
	noAccess := r
	noAccess.user.Data = &auth.DataAccess{AllModels: true}
	if !errors.Is(noAccess.bindDefinition(&label, Definition{}), denied) {
		t.Fatal("未授权创建新编码")
	}
	stale := label
	stale.ModelRevision = 2
	old := r
	if !errors.Is(old.bindDefinition(&stale, Definition{}), conflict) {
		t.Fatal("未拒绝过期模型")
	}
	if err := r.bindDefinition(&label, Definition{}); err != nil || label.Schema["cents"] != "DECIMAL(20,2)" || label.ModelRevision != 1 {
		t.Fatal(label, err)
	}
	if base.Tags["income"] != "" || stages["dev"].catalog.Tags["income"] != "" {
		t.Fatal("试算污染公共目录")
	}
	before, err := stages.Catalog(ctx, "dev")
	if err != nil {
		t.Fatal(err)
	}
	seq := int64(1)
	if _, err := r.appendPlan(ctx, "metric", "income", u.ID, 0, label, false, &seq); err != nil {
		t.Fatal(err)
	}
	after, err := stages.Catalog(ctx, "dev")
	if err != nil || after.Tags["income"] != "实收" || before.Tags["income"] != "" {
		t.Fatal("目录未独立失效", err)
	}
	other, err := stages.Catalog(ctx, "pre")
	if err != nil || other.Tags["income"] != "" {
		t.Fatal("目录跨环境", err)
	}
	r.catalog = after
	renamed := label
	renamed.Name = "覆盖名称"
	if r.bindDefinition(&renamed, label) == nil {
		t.Fatal("标签改版覆盖了授权名称")
	}
	renamed = label
	renamed.Name = ""
	if err := r.bindDefinition(&renamed, label); err != nil || renamed.Name != "实收" {
		t.Fatal("改版遗漏授权名称", err)
	}
}

func attachTicketColumns(t *testing.T, w warehouse) {
	t.Helper()
	// 只模拟物理列目录。指标和概念读取真实登记版本，聚合复用景区样本。
	if _, err := w.db.Exec(`ATTACH DATABASE ':memory:' AS information_schema;
CREATE TABLE information_schema.tables(TABLE_SCHEMA,TABLE_NAME,TABLE_TYPE);
CREATE TABLE information_schema.columns(TABLE_SCHEMA,TABLE_NAME,COLUMN_NAME,COLUMN_TYPE,IS_NULLABLE,COLUMN_COMMENT);
INSERT INTO information_schema.tables VALUES('main','ticket','BASE TABLE');
INSERT INTO information_schema.columns VALUES('main','ticket','poi','varchar(8)','NO',''),('main','ticket','cents','int','NO','');`); err != nil {
		t.Fatal(err)
	}
}

func TestMixedScenicQuery(t *testing.T) {
	h := newHierarchyFixture(t)
	w, c, u, _ := geoScene(t)
	attachTicketColumns(t, w)
	e := *h.runtime["dev"]
	e.catalog, e.warehouse = c, w
	e.catalog.StarRocks, e.warehouse.local = true, false
	u.Data = &auth.DataAccess{Models: []string{"ticket", "returned", "codes"}, Tags: []string{"refund"},
		Fields: map[string][]string{"ticket": {"poi", "cents"}}}
	r := request{environment: &e, Request: httptest.NewRequest("POST", "/metrics/query", nil), user: u}
	q := Query{Metrics: []string{"refund"}, Versions: map[string]int64{"refund": 1}, Group: []string{"scenic"}, Concepts: map[string]int64{"scenic": 1}}
	m := []modelMeasure{{"ticket", "*", "COUNT"}, {"ticket", "cents", "SUM"}}
	run := func() []row {
		t.Helper()
		p, err := r.resolveMixed(q, m)
		if err != nil || !maps.Equal(p.Query.Versions, q.Versions) || !reflect.DeepEqual(p.Query.Metrics, []string{"refund", "measure_1", "measure_2"}) {
			t.Fatal(p.Query, err)
		}
		if _, err := compile(c, u, p.Plan); !errors.Is(err, denied) {
			t.Fatal("临时列被当作已登记标签", err)
		}
		data, err := h.runtime["dev"].explore(t.Context(), p, Navigation{})
		if err != nil {
			t.Fatal(err)
		}
		return data.Rows
	}
	rows := run()
	if len(rows) != 4 || rows[0]["scenic"] != "A" || rows[0]["refund"] != json.Number("2000") || rows[0]["measure_1"] != json.Number("2") ||
		rows[0]["measure_2"] != json.Number("15000") || rows[1]["scenic"] != "B" || rows[1]["refund"] != nil || rows[1]["measure_1"] != json.Number("1") {
		t.Fatal(rows)
	}
	u.Data.Rows = map[string]auth.RowScope{"ticket": {Field: "buyer", Values: []string{"U1"}}}
	q.Where = map[string][]string{"scenic": {"A"}}
	if rows = run(); len(rows) != 1 || rows[0]["measure_1"] != json.Number("1") || rows[0]["measure_2"] != json.Number("10000") {
		t.Fatal("临时聚合未按隐藏行字段和概念筛选", rows)
	}
	if _, err := r.resolveMixed(q, []modelMeasure{{"ticket", "poi", "SUM"}}); err == nil || !strings.Contains(err.Error(), "数值") {
		t.Fatal("不允许对文本求和", err)
	}
	for _, bad := range []modelMeasure{{"ticket", "buyer", "COUNT"}, {"target", "*", "COUNT"}, {"ticket", "poi", "DELETE"}, {"ticket", "*", "COUNT_DISTINCT"}} {
		if _, err := r.resolveMixed(q, []modelMeasure{bad}); err == nil {
			t.Fatal("未拦截越权或无效聚合", bad)
		}
	}
	u.Data.Fields["codes"] = []string{"poi"}
	if _, err := r.resolveMixed(q, m); !errors.Is(err, denied) {
		t.Fatal("未核验对照表授权", err)
	}
	delete(u.Data.Fields, "codes")
	q.Versions["refund"]++
	if _, err := r.resolveMixed(q, m); !errors.Is(err, conflict) {
		t.Fatal("指标改版未拦截", err)
	}
	q.Versions["refund"]--
	q.Concepts["scenic"]++
	if _, err := r.resolveMixed(q, m); !errors.Is(err, staleConcept) {
		t.Fatal("概念改版未拦截", err)
	}
	if len(q.Metrics) != 1 || c.Tags["measure_1"] != "" || !reflect.DeepEqual(u.Data.Tags, []string{"refund"}) {
		t.Fatal("临时列污染输入、目录或账号授权")
	}
}

func TestMixedDimensionsAndDependencies(t *testing.T) {
	w, c, u, p := scene(t)
	p.Concepts, p.Query.Concepts = nil, nil
	p.Query.Metrics, p.Query.Group = []string{"paid"}, []string{"store", "date"}
	p.Query.Where = map[string][]string{"channel": {"web"}}
	p.measures = []modelMeasure{{"payment", "buyer", "COUNT_DISTINCT"}}
	c.Tags["measure_1"] = "同名标签"
	out, err := compile(c, u, p)
	if err != nil {
		t.Fatal(err)
	}
	data, err := w.compute(t.Context(), out)
	if err != nil || len(data.Rows) != 2 || data.Rows[0]["date"] != "2026-07" || data.Rows[0]["paid"] != json.Number("17000") || data.Rows[0]["measure_2"] != json.Number("1") {
		t.Fatal("同表别名、月份或同名列跳号错误", data, err)
	}
	p.measures = []modelMeasure{{"refund", "cents", "SUM"}}
	if _, err := compile(c, u, p); err == nil {
		t.Fatal("跨表同名维度未经确认")
	}
	p.Query = Query{Metrics: []string{"net"}}
	u.Data.AllTags, u.Data.Tags = false, []string{"paid", "net"}
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal("公式借临时聚合绕过退款指标授权", err)
	}
	u.Data.AllTags = true
	p.Definitions["net"] = Definition{Code: "net", Formula: &Formula{Left: "paid", Right: "measure_2", Op: "-"}}
	if _, err := compile(c, u, p); err == nil {
		t.Fatal("临时列被公式引用")
	}
	p.Query.Metrics = nil
	if _, err := compile(c, u, p); err == nil {
		t.Fatal("没有已登记指标")
	}
}

func TestMixedCommonPeriod(t *testing.T) {
	w, c, u, p := scene(t)
	if _, err := w.db.Exec("UPDATE refund SET ref_date='2026-07'"); err != nil {
		t.Fatal(err)
	}
	p.Concepts["date"].Bindings[0].Grain = "day"
	p.Concepts["date"].Bindings[1].Grain = "month"
	p.Query = Query{Metrics: []string{"paid"}, Concepts: map[string]int64{"date": 1}, Group: []string{"date"}}
	p.measures = []modelMeasure{{"refund", "cents", "SUM"}}
	out, err := compile(c, u, p)
	if err != nil {
		t.Fatal(err)
	}
	data, err := w.compute(t.Context(), out)
	if err != nil || len(data.Rows) != 1 || data.Rows[0]["date"] != "2026-07" || data.Rows[0]["paid"] != json.Number("30000") || data.Rows[0]["measure_1"] != json.Number("2500") {
		t.Fatal("共同月份未对齐", data, err)
	}
	p.Query.Periods = map[string]string{"date": "day"}
	if _, err := compile(c, u, p); err == nil || !strings.Contains(err.Error(), "按月") {
		t.Fatal("临时聚合的月金额不能拆成日金额", err)
	}
}

func TestMixedRowCount(t *testing.T) {
	w, c, u, p := scene(t)
	if _, err := w.db.Exec("UPDATE payment SET buyer=NULL WHERE state='void'"); err != nil {
		t.Fatal(err)
	}
	u.Data.Rows = map[string]auth.RowScope{"payment": {Field: "channel", Values: []string{"web"}}}
	p.Query = Query{Metrics: []string{"refund"}}
	p.measures = []modelMeasure{{"payment", "*", "COUNT"}, {"payment", "buyer", "COUNT"}}
	out, err := compile(c, u, p)
	if err != nil {
		t.Fatal(err)
	}
	data, err := w.compute(t.Context(), out)
	if err != nil || len(data.Rows) != 1 || data.Rows[0]["measure_1"] != json.Number("4") || data.Rows[0]["measure_2"] != json.Number("3") {
		t.Fatal("记录数需包括空值，字段计数需排除空值", data, err)
	}
	if err := checkDefinition(c, u, Definition{Code: "buyers", Model: "payment", Field: "*", Aggregate: "COUNT"}); !errors.Is(err, denied) {
		t.Fatal("已登记标签不接受 *", err)
	}
	p.measures = p.measures[:1]
	u.Data.Fields = map[string][]string{"payment": {}}
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal("无可见字段不能查询记录数", err)
	}
}

func TestMixedHierarchyOrigin(t *testing.T) {
	w, c, u, p := geoScene(t)
	if _, err := w.db.Exec(`ALTER TABLE returned ADD COLUMN city_aux TEXT;
UPDATE returned SET city_aux=(SELECT city FROM region WHERE region.scenic=returned.scenic);`); err != nil {
		t.Fatal(err)
	}
	source := c.Models["returned"]
	source.Fields = append(source.Fields, "city_aux")
	c.Models["returned"] = source
	city := p.Concepts["city"]
	city.Bindings = append(city.Bindings, Binding{Model: "returned", Field: "city_aux", Space: city.Space})
	p.Concepts["city"] = city
	p.Query.Metrics = []string{"paid"}
	p.Query.Hierarchy.Level = "city"
	p.measures = []modelMeasure{{"returned", "*", "COUNT"}}
	u.Data.Fields = map[string][]string{"returned": {"scenic", "cents"}}
	check := func(start int, field string) {
		t.Helper()
		out, err := compile(c, u, p)
		if err != nil || out.finest != start || out.routes["measure_1"].binding.Field != field || len(out.Definitions["measure_1"].Dimensions) != 1 {
			t.Fatal("仅使用最细授权起点", out.routes, err)
		}
		data, err := w.compute(t.Context(), out.atLevel(1, map[string]string{"province": "贵州"}))
		if err != nil || len(data.Rows) != 2 || data.Rows[1]["city"] != "贵阳" || data.Rows[1]["paid"] != json.Number("22000") || data.Rows[1]["measure_1"] != json.Number("1") {
			t.Fatal("按省筛选后跨层对齐城市", data, err)
		}
	}
	check(0, "scenic")
	u.Data.Fields["returned"] = []string{"city_aux", "cents"}
	check(1, "city_aux")
	p.Query.Hierarchy.Level = "scenic"
	if _, err := compile(c, u, p); err == nil {
		t.Fatal("粗粒度来源不允许下拆至未授权的景区")
	}
	p.Query.Hierarchy.Level = "city"
	u.Data.Fields["returned"] = []string{"cents"}
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal("没有可读起点时应拒绝", err)
	}
	u.Data.Fields = map[string][]string{"codes": {"poi"}}
	p.Query.Metrics, p.measures = []string{"refund"}, []modelMeasure{{"ticket", "*", "COUNT"}}
	if _, err := compile(c, u, p); !errors.Is(err, denied) {
		t.Fatal("临时聚合不得跳过景区对照表授权", err)
	}
}
