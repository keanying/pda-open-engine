/**
 * [INPUT]: 当前环境的引擎与 PDS 可见列。PDQ 区分用户附带的语句和本机 AI 上轮草稿。PDT 传入指标定义。
 * [OUTPUT]: PDQ 先检索再规划，追问重新编译来源。PDT 限定原表字段，只接受单项聚合。
 * [POS]: 业务层决定字段范围并编译草稿。模型无权执行 SQL，生成过程不查询数据行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

type assistance struct {
	Selected *lineageTarget `json:"selected,omitempty"`
	Previous *previousPlan  `json:"previous"`
	Chat     bool           `json:"chat"`
	History  []string       `json:"history"`
	Question string         `json:"question"`
	Current  string         `json:"current"`
	PriorSQL string         `json:"priorSQL,omitempty"`
	Model    string         `json:"model"`
}

func assistant(metric bool) action {
	return func(r request) (any, error) {
		if !r.user.HasFeature("query") || metric && !canEdit(r.user) {
			return nil, denied
		}
		engine := agent.From(r.Context(), r.stage)
		if r.Method == http.MethodGet {
			if !r.catalog.StarRocks {
				return agent.Status{}, nil
			}
			return engine.Status(), nil
		}
		var in assistance
		if err := r.decode(&in); err != nil {
			return nil, err
		}
		if !r.catalog.StarRocks || engine == nil {
			return nil, agent.ErrOffline
		}
		if metric && in.Chat || !in.Chat && (len(in.History) > 0 || in.Previous != nil || in.Selected != nil || in.PriorSQL != "") {
			return nil, invalid
		}
		if in.Chat {
			return r.planConversation(engine, in)
		}
		if metric && engine.Status().ToolCalling {
			return r.metricWithTools(engine, in)
		}
		return r.suggestSQL(engine, in, metric)
	}
}

func (r request) suggestSQL(engine *agent.Engine, in assistance, metric bool) (any, error) {
	task, err := r.sqlTask(in, metric)
	if err != nil {
		return nil, err
	}
	return r.suggestTask(engine, in, task)
}

func (r request) suggestTask(engine *agent.Engine, in assistance, task agent.Task) (any, error) {
	task, err := task.WithHistory(in.History)
	if err != nil {
		return nil, err
	}
	answer, err := engine.Suggest(r.Context(), task)
	if in.Chat && errors.Is(err, agent.ErrDraft) {
		return agent.Answer{Ask: "没能生成可用的只读查询。请补充授权模型名和要返回的字段。"}, nil
	}
	if err != nil {
		return nil, err
	}
	if answer.Draft != "" {
		// 只保留通过编译的那一条语句。注释及尾分隔符不带回编辑器。
		answer.Draft, err = execution.Statement(answer.Draft, true)
		if err != nil {
			return nil, agent.ErrDraft
		}
	}
	if in.Chat && answer.Draft != "" {
		// 从最终可执行的语句提取说明，避免把模型自述当成查询依据。
		plan, err := endpoint.CompileStatement(answer.Draft, r.endpointScope())
		if err != nil {
			return nil, agent.ErrDraft
		}
		var steps, fields []string
		if len(plan.Models) > 0 {
			steps = append(steps, "读取 "+strings.Join(plan.Models, "、"))
		}
		for _, field := range plan.Columns {
			fields = append(fields, field.Name)
		}
		steps = append(steps, "返回 "+strings.Join(fields, "、"))
		if len(plan.Order) > 0 {
			steps = append(steps, "按 "+strings.Join(plan.Order, "、")+" 排序")
		}
		if len(plan.Models) == 1 {
			in.Model = plan.Models[0]
		}
		return row{"draft": answer.Draft, "model": in.Model, "steps": steps}, nil
	}
	return answer, nil
}

// 对已有结果取前几名时仍需显示度量值，不能仅返回排名维度。
var rankSelection = regexp.MustCompile(`^(只看|只保留|只要|仅看|取).*(前|第|最[高低多少]的?)\s*[一二三四五六七八九十两0-9]+`)

func (r request) sqlTask(in assistance, metric bool) (agent.Task, error) {
	scope := r.endpointScope()
	if metric && in.Model == "" {
		return agent.Task{}, errors.New("请选择标签的来源模型")
	}
	if in.Model != "" {
		table, ok := scope.Models[in.Model]
		if !ok {
			return agent.Task{}, denied
		}
		scope.Models = map[string]endpoint.Model{in.Model: table}
	}
	if len(scope.Models) == 0 {
		return agent.Task{}, denied
	}
	var keep []endpoint.Field
	if in.PriorSQL != "" {
		in.Current = in.PriorSQL
	}
	if in.Current != "" {
		sql, err := execution.Statement(in.Current, true)
		if err != nil {
			return agent.Task{}, errors.New("请只附上一条只读 SQL，或取消附带当前语句")
		}
		plan, err := endpoint.CompileStatement(sql, scope)
		if errors.Is(err, endpoint.ErrScope) {
			return agent.Task{}, denied
		}
		if in.PriorSQL != "" {
			// 手动附带的语句允许纠错。追问只复用已通过编译的来源，避免同名字段串表。
			if err != nil || len(plan.Models) == 0 {
				return agent.Task{}, invalid
			}
			maps.DeleteFunc(scope.Models, func(code string, _ endpoint.Model) bool {
				return !slices.Contains(plan.Models, code)
			})
			if rankSelection.MatchString(strings.TrimSpace(in.Question)) {
				keep = plan.Columns
				text := "保留其余查询逻辑和 SELECT 不变，" + in.Question
				if agent.ValidateHistory([]string{text}) == nil {
					in.Question = text
				}
			}
		}
		in.Current = sql
	}
	models := make([]agent.SQLModel, 0, len(scope.Models))
	for _, code := range slices.Sorted(maps.Keys(scope.Models)) {
		models = append(models, agent.SQLModel{Code: code, Name: r.catalog.Models[code].Name, Fields: scope.Models[code].Fields})
	}
	check := func(sql string) error {
		plan, err := endpoint.CompileStatement(sql, scope)
		if err != nil {
			return err
		}
		if keep != nil && !slices.Equal(keep, plan.Columns) {
			return agent.ErrDraft
		}
		if metric && !metricShape(sql, in.Model) {
			return agent.ErrDraft
		}
		return nil
	}
	return agent.SQLTask(models, in.Question, in.Current, metric, check), nil
}

// 仅识别能无损转成标签结构的语句。完整语法、只读与字段权限已由 endpoint 编译器校验。
var tagSelect = regexp.MustCompile(`(?is)^select\s+((?:\w+\s*,\s*)*)(sum|count|avg|max|min)\s*\(\s*(distinct\s+)?\w+\s*\)(?:\s+(?:as\s+)?\w+)?\s+from\s+(\w+)(?:\s+where\s+(.+?))?(?:\s+group\s+by\s+(\w+(?:\s*,\s*\w+)*))?$`)
var tagPredicate = regexp.MustCompile(`(?is)^\w+\s*(?:>=|<=|!=|=|>|<)\s*(?:'(?:[^']|'')*'|-?\d+(?:\.\d+)?)(?:\s+and\s+|$)`)

func metricShape(raw, model string) bool {
	sql, err := execution.Statement(raw, true)
	if err != nil {
		return false
	}
	m := tagSelect.FindStringSubmatch(sql)
	if m == nil || m[4] != model || (m[3] != "" && !strings.EqualFold(m[2], "count")) {
		return false
	}
	group := strings.TrimSuffix(strings.TrimSpace(m[1]), ",")
	if strings.Join(strings.Fields(group), "") != strings.Join(strings.Fields(m[6]), "") {
		return false
	}
	for rest := strings.TrimSpace(m[5]); rest != ""; {
		term := tagPredicate.FindString(rest)
		if term == "" {
			return false
		}
		rest = rest[len(term):]
	}
	return true
}
