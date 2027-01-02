/**
 * [INPUT]: 复核后的账号目录、用户问题、已确认的上轮选择和按需检索的候选来源。
 * [OUTPUT]: planConversation 区分目录、口径、模型 SQL 与指标组合。queryPlan 只接受候选集中的选择。
 * [POS]: 规划与执行分离。PDT 点选带原版本。PDQ 新问题由工具定位，追问仍核对原计划。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
)

func (r request) planConversation(engine *agent.Engine, in assistance) (any, error) {
	if err := agent.ValidateHistory([]string{in.Question}); err != nil {
		return nil, err
	}
	c, err := r.conversationCatalog()
	if err != nil {
		return nil, err
	}
	if len(c.Models) == 0 && len(c.Metrics) == 0 {
		return nil, denied
	}
	if in.Model != "" && c.Models[in.Model] == "" {
		return nil, denied
	}
	if err := c.reviewHistory(&in, r.catalog); err != nil {
		return nil, err
	}
	if !c.grounded(in.Question, r.catalog) {
		return agent.Answer{Ask: "当前授权范围无法确认所需来源。请指定可用标签或模型，或先申请数据权限。"}, nil
	}
	// 由 PDT 点选的单项直接核对原编码和整条版本链。修改问句后按普通对话选源。
	if target := in.Selected; target != nil {
		if in.Model != "" || in.Current != "" || target.Kind != "metric" || len(target.Versions) == 0 || len(target.Versions) > maxMetrics {
			return nil, invalid
		}
		name, ok := c.Metrics[target.Code]
		if !ok {
			return nil, denied
		}
		if in.Question != "查看"+name {
			return nil, conflict
		}
		q := Query{Metrics: []string{target.Code}, Group: []string{}, Versions: target.Versions}
		return r.propose(c, q, nil)
	}

	intent := catalogIntent(in.Question)
	if engine.Status().ToolCalling && (len(intent) > 0 || in.Current == "" && !c.continueSQL(in, engine.Status().Local)) {
		in.PriorSQL = ""
		return r.planWithTools(engine, c, in, intent)
	}
	if in.Current == "" && asksLineage(in.Question) {
		return r.explain(c, in)
	}
	if c.continueSQL(in, engine.Status().Local) {
		// 以已经生效的草稿为准，避免被旧提问中的排序或行数限制覆盖。
		in.History = nil
		return r.suggestSQL(engine, in, false)
	}
	in.PriorSQL = ""
	if in.Model != "" || in.Current != "" {
		return r.suggestSQL(engine, in, false)
	}
	return r.queryPlan(engine, c, c.Resources, in)
}

// 全量目录用于复核版本与依赖。当前候选集只包含实际命中的来源和本轮仍有效的上次选择。
func (r request) queryPlan(engine *agent.Engine, c conversationCatalog, resources agent.Resources, in assistance) (any, error) {
	selection := c
	selection.Resources = resources
	if engine.Status().ToolCalling && len(resources.Metrics) == 0 && len(resources.Models) == 1 {
		for code := range resources.Models {
			in.Model = code
		}
		return r.suggestSQL(engine, in, false)
	}
	if len(resources.Metrics) == 0 {
		if engine.Status().ToolCalling {
			return agent.Answer{Ask: "请指定一个要查询的模型及字段。"}, nil
		}
		// 排序和筛选常省略表名。只复用已通过 reviewHistory 的追问来源。
		if !c.mentionsModel(c.context(in)) {
			return agent.Answer{Ask: "当前范围没有可用标签。请指定已授权的模型名称或字段。"}, nil
		}
		return r.suggestSQL(engine, in, false)
	}
	// 只点名一个明确的指标时，不需要推理服务猜测额外的分组或来源。
	if text := strings.TrimSpace(in.Question); strings.HasPrefix(text, "查看") {
		key := strings.TrimSpace(strings.TrimPrefix(text, "查看"))
		if code := catalogCode(key, resources.Metrics); code != "" && catalogCode(key, c.Models) == "" {
			return r.propose(c, Query{Metrics: []string{code}, Group: []string{}}, nil)
		}
	}
	var choice agent.Choice
	task, err := agent.AnalysisTask(resources, in.Question, &choice).WithHistory(in.History)
	if err != nil {
		return nil, err
	}
	prev := c.followUp(in)
	if prev != nil {
		if prev.Query.Versions == nil || len(prev.Measures) > 1 {
			return nil, invalid
		}
		if _, err := r.resolveMixed(prev.Query, prev.Measures); err != nil {
			return nil, err
		}
		task = task.WithSelection(prev.choice())
	}
	clarify := agent.Answer{Ask: "想查哪个标签或模型？请补充名称、分组或筛选条件。"}
	reply, err := engine.Suggest(r.Context(), task)
	if errors.Is(err, agent.ErrDraft) {
		return clarify, nil
	}
	if err != nil || reply.Ask != "" {
		return reply, err
	}
	q, models, err := selection.buildChoice(in, choice, prev)
	if err != nil {
		return clarify, nil
	}
	if len(q.Metrics) == 0 {
		if len(models) != 1 {
			return agent.Answer{Ask: "想查看哪个模型的明细？请指定模型和字段。"}, nil
		}
		in.Model = models[0]
		return r.suggestSQL(engine, in, false)
	}
	// 标签名中的“记录数”“平均”等属于已定义口径，不能再追加一次临时统计。
	text := in.Question
	if prev == nil {
		text = c.context(in)
	}
	for _, key := range q.Metrics {
		text = strings.ReplaceAll(text, c.Metrics[key], " ")
	}
	var measures []modelMeasure
	var ask string
	if prev != nil && len(prev.Measures) > 0 && !aggregateWords.MatchString(text) && !countWords.MatchString(text) {
		measures = prev.Measures
	} else {
		measures, ask = c.measure(text, models, q.Group)
	}
	if ask != "" {
		return agent.Answer{Ask: ask}, nil
	}
	return r.propose(c, q, measures)
}
