/**
 * [INPUT]: PDQ 问数、PDT 选定的模型、公共 Agent 的工具结果及 PDS 生效范围。
 * [OUTPUT]: 限定可见工具，区分目录问答与查询规划。只从已检索来源或已复核的上轮计划起草。
 * [POS]: 目录问题不进入 SQL 编辑器。工具摘要只随本轮响应返回。审计只存工具名。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
)

var (
	apiWords   = regexp.MustCompile(`(?i)\bapis?\b|接口`)
	fieldWords = regexp.MustCompile(`字段列表|列名|表结构|(?:哪些|什么|可用|列出|查看|包含|有什么|有啥|能查).{0,24}(?:字段|列)|字段.{0,6}(?:哪些|什么|列表|有啥)|(?:字段|的列)[呢吗呀啊？?。！! ]*$`)
	listWords  = regexp.MustCompile(`哪些|哪几|有什么|有啥|列出|列一下|找[一找下]|查找|搜索|检索|目录|列表|可用的|已授权|可以用|可访问|有权限`)
)

// 明确查目录时限定工具类别，不起草 SQL。并列点名时保留每一类，允许模型分轮补查。
func catalogIntent(text string) []string {
	if asksLineage(text) && !directoryOnly.MatchString(text) {
		return []string{agent.GetLineage}
	}
	var tools []string
	list := listWords.MatchString(text) || directoryOnly.MatchString(text)
	if fieldWords.MatchString(text) && (!apiWords.MatchString(text) || strings.Contains(text, "模型")) {
		tools = append(tools, agent.ListFields)
	} else if list && (strings.Contains(text, "模型") || strings.Contains(strings.ReplaceAll(text, "列表", ""), "表")) {
		tools = append(tools, agent.SearchModels)
	}
	if list && (strings.Contains(text, "标签") || strings.Contains(text, "指标")) {
		tools = append(tools, agent.SearchMetrics)
	}
	if apiWords.MatchString(text) {
		tools = append(tools, agent.SearchAPIs)
	}
	return tools
}

func (t *catalogTools) allowed() []string {
	if len(t.intent) > 0 {
		var tools []string
		for _, name := range t.intent {
			if name == agent.SearchAPIs && !t.r.user.HasModule("PDD") {
				continue
			}
			if t.in.Model != "" && name != agent.GetLineage && name != agent.ListFields && name != agent.SearchModels {
				continue
			}
			tools = append(tools, name)
		}
		return tools
	}
	if t.in.Model != "" {
		return []string{agent.ListFields}
	}
	var tools []string
	if len(t.c.Models) > 0 {
		tools = append(tools, agent.SearchModels, agent.ListFields)
	}
	if len(t.c.Metrics) > 0 {
		tools = append(tools, agent.SearchMetrics)
	}
	tools = append(tools, agent.GetLineage)
	if t.r.user.HasModule("PDD") {
		tools = append(tools, agent.SearchAPIs)
	}
	return tools
}

func (t *catalogTools) explore(engine *agent.Engine) ([]agent.Finding, error) {
	names := t.allowed()
	if len(names) == 0 {
		return nil, denied
	}
	var required []string
	if len(t.intent) > 0 {
		required = names
	} else if t.in.Model == "" {
		if len(namesIn(t.in.Question, t.c.Models)) > 0 {
			required = append(required, agent.SearchModels)
		}
		if len(namesIn(t.in.Question, t.c.Metrics)) > 0 {
			required = append(required, agent.SearchMetrics)
		}
		if len(required) == 2 {
			// 用户已指定混查来源，只补查模型、字段和指标，避免无关的接口检索。
			names = []string{agent.SearchModels, agent.ListFields, agent.SearchMetrics}
		}
	}
	// 元数据读取期间也可能收到撤权。进入下一次推理前复核，拒绝回传过期结果。
	lookup := func(ctx context.Context, name, keyword string) (agent.Finding, error) {
		result, err := t.lookup(ctx, name, keyword)
		if err != nil {
			return agent.Finding{}, err
		}
		return result, t.r.checkToolAccess(ctx)
	}
	findings, err := engine.Explore(t.r.Context(), t.in.Question, names, lookup, required...)
	if err != nil {
		return nil, err
	}
	var used []string
	for _, f := range findings {
		used = include(used, f.Tool)
	}
	t.r.audit.Target = strings.Join(used, ",")
	return findings, t.r.checkToolAccess(t.r.Context())
}

func (r request) withFindings(findings []agent.Finding, answer any, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	if err := r.checkToolAccess(r.Context()); err != nil {
		return nil, err
	}
	var result row
	switch v := answer.(type) {
	case row:
		result = v
	case agent.Answer:
		result = row{}
		if v.Draft != "" {
			result["draft"] = v.Draft
		}
		if v.Ask != "" {
			result["ask"] = v.Ask
		}
	default:
		return nil, invalid
	}
	result["tools"] = findings
	return result, nil
}

// 不将结果行、历史 SQL、where 值或整个资源库拼入工具请求。只延用上一轮明确选择的来源。
func (t *catalogTools) candidates(findings []agent.Finding, prev *previousPlan) agent.Resources {
	out := agent.Resources{Metrics: map[string]string{}, Models: map[string]string{}, Dimensions: t.c.Dimensions}
	for _, f := range findings {
		for _, hit := range f.Items {
			switch hit.Kind {
			case "metric":
				out.Metrics[hit.Code] = t.c.Metrics[hit.Code]
			case "model":
				out.Models[hit.Code] = t.c.Models[hit.Code]
			}
		}
	}
	if prev != nil {
		for _, k := range prev.Query.Metrics {
			out.Metrics[k] = t.c.Metrics[k]
		}
		for _, m := range prev.Measures {
			out.Models[m.Model] = t.c.Models[m.Model]
		}
	}
	return out
}

func (r request) planWithTools(engine *agent.Engine, c conversationCatalog, in assistance, intent []string) (any, error) {
	t := catalogTools{r: r, c: c, in: in, intent: intent}
	prev := c.followUp(in)
	if prev != nil && len(intent) == 0 {
		if prev.Query.Versions == nil || len(prev.Measures) > 1 {
			return nil, invalid
		}
		if _, err := r.resolveMixed(prev.Query, prev.Measures); err != nil {
			return nil, err
		}
	}
	if len(t.allowed()) == 0 {
		return agent.Answer{Ask: "当前授权或所选模型范围不支持此检索，请检查范围。"}, nil
	}
	findings, err := t.explore(engine)
	if err != nil {
		return nil, err
	}
	if t.detail != nil {
		return r.withFindings(findings, t.detail, nil)
	}
	if len(intent) > 0 || !slices.ContainsFunc(findings, func(f agent.Finding) bool { return f.Tool != agent.SearchAPIs && f.Tool != agent.GetLineage }) {
		return r.withFindings(findings, row{"catalog": true}, nil)
	}
	resources := t.candidates(findings, prev)
	if len(resources.Models)+len(resources.Metrics) == 0 || !hasNamedSources(c, in.Question, resources) {
		return r.withFindings(findings, agent.Answer{Ask: "没有找到完整的授权来源，请补充标签或模型的名称、编码。"}, nil)
	}
	answer, err := r.queryPlan(engine, c, resources, in)
	return r.withFindings(findings, answer, err)
}

// 漏掉明确点名的任一来源就追问，不能悄悄缩小问题范围。
func hasNamedSources(c conversationCatalog, text string, found agent.Resources) bool {
	for _, k := range namesIn(text, c.Metrics) {
		if _, ok := found.Metrics[k]; !ok {
			return false
		}
	}
	for _, k := range namesIn(text, c.Models) {
		if _, ok := found.Models[k]; !ok {
			return false
		}
	}
	return true
}

// PDT 固定来源后只允许检索这一张表的已授权列。原语句先通过业务校验，工具不接收 SQL。
func (r request) metricWithTools(engine *agent.Engine, in assistance) (any, error) {
	task, err := r.sqlTask(in, true)
	if err != nil {
		return nil, err
	}
	table := r.endpointScope().Models[in.Model]
	c := conversationCatalog{Resources: agent.Resources{Models: map[string]string{in.Model: r.catalog.Models[in.Model].Name}}, fields: map[string][]string{in.Model: table.Fields}}
	t := catalogTools{r: r, c: c, in: in, intent: []string{agent.ListFields}}
	findings, err := t.explore(engine)
	if err != nil {
		return nil, err
	}
	answer, err := r.suggestTask(engine, in, task)
	return r.withFindings(findings, answer, err)
}
