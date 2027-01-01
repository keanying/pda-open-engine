/**
 * [INPUT]: 当前账号的指标、模型、字段和本体目录。已发布任务与服务提供冻结版本。
 * [OUTPUT]: 从指标或模型追溯一层直接关系。附上实际度量列、计算单位和可见发布引用。
 * [POS]: PDT 详情和 PDQ 问数共用只读口径。按定义连线，不执行查询，不推测 SQL 依赖。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
)

type lineageTarget struct {
	Kind     string           `json:"kind"`
	Code     string           `json:"code"`
	Versions map[string]int64 `json:"versions,omitempty"`
}

type lineageNode struct {
	Kind     string   `json:"kind"`
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Revision int64    `json:"revision,omitempty"`
	Field    string   `json:"field,omitempty"`
	Fields   []string `json:"fields,omitempty"`
}

type lineageView struct {
	Focus      lineageNode      `json:"focus"`
	Definition *Definition      `json:"definition,omitempty"`
	Unit       string           `json:"unit,omitempty"`
	Versions   map[string]int64 `json:"versions,omitempty"`
	Upstream   []lineageNode    `json:"upstream"`
	Downstream []lineageNode    `json:"downstream"`
	Sources    []lineageNode    `json:"sources,omitempty"`
	Uses       []row            `json:"uses,omitempty"`
}

func lineage(r request) (any, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	var target lineageTarget
	if err := r.decode(&target); err != nil {
		return nil, err
	}
	c, err := r.conversationCatalog()
	if err != nil {
		return nil, err
	}
	return r.describe(c, target)
}

func (c conversationCatalog) metricNode(code string) lineageNode {
	return lineageNode{Kind: "metric", Code: code, Name: c.Metrics[code], Revision: c.versions[code]}
}

// 物理模型只反查直接使用列的指标。分组列和筛选列也构成依赖。
func (c conversationCatalog) dependents(kind, code string) []lineageNode {
	out := []lineageNode{}
	for _, k := range slices.Sorted(maps.Keys(c.defs)) {
		d := c.defs[k]
		if kind == "model" && d.Model == code {
			node := c.metricNode(k)
			fields := []string{d.Field}
			for _, field := range d.Dimensions {
				fields = include(fields, field)
			}
			for _, f := range d.Filters {
				fields = include(fields, f.Field)
			}
			slices.Sort(fields)
			node.Field, node.Fields = d.Field, fields
			out = append(out, node)
		} else if f := d.Formula; kind == "metric" && f != nil && (f.Left == code || f.Right == code) {
			out = append(out, c.metricNode(k))
		}
	}
	return out
}

func (r request) describe(c conversationCatalog, target lineageTarget) (lineageView, error) {
	code := target.Code
	v := lineageView{Upstream: []lineageNode{}}
	if !identifier.MatchString(code) || (target.Kind != "metric" && target.Kind != "model") || len(target.Versions) > maxMetrics {
		return v, invalid
	}
	if target.Kind == "model" {
		if len(c.fields[code]) == 0 {
			return v, denied
		}
		v.Focus = lineageNode{Kind: "model", Code: code, Name: c.Models[code], Fields: c.fields[code]}
		v.Downstream = c.dependents("model", code)
		return v, nil
	}
	d, ok := c.defs[code]
	if !ok {
		return v, denied
	}
	// 与问数用同一份快照。复核整条依赖，防止基础指标改版后仍解释旧的组合结果。
	p, err := compile(r.catalog, r.user, Plan{Query: Query{Metrics: []string{code}}, Definitions: c.defs})
	if err != nil {
		return v, err
	}
	v.Focus, v.Definition, v.Unit = c.metricNode(code), &d, p.units[code]
	v.Versions = map[string]int64{}
	seen := map[[2]string]bool{}
	for _, k := range p.order {
		if target.Versions != nil && target.Versions[k] != c.versions[k] {
			return lineageView{}, conflict
		}
		v.Versions[k] = c.versions[k]
		leaf := c.defs[k]
		if leaf.Formula != nil {
			continue
		}
		if !slices.Contains(c.fields[leaf.Model], leaf.Field) {
			return lineageView{}, denied
		}
		key := [2]string{leaf.Model, leaf.Field}
		if !seen[key] {
			seen[key] = true
			v.Sources = append(v.Sources, lineageNode{Kind: "model", Code: leaf.Model, Name: c.Models[leaf.Model], Field: leaf.Field, Revision: leaf.ModelRevision})
		}
	}
	if f := d.Formula; f != nil {
		for _, k := range slices.Compact([]string{f.Left, f.Right}) {
			v.Upstream = append(v.Upstream, c.metricNode(k))
		}
	} else {
		v.Upstream = v.Sources
	}
	v.Downstream = c.dependents("metric", code)
	if err := v.references(r, ontologyIndex{concepts: c.concepts, chains: c.revisions}); err != nil {
		return lineageView{}, err
	}
	return v, nil
}

// 冻结版本里的引用不等于跟随当前口径。只比较所查指标这条分支。
func (v *lineageView) addUse(kind, code, name string, revision int64, q Query, stale bool) {
	key := v.Focus.Code
	rev := q.Versions[key]
	if rev == 0 {
		return
	}
	historical := false
	for dependency, version := range v.Versions {
		if q.Versions[dependency] != version {
			historical = true
			break
		}
	}
	v.Uses = append(v.Uses, row{"kind": kind, "code": code, "name": name, "revision": revision,
		"metricRevision": rev, "historical": historical, "indirect": !slices.Contains(q.Metrics, key), "stale": stale})
}

func (v *lineageView) references(r request, index ontologyIndex) error {
	for _, kind := range []string{"job", "service"} {
		publications, err := r.publications(kind, index, v.Focus.Code)
		if err != nil {
			return err
		}
		for _, item := range publications {
			q, ok := item["query"].(Query)
			// 管理人员可能只能看见任务外壳。不得从隐藏的计划推算引用。
			if !ok || item["disabled"] == true {
				continue
			}
			v.addUse(kind, item["code"].(string), item["name"].(string), item["revision"].(int64), q, item["stale"] == true)
		}
	}
	if !r.user.HasModule("PDD") {
		return nil
	}
	entries, err := r.list(r.Context(), endpointKind, "")
	if err != nil {
		return err
	}
	for _, a := range entries {
		s, err := parseEndpoint(a)
		if err != nil {
			return err
		}
		if !s.online() || s.Live.Tags == nil || s.Live.Tags.Query.Versions[v.Focus.Code] == 0 {
			continue
		}
		// 普通 API 只认上线的标签计划。即使是接口所有者也要复核当前数据权限。
		if _, err := r.prepareTags(s.Live, false, false); err != nil {
			continue
		}
		v.addUse("endpoint", a.Code, s.Live.Spec.Name, s.Version, s.Live.Tags.Query, false)
	}
	return nil
}

// 只有询问计算依据或引用关系时才解释口径。“按月计算净支付”仍然走问数。
var explanationWords = regexp.MustCompile(
	`血缘|上游|下游|数据来?源|来源表|源表|来自哪|从哪|取自哪|哪(张|些)?表|依赖(哪|谁)|用到了?哪|影响哪` +
		`|(?:谁|哪些.*)(?:在用|用到|用了|使用|依赖|引用|调用)|被.*(使用|引用|依赖|调用)|计算(公式|逻辑|方式)` +
		`|(?:如何|怎样|怎么)(?:计算|算|定义|统计|取数|得到|来的?)|(?:解释|说明|查看|什么|看看).*口径` +
		`|(?:口径|公式|定义|来源|算法)(?:是(?:什么|啥|怎样|如何))?[呢吗呀啊？?。！! ]*$`)

// 只用明确指代或省略主语的追问继承上一项，避免把未知名称解释成旧指标。
var followLineage = regexp.MustCompile(
	`(?i)^(?:那[，, ]*)?(?:(?:它|这个|这项|该|上一个|刚才的|之前的)(?:指标|标签|模型)?的?)?` +
		`(?:口径|公式|血缘|来源|数据来源|上游|下游|是?(?:怎么|如何|怎样)|(?:数据)?(?:从哪|来自哪)|被谁|依赖哪|用到哪|影响哪|有哪些下游` +
		`|(?:谁|哪些\s*(?:任务|服务|接口|API))\s*(?:在用|用到|使用|依赖|引用|调用)了?(?:它|这个指标)?[呢吗呀啊？?。！! ]*$)`)

func asksLineage(question string) bool {
	return explanationWords.MatchString(strings.TrimSpace(question))
}

// 不把定义、行数据、筛选值或下游清单交给推理服务。重名时要求明确编码。
func (r request) explain(c conversationCatalog, in assistance) (any, error) {
	text := strings.TrimSpace(in.Question)
	metrics, models := namesIn(text, c.Metrics), namesIn(text, c.Models)
	var target lineageTarget
	if len(metrics)+len(models) == 0 && followLineage.MatchString(text) {
		switch {
		case in.Model != "":
			models = []string{in.Model}
		case in.Previous != nil:
			metrics = in.Previous.Query.Metrics
		case len(in.History) > 0:
			previous := in.History[len(in.History)-1]
			metrics, models = namesIn(previous, c.Metrics), namesIn(previous, c.Models)
		}
	}
	switch {
	case len(metrics) == 1 && len(models) == 0 && in.Model == "":
		target = lineageTarget{Kind: "metric", Code: metrics[0]}
		if prev := in.Previous; prev != nil && slices.Contains(prev.Query.Metrics, target.Code) {
			if prev.Query.Versions == nil {
				return nil, invalid
			}
			target.Versions = prev.Query.Versions
		}
	case len(models) == 1 && len(metrics) == 0 && (in.Model == "" || in.Model == models[0]):
		target = lineageTarget{Kind: "model", Code: models[0]}
	default:
		return agent.Answer{Ask: "请指定一个可见的指标或模型。重名时只填编码，例如「编码 的血缘」。"}, nil
	}
	view, err := r.describe(c, target)
	if err != nil {
		return nil, err
	}
	r.audit.Subject, r.audit.Revision = view.Focus.Code, view.Focus.Revision
	return row{"lineage": view}, nil
}
