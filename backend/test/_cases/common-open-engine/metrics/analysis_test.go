/**
 * [INPUT]: scene 的隔离内存表、会话模型目录与 endpoint 编译器。
 * [OUTPUT]: 验证分享标识、权限申请目标、跨表别名、排序来源、行过滤、限行、金额原文和空值。核对执行端忙碌、取消与非法输入。
 * [POS]: 在 Go 回归中验证查询计划和快照。跨引擎行为由真实 StarRocks 脚本核对。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
	"pda-open-engine/backend/common-open-engine/storage"
)

func analysisFixture(t *testing.T) *Analysis {
	t.Helper()
	wh, catalog, u, _ := scene(t)
	u.Data = &auth.DataAccess{
		Models: []string{"payment"},
		Fields: map[string][]string{"payment": {"store", "cents"}},
		Rows:   map[string]auth.RowScope{"payment": {Field: "channel", Values: []string{"web"}}},
	}
	env := &environment{warehouse: wh, catalog: catalog, slots: make(chan struct{}, 1)}
	return &Analysis{env: env, scope: request{environment: env, user: u}.endpointScope(), viewer: u.ID, access: u.Data}
}

func TestAnalysisAccessTarget(t *testing.T) {
	a := analysisFixture(t)
	geo, _ := geography()
	for _, name := range []string{"ticket", "codes"} {
		a.env.catalog.Models[name] = geo.Models[name]
	}
	// 占满执行额度。权限复核只检查语法和目录，不得访问数据源。
	a.env.slots <- struct{}{}
	for _, tc := range []struct {
		sql, kind, asset string
		fields           []string
	}{
		{"SELECT * FROM refund", "model", "refund", nil},
		{"SELECT COUNT(*) FROM refund", "model", "refund", nil},
		{"SELECT r.cents FROM payment p JOIN refund r ON p.store=r.shop", "model", "refund", []string{"cents", "shop"}},
		{"SELECT t.cents FROM ticket t JOIN codes c ON t.poi=c.poi ORDER BY t.cents", "model", "ticket", []string{"cents", "poi"}},
		{"WITH src AS (SELECT buyer FROM payment) SELECT buyer FROM src", "field", "payment", []string{"buyer"}},
		{"SELECT store FROM payment WHERE channel='app'", "field", "payment", []string{"channel"}},
		{"SELECT p.buyer FROM payment p WHERE p.buyer='U1'", "field", "payment", []string{"buyer"}},
	} {
		data, err := a.Run(t.Context(), tc.sql, 5)
		var target *auth.MissingAccess
		if data != nil || !errors.Is(err, endpoint.ErrScope) || !errors.As(err, &target) || target.Kind != tc.kind ||
			target.Asset != tc.asset || !reflect.DeepEqual(target.Fields, tc.fields) {
			t.Fatalf("%s 的申请目标错误：%+v %v", tc.sql, target, err)
		}
	}
	for _, sql := range []string{
		"SELECT typo FROM payment", "SELECT * FROM typo", "SELECT typo FROM refund", "SELECT buyer FROM payment WHERE",
		"SELECT * FROM refund WHERE unknown=1", "SELECT * FROM other.refund", "SELECT cents FROM payment p JOIN refund r ON p.store=r.shop",
		"SELECT 'buyer' FROM payment", "SELECT * FROM payment", "SELECT 1", "WITH t AS (SELECT buyer FROM payment) SELECT typo FROM t",
		"SELECT buyer FROM payment; SELECT * FROM refund", "SELECT t.buyer FROM ticket t JOIN codes c ON t.poi=c.buyer",
		"SELECT t.cents FROM ticket t ORDER BY typo.cents", "SELECT t.cents AS bogus FROM ticket t ORDER BY t.bogus",
	} {
		_, err := a.Run(t.Context(), sql, 5)
		var target *auth.MissingAccess
		if err == nil || errors.As(err, &target) {
			t.Fatalf("非授权错误误报申请：%s %v", sql, err)
		}
	}
}

func TestAnalysisSharedModel(t *testing.T) {
	a := analysisFixture(t)
	db := a.env.warehouse.db
	if _, err := db.Exec(localSchema); err != nil {
		t.Fatal(err)
	}
	a.env.store = store{db: &storage.Database{DB: db}, stage: "dev", provider: "demo"}
	for _, code := range []string{"payment", "refund"} {
		if _, err := a.env.appendPlan(t.Context(), "model", code, "alice", 0, physicalModel{}, false, nil); err != nil {
			t.Fatal(err)
		}
	}
	a.viewer = "bob"
	want := map[string]row{"payment": {"name": "", "fields": []string{"store", "cents"}, "shared": true}}
	if got := a.Models(t.Context()); !reflect.DeepEqual(got, want) {
		t.Fatalf("分享标识不能增加字段、模型或暴露账号 %v", got)
	}
	a.viewer = "alice"
	if _, found := a.Models(t.Context())["payment"]["shared"]; found {
		t.Fatal("本人登记的模型不标为他人分享")
	}
	a.viewer, a.env.stage = "bob", "pre"
	if _, found := a.Models(t.Context())["payment"]["shared"]; found {
		t.Fatal("跨环境出现分享标识")
	}
}

func TestAnalysisPermissionsAndSnapshot(t *testing.T) {
	a := analysisFixture(t)
	if !reflect.DeepEqual(a.Models(t.Context()), map[string]row{"payment": {"name": "", "fields": []string{"store", "cents"}}}) {
		t.Fatalf("目录返回了非授权列或行规则 %v", a.Models(t.Context()))
	}
	ctx := context.Background()
	result, err := a.Run(ctx, "SELECT * FROM payment ORDER BY cents DESC", 2)
	if err != nil || !result.Truncated || !reflect.DeepEqual(result.Rows, [][]any{{"B", "99999"}, {"A", "10000"}}) {
		t.Fatalf("截断或排序有误 %+v %v", result, err)
	}
	const report = "WITH p AS (SELECT store,cents FROM payment) SELECT store,COUNT(*) AS n,SUM(cents) AS total FROM p GROUP BY store ORDER BY total DESC"
	result, err = a.Run(ctx, report, 2)
	if err != nil || result.Truncated || !reflect.DeepEqual(result.Rows, [][]any{{"B", "2", "104999"}, {"A", "2", "17000"}}) {
		t.Fatalf("聚合前未收窄范围或误报截断 %+v %v", result, err)
	}
	result, err = a.Run(ctx, "SELECT '9007199254740993.17' AS amount, NULL AS missing, 1", 1)
	if err != nil || result.Truncated || !reflect.DeepEqual(result.Rows, [][]any{{"9007199254740993.17", nil, "1"}}) || result.Columns[2] != "column_3" {
		t.Fatal(result, err)
	}
	result, err = a.Run(ctx, "SELECT * FROM payment WHERE cents < 0", 8)
	if err != nil || len(result.Rows) != 0 || !reflect.DeepEqual(result.Columns, []string{"store", "cents"}) {
		t.Fatal(result, err)
	}
	for _, q := range []string{"SELECT buyer FROM payment", "SELECT store FROM payment WHERE channel='app'", "SELECT COUNT(*) FROM refund", "WITH s AS (SELECT channel FROM payment) SELECT * FROM s", "SELECT p.store FROM payment p JOIN refund r ON p.store=r.shop"} {
		if _, err := a.Run(ctx, q, 20); !errors.Is(err, endpoint.ErrScope) {
			t.Fatalf("%s 未按字段授权拒绝 %v", q, err)
		}
	}
}

func TestModelProjectionOrdersOnlyByOutput(t *testing.T) {
	a := analysisFixture(t)
	spec := endpoint.Spec{ID: "totals", Name: "金额", Method: "GET", Path: "/v1/totals", Source: endpoint.Source{Kind: "model", Models: []string{"payment"}}}
	plan, err := endpoint.Compile(spec, a.scope, endpoint.Args{})
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.PageSQL([]endpoint.Field{{Name: "cents"}}, 0, 20); !strings.Contains(got, "ORDER BY `cents` LIMIT 20") {
		t.Fatal("仅输出金额时不应按门店排序", got)
	}
}

func TestAnalysisSharedPlanAndCancellation(t *testing.T) {
	a := analysisFixture(t)
	top, err := endpoint.CompileStatement("SELECT store,cents FROM payment ORDER BY cents DESC LIMIT 2", a.scope)
	if err != nil || !strings.Contains(top.SQL, "ORDER BY `cents` DESC,`store` LIMIT 2") {
		t.Fatal("并列记录必须在截取前确定顺序", top.SQL, err)
	}
	const statement = "SELECT store,SUM(cents) FROM payment WHERE cents>=100 GROUP BY store ORDER BY store"
	q, err := endpoint.CompileStatement(statement, a.scope)
	if err != nil {
		t.Fatal(err)
	}
	spec := endpoint.Spec{ID: "by_store", Name: "按店铺", Method: "GET", Path: "/v1/by_store", Source: endpoint.Source{Kind: "sql", SQL: statement}}
	published, err := endpoint.Compile(spec, a.scope, endpoint.Args{})
	if err != nil || !reflect.DeepEqual(q, published) || strings.Contains(q.PreviewSQL(3), "OVER ()") || !strings.Contains(q.PreviewSQL(3), "LIMIT 4") {
		t.Fatal("PDQ 与 API 的来源或绑定不一致", err)
	}
	for _, stmt := range []string{"SELECT 1;SELECT 2", "SELECT *", "SELECT 1 FROM other.payment", "SELECT :unbound", "SELECT * FROM payment WHERE cents > :min", "DELETE FROM payment", "SELECT 1 AS a, 2 AS a", "SELECT 1 " + strings.Repeat(" ", 32768)} {
		if _, err := endpoint.CompileStatement(stmt, a.scope); err == nil {
			t.Fatal("未拒绝非法语句", stmt[:min(len(stmt), 50)])
		}
	}
	a.env.slots <- struct{}{}
	if _, err := a.Run(context.Background(), statement, 1); err == nil || !strings.Contains(err.Error(), "繁忙") {
		t.Fatal(err)
	}
	<-a.env.slots
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.Run(ctx, statement, 1); err == nil || len(a.env.slots) != 0 {
		t.Fatal("取消后未释放查询额度", err)
	}
	if _, err := a.Run(context.Background(), statement, 1); err != nil {
		t.Fatal(err)
	}
}
