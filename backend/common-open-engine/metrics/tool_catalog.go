/**
 * [INPUT]: 本次请求的环境和授权快照、PDQ 可见目录、PDT 血缘与 PDD 线上版本。
 * [OUTPUT]: catalogTools 为公共 Agent 的五个目录工具返回有限的命中摘要。按当前账号复核授权。
 * [POS]: 只读取元数据。业务层保留权限、版本、口径与实时检索结果。模型不能传入账号或环境。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
)

type catalogTools struct {
	r      request
	c      conversationCatalog
	in     assistance
	intent []string
	detail any
}

func (r request) checkToolAccess(ctx context.Context) error {
	if r.lookup == nil {
		return unavailable
	}
	active, err := r.lookup(ctx, r.stage, r.user.ID)
	if err != nil || active.ID != r.user.ID || active.Revision != r.user.Revision || active.Scope != r.user.Scope || !active.HasFeature("query") {
		return denied
	}
	return nil
}

func (t *catalogTools) lookup(ctx context.Context, tool, keyword string) (agent.Finding, error) {
	r := t.r
	r.Request = r.WithContext(ctx)
	if err := r.checkToolAccess(ctx); err != nil {
		return agent.Finding{}, err
	}
	match := newMatches(t.in.Question, keyword, len(t.intent) > 0)

	switch tool {
	case agent.SearchModels, agent.ListFields:
		for code, name := range t.c.Models {
			if t.in.Model != "" && t.in.Model != code {
				continue
			}
			hit := agent.Hit{Kind: "model", Code: code, Name: name}
			if tool == agent.ListFields {
				hit.Fields = t.c.fields[code]
			}
			if t.in.Model != "" {
				match.hits = append(match.hits, rankedHit{hit, 1000})
			} else {
				match.add(hit, t.c.fields[code]...)
			}
		}
	case agent.SearchMetrics:
		for code, name := range t.c.Metrics {
			match.add(agent.Hit{Kind: "metric", Code: code, Name: name, Revision: t.c.versions[code]})
		}
	case agent.GetLineage:
		var view lineageView
		if slices.Contains(t.intent, agent.GetLineage) {
			// 明确问口径时，按用户原话和原版本定位。禁止模型把重名指标替换成相似名称。
			detail, err := r.explain(t.c, t.in)
			if err != nil {
				return agent.Finding{}, err
			}
			t.detail = detail
			if item, ok := detail.(row); ok {
				view, _ = item["lineage"].(lineageView)
			}
		} else {
			target := lineageTarget{}
			if code := catalogCode(keyword, t.c.Metrics); code != "" {
				target = lineageTarget{Kind: "metric", Code: code}
			} else if code := catalogCode(keyword, t.c.Models); code != "" {
				target = lineageTarget{Kind: "model", Code: code}
			}
			if target.Code != "" {
				var err error
				view, err = r.describe(t.c, target)
				if err != nil {
					return agent.Finding{}, err
				}
			}
		}
		if view.Focus.Code == "" {
			return agent.Finding{}, nil
		}
		return lineageFinding(view), nil
	case agent.SearchAPIs:
		if !r.user.HasModule("PDD") {
			return agent.Finding{}, denied
		}
		if err := t.apis(r, &match); err != nil {
			return agent.Finding{}, err
		}
	default:
		return agent.Finding{}, agent.ErrTools
	}
	return match.result(), nil
}

// 普通接口只看上线版本。即使是所有者，也必须重新通过该版本的模型、列和标签授权。
func (t *catalogTools) apis(r request, match *assetMatches) error {
	index := ontologyIndex{concepts: t.c.concepts, chains: t.c.revisions}
	items, err := r.publications("service", index, "")
	if err != nil {
		return err
	}
	for _, item := range items {
		q, allowed := item["query"].(Query)
		if !allowed || item["disabled"] == true || item["stale"] == true {
			continue
		}
		hit := agent.Hit{Kind: "service", Code: item["code"].(string), Name: item["name"].(string), Method: item["method"].(string), Revision: item["revision"].(int64)}
		var aliases []string
		for _, code := range q.Metrics {
			aliases = append(aliases, code, t.c.Metrics[code])
		}
		match.add(hit, aliases...)
	}
	entries, err := r.list(r.Context(), endpointKind, "")
	if err != nil {
		return err
	}
	for _, a := range entries {
		state, err := parseEndpoint(a)
		if err != nil {
			return err
		}
		if !state.online() {
			continue
		}
		if _, err := r.prepareEndpoint(state.Live, false, false); err != nil {
			if errors.Is(err, unavailable) {
				return err
			}
			continue
		}
		spec := state.Live.Spec
		aliases := []string{spec.Path}
		for _, code := range spec.Source.Tags {
			aliases = append(aliases, code, t.c.Metrics[code])
		}
		for _, code := range spec.Source.Models {
			aliases = append(aliases, code, t.c.Models[code])
		}
		match.add(agent.Hit{Kind: "endpoint", Code: a.Code, Name: spec.Name, Method: spec.Method, Revision: state.Version}, aliases...)
	}
	return nil
}

func lineageFinding(view lineageView) agent.Finding {
	focus := view.Focus
	hit := agent.Hit{Kind: focus.Kind, Code: focus.Code, Name: focus.Name, Revision: focus.Revision}
	more := false
	keys := func(nodes []lineageNode) []string {
		var out []string
		for _, node := range nodes {
			if len(out) == agent.MaxHits {
				more = true
				break
			}
			key := node.Code
			if node.Field != "" {
				key += "." + node.Field
			}
			out = append(out, key)
		}
		return out
	}
	hit.Upstream = keys(view.Upstream)
	hit.Downstream = keys(view.Downstream)
	return agent.Finding{Items: []agent.Hit{hit}, More: more}
}

type rankedHit struct {
	agent.Hit
	score int
}

// 纯列举不采用推理生成的关键词。只删除目录用语，保留实际名称。
const directoryPhrase = `(?i)请|帮我|给我|我想知道|我想看|我|所有|全部|当前|有权限|有权|权限|可用|可见|可访问|可查询|可以用|可以查|可以访问|可查|能查|能用|能看到|可查看|已授权|授权|已经发布|已发布|已上线|已有|有哪些|哪些|有什么|哪几(?:个|张)|有啥|的|查询|查看|看看|列出|列一下|搜索|检索|查一查|查一下|查找|数据模型|模型|表结构|标签|指标|表|字段|列名|列|接口|\bapis?\b|目录|列表|相关|有关|以及|和|及|[、，,？?。！! ]`

var (
	directoryOnly = regexp.MustCompile(`^(?:` + directoryPhrase + `)+$`)
	lookupPhrases = regexp.MustCompile(directoryPhrase)
)

type assetMatches struct {
	question, keyword string
	terms             []string
	identifiers       bool
	hits              []rankedHit
}

func newMatches(question, keyword string, directory bool) assetMatches {
	q := strings.ToLower(strings.TrimSpace(question))
	terms := resourceWords.FindAllString(apiWords.ReplaceAllString(q, " "), -1)
	word := strings.ToLower(strings.TrimSpace(keyword))
	if directory {
		term := lookupPhrases.ReplaceAllString(q, "")
		if term == "" || word == "" || !strings.Contains(q, word) || lookupPhrases.ReplaceAllString(word, "") == "" {
			word = term
		}
	}
	return assetMatches{question: q, keyword: word, terms: terms, identifiers: directory && len(terms) > 0}
}

// 编码按完整词匹配，不能用 unknown_ticket 找到 ticket。中文短语保留宽松匹配。
// 例：售票记录数可命中门票售票明细。没有直接匹配时才考虑这种候选。
func (m *assetMatches) add(hit agent.Hit, aliases ...string) {
	word := m.keyword
	score := 0
	if !m.identifiers && (word == "" || directoryOnly.MatchString(word)) {
		score = 1
	}
	for i, name := range append([]string{hit.Code, hit.Name}, aliases...) {
		value := strings.ToLower(name)
		if value == "" {
			continue
		}
		exact := slices.Contains(m.terms, value)
		switch {
		case i < 2 && (exact || i == 1 && hit.Name != hit.Code && strings.Contains(m.question, value) && !resourceWords.MatchString(value)):
			score = max(score, 1000+len(value))
		case exact:
			score = max(score, 800)
		case m.identifiers:
			continue
		case word == value:
			score = max(score, 800)
		case word != "" && (strings.Contains(value, word) || !resourceWords.MatchString(value) && strings.Contains(word, value)):
			score = max(score, 600)
		case i < 2 && word != "" && !resourceWords.MatchString(word) && hit.Kind != "service" && hit.Kind != "endpoint":
			runes := []rune(word)
			for j := 1; j < len(runes); j++ {
				if runes[j-1] > 127 && runes[j] > 127 && strings.Contains(value, string(runes[j-1:j+1])) {
					score = max(score, 100)
					break
				}
			}
		}
	}
	if score > 0 {
		m.hits = append(m.hits, rankedHit{hit, score})
	}
}

func (m *assetMatches) result() agent.Finding {
	slices.SortFunc(m.hits, func(a, b rankedHit) int {
		if a.score != b.score {
			return b.score - a.score
		}
		if a.Kind != b.Kind {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.Code, b.Code)
	})
	result := agent.Finding{}
	const maxColumns = 24
	for _, entry := range m.hits {
		best := m.hits[0].score
		if best >= 1000 && entry.score < 1000 || best >= 600 && entry.score < 600 {
			break
		}
		if len(result.Items) == agent.MaxHits {
			result.More = true
			break
		}
		hit := entry.Hit
		if len(hit.Fields) > maxColumns {
			hit.Fields = hit.Fields[:maxColumns]
			result.More = true
		}
		result.Items = append(result.Items, hit)
	}
	return result
}
