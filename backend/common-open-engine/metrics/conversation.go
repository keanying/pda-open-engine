/**
 * [INPUT]: 用户的本轮问题、最近提问和当前环境中通过权限复核的资源编码。
 * [OUTPUT]: 复核历史后合并追加指标与分组。本机模型可沿用上一条有效草稿。指标方案返回固定口径、计算步骤、SQL 和版本。
 * [POS]: 只读规划。模型无查询工具。确认后由 PDQ 沿用 query 复核版本、模型、字段和行范围。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
)

type conversationCatalog struct {
	agent.Resources
	fields    map[string][]string
	concepts  map[string]int64
	versions  map[string]int64
	times     []string
	defs      map[string]Definition
	bindings  map[string]Concept
	chains    []Hierarchy
	revisions map[string]int64
}

func (r request) conversationCatalog() (conversationCatalog, error) {
	index := conversationCatalog{
		Resources: agent.Resources{Metrics: map[string]string{}, Models: map[string]string{}, Dimensions: map[string]string{}},
		fields:    map[string][]string{}, concepts: map[string]int64{}, versions: map[string]int64{},
		defs: map[string]Definition{}, bindings: map[string]Concept{},
	}
	for code, table := range r.endpointScope().Models {
		index.Models[code] = r.catalog.Models[code].Name
		index.fields[code] = table.Fields
	}
	assets, defs, err := r.definitions(r.Context())
	if err != nil {
		return index, err
	}
	items, _ := r.visibleMetrics(assets, defs, false)
	for _, a := range items {
		index.versions[a.Code] = a.Revision
		index.Metrics[a.Code] = r.catalog.Tags[a.Code]
		index.defs[a.Code] = defs[a.Code]
	}
	concepts, err := concepts(r)
	if err != nil {
		return index, err
	}
	chains, current, err := hierarchies(r, concepts)
	if err != nil {
		return index, err
	}
	index.revisions = current.chains
	for _, a := range chains {
		if current.chains[a.Code] == 0 {
			continue
		}
		var h Hierarchy
		if json.Unmarshal(a.Body, &h) != nil {
			return index, unavailable
		}
		index.chains = append(index.chains, h)
	}
	covered := map[[2]string]bool{}
	for _, item := range concepts {
		var c Concept
		if json.Unmarshal(item.Body, &c) != nil {
			return index, unavailable
		}
		if c.Disabled {
			continue
		}
		index.concepts[c.Code] = item.Revision
		index.bindings[c.Code] = c
		for _, b := range c.Bindings {
			covered[[2]string{b.Model, b.Field}] = true
		}
		index.Dimensions[c.Code] = c.Name
		if c.Kind == "time" {
			index.times = append(index.times, c.Code)
		}
	}
	// 已映射的字段只展示业务维度，避免把同一日期的多个物理列当成独立分组。
	for _, d := range index.defs {
		for key, field := range d.Dimensions {
			if !covered[[2]string{d.Model, field}] && index.Dimensions[key] == "" {
				index.Dimensions[key] = key
			}
		}
	}
	return index, nil
}

// 匹配有界的英文编码与完整中文名。重名和不在授权清单内的资源不自动采用。
var resourceWords = regexp.MustCompile(`[a-zA-Z_][a-zA-Z_0-9]*`)

func namesIn(text string, names map[string]string) []string {
	terms := resourceWords.FindAllString(text, -1)
	var found []string
	for code, name := range names {
		if slices.Contains(terms, code) {
			found = append(found, code)
			continue
		}
		if name == "" || name == code || !strings.Contains(text, name) {
			continue
		}
		rest := text
		for _, long := range names {
			if long != name && strings.Contains(long, name) {
				rest = strings.ReplaceAll(rest, long, "")
			}
		}
		if strings.Contains(rest, name) {
			found = append(found, code)
		}
	}
	slices.SortFunc(found, func(a, b string) int {
		pos := func(k string) int {
			if i := strings.Index(text, names[k]); i >= 0 {
				return i
			}
			return strings.Index(text, k)
		}
		if pos(a) == pos(b) {
			return strings.Compare(a, b)
		}
		return pos(a) - pos(b)
	})
	return found
}

// 用服务端的全量名称排除不可用来源。拒绝时不返回命中的名称，也不把它发给模型。
// 例如用户只获售票权限时，不能把售票金额换个别名当作退款。
func (c conversationCatalog) grounded(question string, all auth.Catalog) bool {
	for _, code := range namesIn(question, all.Tags) {
		if _, ok := c.Metrics[code]; !ok {
			return false
		}
	}
	models := map[string]string{}
	for code, model := range all.Models {
		models[code] = model.Name
	}
	for _, code := range namesIn(question, models) {
		if _, ok := c.Models[code]; !ok {
			return false
		}
	}
	return true
}

// 旧问题可能被拒绝过，或在本轮之前已被撤权。只保留之后连续可用的提问。
func (c conversationCatalog) reviewHistory(in *assistance, all auth.Catalog) error {
	if err := agent.ValidateHistory(in.History); err != nil {
		return err
	}
	for i := len(in.History) - 1; i >= 0; i-- {
		if !c.grounded(in.History[i], all) {
			in.History = in.History[i+1:]
			in.PriorSQL = ""
			break
		}
	}
	if len(in.History) == 0 {
		in.Previous = nil
	}
	return nil
}

func (c conversationCatalog) mentionsModel(text string) bool {
	if len(namesIn(text, c.Models)) > 0 {
		return true
	}
	terms := resourceWords.FindAllString(text, -1)
	for _, fields := range c.fields {
		if slices.ContainsFunc(terms, func(s string) bool { return slices.Contains(fields, s) }) {
			return true
		}
	}
	return false
}

func catalogCode(value string, names map[string]string) string {
	if _, ok := names[value]; ok {
		return value
	}
	match := ""
	for code, name := range names {
		if name == value || name+"="+code == value {
			if match != "" {
				return ""
			}
			match = code
		}
	}
	return match
}

func include(values []string, value string) []string {
	if value != "" && !slices.Contains(values, value) {
		return append(values, value)
	}
	return values
}

var countWords = regexp.MustCompile(`(?i)记录数|笔数|条数|行数|计数|多少条|\bcount\b`)
var periodWords = regexp.MustCompile(`(?:每|按|逐|各|改成|改为|换成)(日|天|月|年)|(?:和|、)(月份|年份)`)
var calendarValue = regexp.MustCompile(`^\d{4}(-\d{2}){0,2}$`)
var oneFilter = regexp.MustCompile(`(?:只看|仅看|只要|限定)\s*([^，。；,;\n]+)$`)

func (c conversationCatalog) selection(answer agent.Choice, text string) (Query, []string, error) {
	q := Query{Metrics: []string{}, Group: []string{}, Concepts: map[string]int64{}}
	var models []string
	for _, value := range answer.Sources {
		tag, model := catalogCode(value, c.Metrics), catalogCode(value, c.Models)
		if tag == "" && model == "" && catalogCode(value, c.Dimensions) != "" && slices.Contains(answer.Group, value) {
			continue
		}
		if (tag == "") == (model == "") {
			return q, nil, agent.ErrDraft
		}
		q.Metrics = include(q.Metrics, tag)
		models = include(models, model)
	}
	// 明确提到的完整名称优先于推理服务的近似匹配。
	explicit := namesIn(text, c.Metrics)
	if exact := explicit; len(exact) > 0 {
		for _, key := range exact {
			if catalogCode(c.Metrics[key], c.Metrics) == "" && !slices.Contains(resourceWords.FindAllString(text, -1), key) {
				return q, nil, agent.ErrDraft
			}
		}
		// 例如“净支付和目标”。保留模型识别出的目标，但不引入人均净支付。
		for _, k := range q.Metrics {
			name := []rune(c.Metrics[k])
			if len(name) > 2 && strings.Contains(text, string(name[len(name)-2:])) && !slices.ContainsFunc(exact, func(e string) bool {
				return strings.Contains(c.Metrics[k], c.Metrics[e]) || strings.Contains(c.Metrics[e], c.Metrics[k])
			}) {
				exact = include(exact, k)
			}
		}
		q.Metrics = exact
	}
	if exact := namesIn(text, c.Models); len(exact) > 0 {
		models = exact
		// 明确点名模型查看明细时，不把表名近似的指标混进来。
		if len(explicit) == 0 && !countWords.MatchString(text) && !aggregateWords.MatchString(text) {
			q.Metrics = []string{}
		}
	}
	if len(q.Metrics) == 0 {
		return q, models, nil
	}
	for _, value := range answer.Group {
		k := catalogCode(value, c.Dimensions)
		if k == "" && len(c.times) == 1 && slices.Contains([]string{"月", "月份", "年", "年份", "日期", "date", "year", "month", "day"}, value) {
			k = c.times[0]
		}
		if k == "" {
			return q, nil, agent.ErrDraft
		}
		q.Group = include(q.Group, k)
	}
	if matches := periodWords.FindAllStringSubmatch(text, -1); len(matches) > 0 && len(c.times) == 1 {
		key := c.times[0]
		m := matches[len(matches)-1]
		grain := map[string]string{"月": "month", "年": "year", "日": "day", "天": "day", "月份": "month", "年份": "year"}[m[1]+m[2]]
		q.Group = include(q.Group, key)
		q.Periods = map[string]string{key: grain}
	}
	q.Where = map[string][]string{}
	for name, values := range answer.Where {
		k := catalogCode(name, c.Dimensions)
		if k == "" || len(values) == 0 {
			return q, nil, agent.ErrDraft
		}
		for _, v := range values {
			if v == "" || !strings.Contains(text, v) {
				return q, nil, agent.ErrDraft
			}
		}
		q.Where[k] = values
	}
	if filter := oneFilter.FindStringSubmatch(strings.TrimRight(text, "。 ")); filter != nil && len(q.Where) == 0 {
		raw := strings.TrimSpace(filter[1])
		keys := namesIn(raw, c.Dimensions)
		if len(keys) == 0 {
			// 同时按城市和月份分组时，只在日期与非日期列中有唯一候选时补全。
			for _, k := range q.Group {
				if len(q.Group) == 1 || calendarValue.MatchString(raw) == slices.Contains(c.times, k) {
					keys = append(keys, k)
				}
			}
		}
		if len(keys) != 1 {
			return q, nil, agent.ErrDraft
		}
		k := keys[0]
		raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(raw, c.Dimensions[k]), k))
		if raw == "" || strings.ContainsAny(raw, "、 ，") {
			return q, nil, agent.ErrDraft
		}
		q.Where[k] = []string{raw}
	}
	for _, k := range append(slices.Clone(q.Group), slices.Collect(maps.Keys(q.Where))...) {
		if rev := c.concepts[k]; rev != 0 {
			q.Concepts[k] = rev
		}
	}
	return q, models, nil
}

// 临时列只接受用户明确指定的聚合。COUNT(*) 与 COUNT(字段) 的空值含义不同。
var rowCount = regexp.MustCompile(`记录数|笔数|条数|行数|多少条`)
var expression = regexp.MustCompile(`(?i)\b(count|sum|avg|max|min)\s*\(\s*(?:distinct\s+)?([^)]*)\)`)
var aggregateWords = regexp.MustCompile(`(?i)去重|distinct|平均|均值|\bavg\b|最小|最低|\bmin\b|最大|最高|\bmax\b|求和|合计|\bsum\b`)

func (c conversationCatalog) measure(text string, models []string, group []string) ([]modelMeasure, string) {
	agg := ""
	if countWords.MatchString(text) {
		agg = "COUNT"
	}
	for _, word := range aggregateWords.FindAllString(strings.ToLower(text), -1) {
		var op string
		switch word {
		case "distinct", "去重":
			op = "COUNT_DISTINCT"
		case "avg", "平均", "均值":
			op = "AVG"
		case "min", "最低", "最小":
			op = "MIN"
		case "max", "最高", "最大":
			op = "MAX"
		default:
			op = "SUM"
		}
		if agg != "" && op != agg && !(op == "COUNT_DISTINCT" && agg == "COUNT") {
			return nil, "要添加哪一项模型统计？请指定一个模型、字段和聚合方式。"
		}
		agg = op
	}
	if agg == "" && len(namesIn(text, c.Models)) == 0 {
		return nil, ""
	}
	if len(models) == 0 && agg != "COUNT" && agg != "COUNT_DISTINCT" {
		return nil, ""
	}
	if len(models) != 1 {
		return nil, "需要搭配哪个模型的统计？请补充模型名称和统计字段。"
	}
	model := models[0]
	var fields []string
	if expressions := expression.FindAllStringSubmatch(text, -1); len(expressions) > 0 {
		field := strings.TrimSpace(expressions[0][2])
		if len(expressions) != 1 || !(agg == "COUNT" && field == "*" || slices.Contains(c.fields[model], field)) {
			return nil, "请确认需要统计的授权字段，每次只补充一项模型统计。"
		}
		fields = []string{field}
	} else {
		for _, term := range resourceWords.FindAllString(text, -1) {
			if slices.Contains(c.fields[model], term) && !slices.Contains(group, term) {
				fields = include(fields, term)
			}
		}
		if agg == "COUNT" && rowCount.MatchString(text) && !strings.Contains(text, "计数") {
			fields = []string{"*"}
		}
	}
	if len(fields) != 1 || agg == "" {
		return nil, "请指定「" + c.Models[model] + "」的一个字段和计算方式，例如求和、平均或去重计数。"
	}
	return []modelMeasure{{Model: model, Field: fields[0], Aggregate: agg}}, ""
}

var additive = regexp.MustCompile(`^(再加|加上|加个|再看|补充|再补|同时|还要|再来|再?(增加|追加|加入))`)
var groupClause = regexp.MustCompile(`(?:^|[，,；;]\s*)(?:再|改成|改为|换成|换为)?(?:按|每|各|逐)[^，,；;。\n]+?` +
	`(?:(?:分组|汇总|统计)(?:[以之]?后)?|[，,；;]|$)[，,；;\s]*`)
var refine = regexp.MustCompile(`^(那|再|改成|改为|还是|换成|换个|换为|只看|只要|只保留|取前|限定|仅看|继续|加上|加个|补充|按|分|每|各)`)
var editSQL = regexp.MustCompile(`^(取消|去掉|保留|排序|升序|降序|倒序|筛选|限制|取第)`)

// 只让本机推理复用纯模型草稿。切换来源、显式附带语句或开始新对话均切断旧语境。
func (c conversationCatalog) continueSQL(in assistance, local bool) bool {
	if !local || in.PriorSQL == "" || in.Current != "" || in.Previous != nil || len(in.History) == 0 {
		return false
	}
	text := strings.TrimSpace(in.Question)
	return (refine.MatchString(text) || additive.MatchString(text) || editSQL.MatchString(text)) &&
		len(namesIn(text, c.Metrics))+len(namesIn(text, c.Models)) == 0
}

// “按城市分组，再加目标”承接上一轮。“按城市看退款，再加目标”已另指来源。
func (c conversationCatalog) addsSources(text string) bool {
	if additive.MatchString(text) {
		return true
	}
	group := groupClause.FindString(text)
	return group != "" && strings.HasPrefix(text, group) && additive.MatchString(text[len(group):]) &&
		len(namesIn(group, c.Metrics))+len(namesIn(group, c.Models)) == 0
}

func (c conversationCatalog) continuesPlan(text string) bool {
	return c.addsSources(text) || refine.MatchString(text) && len(namesIn(text, c.Metrics))+len(namesIn(text, c.Models)) == 0
}

func (c conversationCatalog) context(in assistance) string {
	text := strings.TrimSpace(in.Question)
	if len(in.History) > 0 && c.continuesPlan(text) {
		for i := len(in.History) - 1; i >= 0; i-- {
			prev := in.History[i]
			text = prev + "\n" + text
			if !c.addsSources(prev) && len(namesIn(prev, c.Metrics))+len(namesIn(prev, c.Models)) > 0 {
				break
			}
		}
	}
	return text
}

// 追问只复用上一份经当前权限复核的计划。只把来源和分组编码交给模型。
// 附加指标、改分组、改筛选分别保留未改动的部分，结果行始终留在查询窗口。
type previousPlan struct {
	Query    Query          `json:"query"`
	Measures []modelMeasure `json:"measures"`
}

func (p *previousPlan) choice() agent.Choice {
	prev := agent.Choice{Sources: slices.Clone(p.Query.Metrics), Group: slices.Clone(p.Query.Group)}
	for _, m := range p.Measures {
		prev.Sources = include(prev.Sources, m.Model)
	}
	if h := p.Query.Hierarchy; h != nil {
		prev.Group = include(prev.Group, h.Level)
	}
	return prev
}

func (c conversationCatalog) followUp(in assistance) *previousPlan {
	if in.Previous == nil || len(in.History) == 0 {
		return nil
	}
	text := strings.TrimSpace(in.Question)
	if c.continuesPlan(text) {
		return in.Previous
	}
	return nil
}

func (c conversationCatalog) buildChoice(in assistance, answer agent.Choice, prev *previousPlan) (Query, []string, error) {
	text := strings.TrimSpace(in.Question)
	add := prev != nil && c.addsSources(text)
	if prev != nil {
		last := prev.choice()
		answer.Sources = append(last.Sources, answer.Sources...)
		if group := groupClause.FindString(text); add && group != "" {
			if keys := namesIn(group, c.Dimensions); len(keys) > 0 {
				answer.Group = keys
			}
		} else if add || oneFilter.MatchString(text) {
			answer.Group = last.Group
		}
		for k, values := range prev.Query.Where {
			if slices.Equal(answer.Where[k], values) {
				delete(answer.Where, k)
			}
		}
	} else {
		text = c.context(in)
	}
	q, models, err := c.selection(answer, text)
	if err != nil || prev == nil {
		return q, models, err
	}
	if q.Where == nil {
		q.Where = map[string][]string{}
	}
	metrics := slices.Clone(prev.Query.Metrics)
	if add {
		for _, code := range q.Metrics {
			metrics = include(metrics, code)
		}
	}
	q.Metrics = metrics
	for key, values := range prev.Query.Where {
		if q.Where[key] == nil {
			q.Where[key] = values
			if c.concepts[key] > 0 {
				q.Concepts[key] = c.concepts[key]
			}
		}
	}
	for key, period := range prev.Query.Periods {
		if slices.Contains(q.Group, key) && q.Periods[key] == "" {
			if q.Periods == nil {
				q.Periods = map[string]string{}
			}
			q.Periods[key] = period
		}
	}
	return q, models, nil
}

// 只在事实表没有共同直连字段时，寻找 PDT 确认过的单条层级。
// 例如日成交与月计划都有城市字段；售票与退款需从景区上卷到城市。
func (c conversationCatalog) rollup(q *Query, measures []modelMeasure) string {
	required := map[string]bool{}
	visited := map[string]bool{}
	var visit func(string)
	visit = func(code string) {
		if visited[code] {
			return
		}
		visited[code] = true
		d := c.defs[code]
		if d.Formula == nil {
			required[d.Model] = true
			return
		}
		visit(d.Formula.Left)
		visit(d.Formula.Right)
	}
	for _, id := range q.Metrics {
		visit(id)
	}
	for _, m := range measures {
		required[m.Model] = true
	}

	var missing []string
	for key := range q.Concepts {
		concept := c.bindings[key]
		for model := range required {
			if !slices.ContainsFunc(concept.Bindings, func(b Binding) bool { return b.Model == model }) {
				missing = include(missing, key)
			}
		}
	}
	if len(missing) == 0 {
		return ""
	}
	var selected Hierarchy
	for _, h := range c.chains {
		if slices.ContainsFunc(missing, func(k string) bool { return h.index(k) < 0 }) {
			continue
		}
		if selected.Code != "" {
			return "有多条适用的层级关系，请在指标查询里选择业务层级。"
		}
		selected = h
	}
	level := slices.IndexFunc(selected.Levels, func(l Level) bool { return slices.Contains(q.Group, l.Code) })
	if level < 0 {
		return "所选来源没有共同的分组或筛选维度，请调整维度后再试。"
	}
	q.Hierarchy = &HierarchyRef{Code: selected.Code, Revision: c.revisions[selected.Code], Level: selected.Levels[level].Code}
	for _, l := range selected.Levels {
		delete(q.Concepts, l.Code)
	}
	q.Group = slices.DeleteFunc(q.Group, func(k string) bool { return selected.index(k) >= 0 })
	return ""
}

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
	if len(c.Metrics) == 0 {
		// 排序和筛选常省略表名。只复用已通过 reviewHistory 的追问来源。
		if !c.mentionsModel(c.context(in)) {
			return agent.Answer{Ask: "当前范围没有可用标签。请指定已授权的模型名称或字段。"}, nil
		}
		return r.suggestSQL(engine, in, false)
	}
	// 只点名一个明确的指标时，不需要推理服务猜测额外的分组或来源。
	if text := strings.TrimSpace(in.Question); strings.HasPrefix(text, "查看") {
		key := strings.TrimSpace(strings.TrimPrefix(text, "查看"))
		if code := catalogCode(key, c.Metrics); code != "" && catalogCode(key, c.Models) == "" {
			return r.propose(c, Query{Metrics: []string{code}, Group: []string{}}, nil)
		}
	}
	var choice agent.Choice
	task, err := agent.AnalysisTask(c.Resources, in.Question, &choice).WithHistory(in.History)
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
	q, models, err := c.buildChoice(in, choice, prev)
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

// 直接选中的指标和推理服务返回的方案共用分组、授权与版本复核。
func (r request) propose(c conversationCatalog, q Query, measures []modelMeasure) (any, error) {
	if ask := c.rollup(&q, measures); ask != "" {
		return agent.Answer{Ask: ask}, nil
	}
	p, err := r.resolveMixed(q, measures)
	if err != nil {
		if strings.Contains(err.Error(), "请调整") || strings.Contains(err.Error(), "请按 ") {
			return agent.Answer{Ask: err.Error()}, nil
		}
		return nil, err
	}
	q.Versions = p.Query.Versions
	groups := q.Group
	if p.Hierarchy != nil {
		q.Hierarchy = p.Query.Hierarchy
		p = p.atLevel(p.Hierarchy.index(q.Hierarchy.Level), nil)
		groups = p.Query.Group
	}
	for code, v := range q.Versions {
		if c.versions[code] != v {
			return nil, conflict
		}
	}
	headers := map[string]string{}
	for _, id := range q.Metrics {
		headers[id] = c.Metrics[id]
	}
	for _, id := range append(slices.Clone(groups), slices.Collect(maps.Keys(q.Where))...) {
		headers[id] = c.Dimensions[id]
		if grain := p.timeKeys[id]; grain != "" {
			headers[id] += "（" + map[string]string{"month": "月", "day": "日", "year": "年"}[grain] + "）"
			if slices.Contains(q.Group, id) {
				if q.Periods == nil {
					q.Periods = map[string]string{}
				}
				q.Periods[id] = grain
			}
		}
	}
	for i, m := range measures {
		id := p.Query.Metrics[i+len(q.Metrics)]
		headers[id] = fmt.Sprintf("%s · %s(%s)", c.Models[m.Model], m.Aggregate, m.Field)
	}
	answer := row{"query": q, "measures": measures, "columns": p.Query.Metrics, "groups": groups, "headers": headers, "steps": p.calculationSteps(c)}
	if draft, err := p.draftSQL(r.endpointScope()); err == nil {
		answer["draft"] = draft
	} else {
		answer["sqlNotice"] = "当前组合超出即席 SQL 的支持范围。可按指标口径运行，或减少指标和分组后重试。"
	}
	return answer, nil
}

// 只解释本次通过校验的计算依赖。账号行范围、提示词和模型原始输出不进入对话。
func (p compiled) calculationSteps(c conversationCatalog) []string {
	steps := make([]string, 0, len(p.order))
	name := func(key string) string {
		if label := c.Metrics[key]; label != "" {
			return label
		}
		return key
	}
	ops := map[string]string{"SUM": "求和", "COUNT": "计数", "COUNT_DISTINCT": "去重计数", "MIN": "取最小值", "MAX": "取最大值", "AVG": "求平均"}
	symbols := map[string]string{"+": "+", "-": "−", "*": "×", "/": "÷"}
	for _, code := range p.order {
		d := p.Definitions[code]
		if f := d.Formula; f != nil {
			steps = append(steps, name(code)+" = "+name(f.Left)+" "+symbols[f.Op]+" "+name(f.Right))
			continue
		}
		action := ops[d.Aggregate]
		if action == "" {
			action = d.Aggregate
		}
		source := d.Model + "." + d.Field
		if d.countsRows() {
			source = d.Model + " 的记录"
		}
		step := "对 " + source + " " + action
		if len(d.Filters) > 0 {
			conditions := make([]string, len(d.Filters))
			for i, f := range d.Filters {
				conditions[i] = fmt.Sprintf("%s %s %q", f.Field, f.Op, f.Value)
			}
			step = "限定 " + strings.Join(conditions, " 且 ") + " 后，" + step
		}
		if c.Metrics[code] != "" {
			step += "，得到" + name(code)
		}
		steps = append(steps, step)
	}
	return steps
}
