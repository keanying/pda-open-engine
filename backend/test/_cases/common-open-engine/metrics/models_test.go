/**
 * [INPUT]: 支付样本、PDS 授权范围、独立 MySQL 测试库和模型结构。
 * [OUTPUT]: 核对元数据脱敏、来源变更、标签版本、并发目录快照和 AI 只读草稿。
 * [POS]: 不向模型发送测试数据。真实表和批次另由 StarRocks 联调用例验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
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
			for _, sql := range []string{"SELECT store FROM payment", "SELECT SUM(cents) AS a, COUNT(store) AS b FROM payment", "SELECT store,SUM(cents) AS total FROM payment GROUP BY cents", "SELECT SUM(cents) AS total FROM payment LIMIT 1"} {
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
