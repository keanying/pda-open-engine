/**
 * [INPUT]: 复用 geography 中的景区、城市和版本。用结构化模型回复模拟选源。
 * [OUTPUT]: 覆盖追问、撤权、筛选、版本与粒度。核验计算过程、同源聚合、只读 SQL 的行列权限和空值语义。
 * [POS]: 单测在编译前核对对话提案。真实模型及 StarRocks 结果由 PDQ 浏览器测试核验。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

func draftScope(name string, c auth.Catalog) endpoint.Scope {
	scope := endpoint.Scope{Database: name, Models: map[string]endpoint.Model{}}
	for k, m := range c.Models {
		scope.Models[k] = endpoint.Model{Fields: m.Fields}
	}
	return scope
}

func TestMetricDraftSQL(t *testing.T) {
	w, c, u, plan := geoScene(t)
	plan.Query.Metrics = []string{"net", "buyers"}
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	scope := draftScope("main", c)
	p = p.atLevel(1, nil)
	draft, err := p.draftSQL(scope)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(draft, "FULL OUTER JOIN") || !strings.Contains(draft, "COUNT(DISTINCT") || strings.Contains(draft, "main.") || strings.Count(draft, "FROM `ticket`") != 1 {
		t.Fatal(draft)
	}
	if steps := strings.Join(p.calculationSteps(chatCatalog()), " "); !strings.Contains(steps, "ticket.buyer 去重计数") || !strings.Contains(steps, "净支付 = 支付金额 − 退款金额") {
		t.Fatal("缺失实际计算步骤", steps)
	}
	statement, err := endpoint.CompileStatement(draft, scope)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := w.db.Query(statement.PreviewSQL(100), statement.Args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	if rows.Err() != nil || n != 3 {
		t.Fatal(n, rows.Err())
	}
	// 受限账号写入的正文不包含 PDS 行条件。每次运行重新绑定。
	meta := scope.Models["ticket"]
	meta.RowField, meta.RowValues = "poi", []string{"private_row"}
	scope.Models["ticket"] = meta
	if saved, err := p.draftSQL(scope); err != nil || saved != draft {
		t.Fatal("草稿暴露行值", err)
	}
	statement, err = endpoint.CompileStatement(draft, scope)
	if err != nil || !slices.Contains(statement.Args, any("private_row")) {
		t.Fatal("执行未复核行条件", err)
	}
	meta.Fields = []string{"poi", "cents"}
	scope.Models["ticket"] = meta
	if _, err := p.draftSQL(scope); !errors.Is(err, endpoint.ErrScope) {
		t.Fatal("撤权后仍能写入草稿", err)
	}
}

func TestDraftDifferentFilters(t *testing.T) {
	_, c, u, plan := geoScene(t)
	plan.Query.Metrics = []string{"paid", "buyers"}
	buyers := plan.Definitions["buyers"]
	buyers.Filters = []Filter{{Field: "buyer", Op: "=", Value: "O'Brien"}}
	plan.Definitions["buyers"] = buyers
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	scope := draftScope("main", c)
	draft, err := p.atLevel(1, nil).draftSQL(scope)
	if err != nil || strings.Count(draft, "FROM `ticket`") != 2 || !strings.Contains(draft, "'O''Brien'") {
		t.Fatal("不同筛选条件必须分开聚合", draft, err)
	}
	stmt, err := endpoint.CompileStatement(draft, scope)
	if err != nil || !slices.Contains(stmt.Args, any("O'Brien")) {
		t.Fatal(stmt.Args, err)
	}
}

func chatCatalog() conversationCatalog {
	_, p := geography()
	return conversationCatalog{
		Resources: agent.Resources{
			Metrics:    map[string]string{"net": "净支付", "per": "人均净支付", "refund": "退款金额", "paid": "支付金额", "goal": "城市目标"},
			Models:     map[string]string{"ticket": "售票明细", "target": "分市目标"},
			Dimensions: map[string]string{"city": "城市", "scenic": "景区", "province": "省份", "biz_date": "经营日期"},
		},
		defs: p.Definitions, bindings: p.Concepts, chains: []Hierarchy{*p.Hierarchy}, revisions: map[string]int64{"geo": 8},
		concepts: map[string]int64{"city": 1, "scenic": 1, "province": 1, "biz_date": 9}, times: []string{"biz_date"},
		fields: map[string][]string{"ticket": {"poi", "cents"}, "target": {"city", "amount"}},
	}
}

func TestConversationSources(t *testing.T) {
	c := chatCatalog()
	for _, tc := range []struct {
		ask                     string
		answer, metrics, models []string
	}{
		{"按景区看人均净支付", []string{"net", "per"}, []string{"per"}, nil},
		{"按城市看净支付和目标", []string{"net", "goal"}, []string{"net", "goal"}, nil},
		{"看退款金额和售票记录数", []string{"退款金额", "ticket"}, []string{"refund"}, []string{"ticket"}},
		{"列出售票明细", []string{"ticket"}, nil, []string{"ticket"}},
		{"查看售票明细的 poi 和 cents", []string{"paid", "ticket"}, nil, []string{"ticket"}},
	} {
		q, models, err := c.selection(agent.Choice{Sources: tc.answer}, tc.ask)
		if err != nil || q.Group == nil || !slices.Equal(q.Metrics, tc.metrics) || !slices.Equal(models, tc.models) {
			t.Errorf("%s 解析为 %+v %v %v", tc.ask, q, models, err)
		}
	}
}

func TestConversationScope(t *testing.T) {
	c := chatCatalog()
	for _, choice := range []agent.Choice{
		{Sources: []string{"net", "unknown"}},
		{Sources: []string{"net"}, Group: []string{"unknown"}},
		{Sources: []string{"net"}, Where: map[string][]string{"city": {"未在原文出现"}}},
		{Sources: []string{"net"}, Where: map[string][]string{"unknown": {"A"}}},
	} {
		if _, _, err := c.selection(choice, "按城市看净支付，只看 A"); !errors.Is(err, agent.ErrDraft) {
			t.Errorf("不应采纳 %+v", choice)
		}
	}
	c.Metrics["other"] = "净支付"
	if _, _, err := c.selection(agent.Choice{Sources: []string{"net"}}, "看净支付"); !errors.Is(err, agent.ErrDraft) {
		t.Error("重名应追问编码")
	}
}

func TestConversationMixedCount(t *testing.T) {
	c := chatCatalog()
	for text, want := range map[string]modelMeasure{
		"退款金额和售票记录数":                      {"ticket", "*", "COUNT"},
		"退款金额和 ticket 的 COUNT(*)":         {"ticket", "*", "COUNT"},
		"退款金额和 ticket 的 poi 计数":           {"ticket", "poi", "COUNT"},
		"退款金额和 COUNT(DISTINCT poi)":       {"ticket", "poi", "COUNT_DISTINCT"},
		"退款金额和 ticket 的 cents 平均值":        {"ticket", "cents", "AVG"},
		"按 city 看净支付和 target 的 amount 求和": {"target", "amount", "SUM"},
	} {
		got, ask := c.measure(text, []string{want.Model}, []string{"city"})
		if ask != "" || len(got) != 1 || got[0] != want {
			t.Errorf("%s 解析为 %v %s", text, got, ask)
		}
	}
	for _, text := range []string{"COUNT(typo)", "COUNT(buyer)", "buyer 计数", "COUNT(*) 和 MAX(cents)", "SUM(*)"} {
		if got, ask := c.measure(text, []string{"ticket"}, nil); ask == "" || len(got) > 0 {
			t.Errorf("%s 不能退化成其他聚合 %v", text, got)
		}
	}
}

func TestConversationFollowUp(t *testing.T) {
	c := chatCatalog()
	text := c.context(assistance{Question: "再加支付金额", History: []string{"按景区看退款金额"}})
	q, _, err := c.selection(agent.Choice{Sources: []string{"paid"}, Group: []string{"scenic"}}, text)
	if err != nil || !slices.Equal(q.Metrics, []string{"refund", "paid"}) || q.Concepts["scenic"] != 1 {
		t.Fatalf("追加指标丢失上文 %+v %v", q, err)
	}
	text = c.context(assistance{Question: "只看景区 A", History: []string{"按景区看净支付"}})
	q, _, err = c.selection(agent.Choice{Sources: []string{"net"}, Group: []string{"scenic"}}, text)
	if err != nil || !slices.Equal(q.Where["scenic"], []string{"A"}) {
		t.Fatalf("筛选不匹配 %+v %v", q, err)
	}
	if next := c.context(assistance{Question: "查看城市目标", History: []string{text}}); next != "查看城市目标" {
		t.Fatal("新问题串入前一轮条件")
	}
	q, _, err = c.selection(agent.Choice{Sources: []string{"net"}}, "按月看净支付")
	if err != nil || q.Periods["biz_date"] != "month" || q.Concepts["biz_date"] != 9 {
		t.Fatalf("应固定周期与版本 %+v", q)
	}
}

func TestConversationRollup(t *testing.T) {
	c := chatCatalog()
	q := Query{Metrics: []string{"net", "goal"}, Group: []string{"city"}, Concepts: map[string]int64{"city": 1}}
	if ask := c.rollup(&q, nil); ask != "" || q.Hierarchy == nil || q.Hierarchy.Code != "geo" || q.Hierarchy.Level != "city" || q.Hierarchy.Revision != 8 || len(q.Concepts)+len(q.Group) != 0 || q.Group == nil {
		t.Fatalf("城市层级有误 %+v %s", q, ask)
	}
	q = Query{Metrics: []string{"refund"}, Group: []string{"scenic"}, Concepts: map[string]int64{"scenic": 1}}
	if ask := c.rollup(&q, []modelMeasure{{"ticket", "*", "COUNT"}}); ask != "" || q.Hierarchy != nil {
		t.Fatalf("共同景区维度无需上卷 %+v %s", q, ask)
	}
	q = Query{Metrics: []string{"net"}, Group: []string{"province"}, Concepts: map[string]int64{"province": 1}}
	c.chains = append(c.chains, Hierarchy{Code: "second", Levels: c.chains[0].Levels})
	if ask := c.rollup(&q, nil); ask == "" || q.Hierarchy != nil {
		t.Error("多个层级不得猜测")
	}
}

func TestConversationKeepsPlan(t *testing.T) {
	c := chatCatalog()
	base := &previousPlan{
		Query:    Query{Metrics: []string{"refund"}, Group: []string{"city", "biz_date"}, Periods: map[string]string{"biz_date": "month"}},
		Measures: []modelMeasure{{"ticket", "*", "COUNT"}},
	}
	for text, match := range map[string][2]string{"只看贵阳": {"city", "贵阳"}, "只看2026-11": {"biz_date", "2026-11"}} {
		in := assistance{Chat: true, Question: text, History: []string{"按城市和月份看"}, Previous: base}
		q, models, err := c.buildChoice(in, agent.Choice{Sources: []string{"refund"}}, c.followUp(in))
		if err != nil || !slices.Equal(q.Where[match[0]], []string{match[1]}) || !slices.Equal(models, []string{"ticket"}) || q.Periods["biz_date"] != "month" {
			t.Fatalf("筛选丢失来源或共同周期 %+v %v %v", q, models, err)
		}
	}
	base.Query.Where = map[string][]string{"city": {"贵阳"}}
	in := assistance{Chat: true, Question: "加上支付金额", History: []string{"只看贵阳"}, Previous: base}
	q, _, err := c.buildChoice(in, agent.Choice{Sources: []string{"paid"}}, c.followUp(in))
	if err != nil || !slices.Equal(q.Metrics, []string{"refund", "paid"}) || !slices.Equal(q.Where["city"], []string{"贵阳"}) || len(base.Query.Metrics) != 1 {
		t.Fatalf("追加指标改变原方案 %+v %v", q, err)
	}
	in.Question = "查看售票明细"
	if c.followUp(in) != nil {
		t.Error("新问题不沿用上一轮指标")
	}
}

func TestConversationHistoryRechecksScope(t *testing.T) {
	all, _ := geography()
	c := chatCatalog()
	all.Tags = c.Metrics
	c.Metrics = nil
	for _, tc := range []struct {
		history, want []string
	}{
		{[]string{"按景区查退款金额", "查看 ticket 的明细"}, []string{"查看 ticket 的明细"}},
		{[]string{"查看售票明细", "分析 returned"}, nil},
		{[]string{"查 refund"}, nil},
		{[]string{"查看 ticket", "只看售票点"}, []string{"查看 ticket", "只看售票点"}},
	} {
		in := assistance{History: tc.history, Previous: &previousPlan{}}
		if err := c.reviewHistory(&in, all); err != nil || !slices.Equal(in.History, tc.want) || (in.Previous != nil) != (len(tc.want) != 0) {
			t.Fatalf("历史范围错误 %v: %v, %v", tc.history, in.History, err)
		}
	}
	tooLong := assistance{History: []string{"退款金额", "景区", "城市"}}
	if err := c.reviewHistory(&tooLong, all); !errors.Is(err, agent.ErrInput) {
		t.Fatal("不能先移除未授权提问，再接受超出长度的对话")
	}
}

func TestConversationUnavailableSources(t *testing.T) {
	all, _ := geography()
	c := chatCatalog()
	all.Tags = c.Metrics
	c.Metrics = nil
	for _, text := range []string{"按景区查退款金额和售票记录数", "按城市看净支付", "分析 returned", "只查 refund"} {
		if c.grounded(text, all) {
			t.Errorf("缺少来源仍准备推理 %q", text)
		}
	}
	for _, text := range []string{"列出票的 poi 和 cents 明细", "查看 ticket", "查看售票明细"} {
		if !c.grounded(text, all) || !c.mentionsModel(text) {
			t.Errorf("可用模型未选中 %q", text)
		}
	}
	if countWords.MatchString("discount account") {
		t.Fatal("字段名误识别为计数")
	}
}
