/**
 * [INPUT]: 工作区的已提交版本或本地校验草稿、目标、选中节点、计划及逻辑触发时间。
 * [OUTPUT]: 冻结节点、参数和范围。只把状态与任务名写入实例，不落盘脚本和参数值。
 * [POS]: 根据同一份依赖快照生成手动和周期执行计划。云端下发前检查全部节点的兼容性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

type runRequest struct {
	Target     string          `json:"target"`
	Mode       string          `json:"mode"`
	Revision   int             `json:"revision"`
	Selection  []string        `json:"selection"`
	ScheduleID string          `json:"scheduleId"`
	Draft      json.RawMessage `json:"draft"`
}

type node struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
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
type instance struct {
	zone      *time.Location
	ID        string           `json:"id"`
	Workspace string           `json:"project"`
	Target    string           `json:"target"`
	Name      string           `json:"name"`
	Revision  int              `json:"revision"`
	Mode      string           `json:"mode"`
	Status    string           `json:"status"`
	Start     int64            `json:"start"`
	End       int64            `json:"end,omitempty"`
	Planned   string           `json:"planned"`
	Schedule  string           `json:"schedule,omitempty"`
	Trigger   string           `json:"trigger"`
	Partial   bool             `json:"partial"`
	Draft     bool             `json:"draft"`
	Nodes     map[string]*node `json:"nodes"`
	Order     []string         `json:"order"`
	Log       []line           `json:"log"`
}
type step struct {
	sql      string
	issue    error
	readonly bool
	dates    string
}

type plan struct {
	instance
	steps  map[string]step
	policy schedule
}

func (v *instance) note(level, text string) {
	v.noteAt(level, text, time.Now())
}

func (v *instance) noteAt(level, text string, now time.Time) {
	if len(v.Log) >= 240 {
		v.Log = v.Log[1:]
	}
	if v.zone != nil {
		now = now.In(v.zone)
	}
	v.Log = append(v.Log, line{now.Format("15:04:05"), level, text})
}

var jarClass = regexp.MustCompile(`^[A-Za-z_$][\w$]*(\.[A-Za-z_$][\w$]*)*$`)
var jarFile = regexp.MustCompile(`(?i)\.jar([?#].*)?$`)

func prepare(t task, vars execution.Variables, cloud *execution.DLC) step {
	if cloud != nil {
		if t.Mode == "streaming" || t.Engine == "flink" || t.Type == "flink_jar" {
			return step{issue: errors.New("实时作业需发布到 Oceanus，当前未开启")}
		}
		if t.Type != "sql" || !(t.Engine == "sql" || t.Engine == "spark" && cloud.TaskType() == "SparkSQLTask" || t.Engine == "presto" && cloud.TaskType() == "SQLTask") {
			return step{issue: errors.New("任务类型与 DLC SQL 执行引擎不匹配")}
		}
	}
	switch t.Type {
	case "spark_jar", "flink_jar":
		if !jarFile.MatchString(strings.TrimSpace(t.Jar.URI)) || !jarClass.MatchString(strings.TrimSpace(t.Jar.MainClass)) {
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
		for _, raw := range strings.Split(t.Code, "\n") {
			body := strings.TrimSpace(raw)
			if body != "" && !strings.HasPrefix(body, "#") {
				return step{}
			}
		}
		return step{issue: errors.New("任务代码为空")}
	}
}

func (r *runner) build(p project, req runRequest, policy schedule, at time.Time, scheduled bool) (*plan, error) {
	data := p.Workspace
	draft := len(req.Draft) > 0 && string(req.Draft) != "null"
	if draft {
		if r.cloud != nil || policy.ID != "" {
			return nil, errors.New("调度和云端运行必须使用已提交的版本")
		}
		data = req.Draft
	}
	if _, err := validate(data); err != nil {
		return nil, err
	}
	var doc struct {
		Tasks []task
		Flows []graph
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	tasks := map[string]task{}
	var target graph
	var ids []string
	for _, t := range doc.Tasks {
		tasks[t.ID] = t
		if t.ID == req.Target {
			target.ID = t.ID
			target.Name = t.Name
			ids = []string{t.ID}
		}
	}
	for _, f := range doc.Flows {
		if f.ID == req.Target {
			target = f
			for _, n := range f.Nodes {
				ids = append(ids, n.TaskID)
			}
		}
	}
	if target.ID == "" {
		return nil, errors.New("运行目标不存在")
	}
	if len(ids) == 0 {
		return nil, errors.New("请先添加任务")
	}
	selected := map[string]bool{}
	for _, k := range req.Selection {
		selected[k] = true
	}
	if req.Selection != nil && (len(selected) == 0 || len(selected) != len(req.Selection) || policy.ID != "") {
		return nil, errors.New("局部运行需要不重复的选中任务，不能指定周期配置")
	}
	v := instance{zone: r.zone, ID: id(), Workspace: p.ID, Target: target.ID, Name: target.Name, Revision: p.Revision, Mode: r.mode, Status: "running", Start: time.Now().UnixMilli(), Planned: at.Format(time.RFC3339), Schedule: policy.ID, Trigger: "manual", Draft: draft, Nodes: map[string]*node{}}
	if scheduled {
		v.Trigger = "schedule"
	}
	result := &plan{steps: map[string]step{}, policy: policy}
	if _, err := execution.ResolveParameters(at, target.Parameters); err != nil {
		return nil, err
	}
	for _, key := range ids {
		if req.Selection != nil && !selected[key] {
			continue
		}
		t := tasks[key]
		v.Nodes[key] = &node{ID: key, Name: t.Name, Status: "waiting", Parents: []string{}}
		v.Order = append(v.Order, key)
		vars, err := execution.ResolveParameters(at, target.Parameters, t.Parameters)
		if err != nil {
			result.steps[key] = step{issue: err}
		} else {
			job := prepare(t, vars, r.cloud)
			job.dates = vars.Dates()
			result.steps[key] = job
		}
	}
	if req.Selection != nil && len(v.Order) != len(selected) {
		return nil, errors.New("选中任务不属于当前工作流")
	}
	v.Partial = len(v.Order) != len(ids)
	for _, edge := range target.Edges {
		if n := v.Nodes[edge[1]]; n != nil && v.Nodes[edge[0]] != nil {
			n.Parents = append(n.Parents, edge[0])
		}
	}
	if r.cloud != nil {
		for _, key := range v.Order {
			if err := result.steps[key].issue; err != nil {
				return nil, fmt.Errorf("%s · %w", v.Nodes[key].Name, err)
			}
		}
		v.note("INFO", "DLC · 已冻结提交版本")
	} else {
		v.note("INFO", "本地校验 · 仅编排和检查参数、代码及依赖，不执行脚本")
	}
	v.note("INFO", fmt.Sprintf("逻辑时间 %s · %d 个任务", v.Planned, len(v.Order)))
	result.instance = v
	return result, nil
}

// 所有父节点成功才下发。只要一个前置失败即可跳过，不阻断其他分支。
func (v *instance) readiness(n *node) (ready, blocked bool) {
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
