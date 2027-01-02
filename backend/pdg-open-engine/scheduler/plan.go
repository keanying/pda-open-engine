/**
 * [INPUT]: 工作区和运维版本、重跑来源、写入确认、补数时间范围、本地校验草稿、目标、选中节点、计划、逻辑触发时间、手动发起人及新建任务配置。
 * [OUTPUT]: 实例标注所属环境、逻辑时区、排队状态、重跑来源和历史标记。选区请求始终标记为局部运行。按选区展开子工作流和任务。记录空节点的跳过原因，仅对实际试跑任务检查新增开关或已提交属性。按有效依赖派发。保留运行人、任务类型、子流程名和逐节点日志。不落盘脚本和参数值。
 * [POS]: 根据同一份依赖快照生成手动和周期执行计划。云端下发前检查全部节点的兼容性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

// Initiator 只保存触发时的账号和姓名。运行接口从会话注入，不接受客户端指定。
type Initiator struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Request struct {
	ConfirmWrites bool            `json:"confirmWrites,omitempty"`
	Initiator     Initiator       `json:"-"`
	Target        string          `json:"target"`
	Mode          string          `json:"mode"`
	Revision      int             `json:"revision"`
	OpsRevision   *int            `json:"opsRevision,omitempty"`
	RerunOf       string          `json:"rerunOf,omitempty"`
	Backfill      *Window         `json:"backfill,omitempty"`
	Selection     []string        `json:"selection"`
	ScheduleID    string          `json:"scheduleId"`
	Draft         json.RawMessage `json:"draft"`
}

func (in Request) HasDraft() bool { return len(in.Draft) > 0 && string(in.Draft) != "null" }

type node struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type,omitempty"`
	Engine    string   `json:"engine,omitempty"`
	Log       []line   `json:"log,omitempty"`
	Parents   []string `json:"parents"`
	Status    string   `json:"status"`
	Start     int64    `json:"start,omitempty"`
	End       int64    `json:"end,omitempty"`
	Attempt   int      `json:"attempt,omitempty"`
	Error     string   `json:"error,omitempty"`
	TaskID    string   `json:"taskId,omitempty"`
	RequestID string   `json:"requestId,omitempty"`
	BatchID   string   `json:"batchId,omitempty"`
}
type line struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Text  string `json:"text"`
}
type Instance struct {
	Environment string `json:"environment,omitempty"`
	zone        *time.Location
	ID          string              `json:"id"`
	Workspace   string              `json:"project"`
	Target      string              `json:"target"`
	Name        string              `json:"name"`
	Revision    int                 `json:"revision"`
	OpsRevision int                 `json:"opsRevision"`
	Mode        string              `json:"mode"`
	Status      string              `json:"status"`
	Start       int64               `json:"start"`
	End         int64               `json:"end,omitempty"`
	Planned     string              `json:"planned"`
	Schedule    string              `json:"schedule,omitempty"`
	Timezone    string              `json:"timezone,omitempty"`
	RerunOf     string              `json:"rerunOf,omitempty"`
	Historical  bool                `json:"historical,omitempty"`
	Queued      bool                `json:"queued,omitempty"`
	Trigger     string              `json:"trigger"`
	Initiator   *Initiator          `json:"initiator,omitempty"`
	Partial     bool                `json:"partial"`
	Draft       bool                `json:"draft"`
	Nodes       map[string]*node    `json:"nodes"`
	Kind        string              `json:"kind,omitempty"`
	FlowNames   map[string]string   `json:"flowNames,omitempty"`
	Subflows    map[string][]string `json:"subflows,omitempty"`
	Ignored     map[string]string   `json:"ignored,omitempty"`
	Order       []string            `json:"order"`
	Log         []line              `json:"log"`
}
type step struct {
	sql      string
	issue    error
	readonly bool
	dates    string
}

type plan struct {
	Instance
	steps  map[string]step
	policy domain.Schedule
}

func (v *Instance) note(level, text string) {
	v.noteAt(level, text, time.Now())
}

func (v *Instance) logLine(level, text string, now time.Time) line {
	if v.zone != nil {
		now = now.In(v.zone)
	}
	return line{now.Format("15:04:05"), level, text}
}

func appendLine(lines []line, item line, limit int) []line {
	if len(lines) >= limit {
		lines = lines[len(lines)-limit+1:]
	}
	return append(lines, item)
}

func (v *Instance) noteAt(level, text string, now time.Time) {
	v.Log = appendLine(v.Log, v.logLine(level, text, now), 240)
}

// 节点单独保留日志。并行节点的输出不能挤掉已结束任务的记录。
func (v *Instance) nodeNote(n *node, level, text string) {
	item := v.logLine(level, text, time.Now())
	n.Log = appendLine(n.Log, item, 120)
	item.Text = n.Name + " · " + text
	v.Log = appendLine(v.Log, item, 240)
}

func prepare(t domain.Task, vars execution.Variables, cloud *execution.DLC) step {
	if cloud != nil {
		if t.Mode == "streaming" || t.Engine == "flink" || t.Type == "flink_jar" {
			return step{issue: errors.New("实时作业请从 Oceanus 入口发布")}
		}
		if t.Type != "sql" || !(t.Engine == "sql" || t.Engine == "spark" && cloud.TaskType() == "SparkSQLTask" || t.Engine == "presto" && cloud.TaskType() == "SQLTask") {
			return step{issue: errors.New("任务类型与 DLC SQL 执行引擎不匹配")}
		}
	}
	switch t.Type {
	case "spark_jar", "flink_jar":
		if !domain.JarFile.MatchString(strings.TrimSpace(t.Jar.URI)) || !domain.JarClass.MatchString(strings.TrimSpace(t.Jar.MainClass)) {
			return step{issue: errors.New("请检查 JAR 地址与入口类")}
		}
		return step{}
	case "sql":
		raw, err := execution.Statement(t.Code, false)
		if err != nil {
			return step{issue: err}
		}
		sql, err := vars.BindSQL(raw)
		if err != nil {
			return step{issue: err}
		}
		if cloud != nil && strings.ContainsAny(sql, ";\\") {
			return step{issue: errors.New("DLC 仅接受不含分号或反斜线的单条 SQL")}
		}
		_, err = execution.Statement(sql, true)
		return step{sql: sql, readonly: err == nil}
	default:
		// 未填写正文的任务已在依赖展开时排除。
		return step{}
	}
}

// 选区只接受当前画布的节点，子工作流作为整体参与执行。
func selectedNodes(chain domain.Expansion, selection []string) (map[string]bool, error) {
	if selection == nil {
		return nil, nil
	}
	available := map[string]bool{}
	for _, n := range chain.Target.Nodes {
		available[n.ID()] = true
	}
	selected := map[string]bool{}
	for _, id := range selection {
		if !available[id] || selected[id] {
			return nil, errors.New("选区含重复节点或节点不属于当前工作流")
		}
		selected[id] = true
	}
	if len(selected) == 0 {
		return nil, errors.New("局部运行至少需要一个节点")
	}
	queue := append([]string(nil), selection...)
	for i := 0; i < len(queue); i++ {
		for _, child := range chain.Subflows[queue[i]] {
			if !selected[child] {
				selected[child] = true
				queue = append(queue, child)
			}
		}
	}
	return selected, nil
}

func (r *Runner) Build(p domain.Project, req Request, policy domain.Schedule, at time.Time, scheduled bool) (*plan, error) {
	data := p.Workspace
	draft := req.HasDraft()
	if draft {
		if r.Cloud != nil || policy.ID != "" {
			return nil, errors.New("调度和云端运行必须使用已提交的版本")
		}
		data = req.Draft
	}
	network, err := domain.RunNetwork(data, req.Target)
	if err != nil {
		return nil, err
	}
	chain, err := network.Expand(req.Target)
	if err != nil {
		return nil, err
	}
	tasks, target, ids := network.Tasks, chain.Target, chain.IDs
	if req.Selection != nil && (r.Cloud != nil || chain.External || policy.ID != "" || scheduled) {
		return nil, errors.New("云端、周期调度或跨对象依赖请执行完整计划")
	}
	selected, err := selectedNodes(chain, req.Selection)
	if err != nil {
		return nil, err
	}
	parents, err := chain.RunnableParents(selected)
	if err != nil {
		return nil, err
	}
	v := Instance{
		zone: r.Zone, Environment: r.stage, ID: domain.NewID(), Workspace: p.ID, Target: target.ID, Name: target.Name,
		Revision: p.Revision, OpsRevision: p.OpsRevision, Mode: r.Mode, Status: "running", Start: time.Now().UnixMilli(),
		Planned: at.Format(time.RFC3339), Timezone: at.Location().String(), Schedule: policy.ID, Trigger: "manual", Draft: draft, Partial: selected != nil,
		Nodes: map[string]*node{}, Order: []string{}, Ignored: map[string]string{}, Subflows: map[string][]string{},
	}
	v.Kind = "workflow"
	if _, ok := tasks[target.ID]; ok {
		v.Kind = "task"
	}
	v.FlowNames = map[string]string{}
	for id, members := range chain.Subflows {
		if selected == nil || selected[id] {
			v.Subflows[id] = members
			v.FlowNames[id] = network.FlowName(id)
		}
	}
	if scheduled {
		v.Trigger = "schedule"
	} else if user := req.Initiator; user.ID != "" {
		// 只保留身份副本，避免运行期间通过请求指针持有整个草稿。
		v.Initiator = &user
	}
	result := &plan{steps: map[string]step{}, policy: policy}
	for _, key := range ids {
		if selected != nil && !selected[key] {
			continue
		}
		if reason := chain.Empty[key]; reason != "" {
			v.Ignored[key] = reason
			v.note("INFO", reason+"，已跳过")
			continue
		}
		t := tasks[key]
		v.Nodes[key] = &node{ID: key, Name: t.Name, Type: t.Type, Engine: t.Engine, Status: "waiting", Parents: append([]string{}, parents[key]...)}
		v.Order = append(v.Order, key)
		vars, err := execution.ResolveParameters(at, chain.Params[key], t.Parameters)
		if err != nil {
			result.steps[key] = step{issue: err}
		} else {
			job := prepare(t, vars, r.Cloud)
			job.dates = vars.Dates()
			result.steps[key] = job
		}
	}
	if len(v.Order) == 0 {
		v.finishWaiting("skipped", "没有可运行的内容，本次已跳过，未派发任务")
		result.Instance = v
		return result, nil
	}
	if draft && r.store != nil {
		allowed, err := repository.ReadTaskPolicy(r.store.DB)
		if err != nil {
			return nil, errors.New("无法核对新建任务配置，请重试")
		}
		runnable := make([]domain.Task, 0, len(v.Order))
		for _, id := range v.Order {
			runnable = append(runnable, tasks[id])
		}
		if err := allowed.CheckTasks(p.Workspace, runnable); err != nil {
			return nil, err
		}
	}
	if _, err := execution.ResolveParameters(at, target.Parameters); err != nil {
		return nil, err
	}
	if r.Cloud != nil {
		for _, key := range v.Order {
			if err := result.steps[key].issue; err != nil {
				return nil, fmt.Errorf("%s · %w", v.Nodes[key].Name, err)
			}
		}
		v.note("INFO", "DLC · 已冻结提交版本")
	} else {
		v.note("INFO", "本地校验 · 仅编排和检查参数、代码及依赖，不执行脚本")
	}
	v.note("INFO", fmt.Sprintf("逻辑时间 %s · %d 个任务 · 已跳过 %d 个空节点", v.Planned, len(v.Order), len(v.Ignored)))
	result.Instance = v
	return result, nil
}

// 所有父节点成功才下发。只要一个前置失败即可跳过，不阻断其他分支。
func (v *Instance) readiness(n *node) (ready, blocked bool) {
	ready = true
	for _, id := range n.Parents {
		switch v.Nodes[id].Status {
		case "success":
		case "waiting", "running":
			ready = false
		default:
			return false, true
		}
	}
	return ready, false
}
