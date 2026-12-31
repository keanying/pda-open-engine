/**
 * [INPUT]: 前端提交的目录、任务、工作流、运维及查询快照。任务类型取自任务配置目录。
 * [OUTPUT]: 限制开发目录五层，按创建环境核对基线重名。校验参数、分组、调度和依赖图。校验新增任务配置。按画布位置区分引用缺失和重复。
 * [POS]: 在替换已提交的工作区前校验，不解析或执行脚本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/execution"
)

func EmptyWorkspace(name string) json.RawMessage {
	folders := []map[string]string{{"id": "root", "name": name}}
	data, _ := json.Marshal(map[string]any{"folders": folders, "tasks": []any{}, "flows": []any{}})
	return data
}

// 任务和工作流共用工作区标识空间，连线与分组沿用对象标识。
type FlowNode struct {
	TaskID string  `json:"taskId,omitempty"`
	FlowID string  `json:"flowId,omitempty"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

func (n FlowNode) ID() string {
	if n.FlowID != "" {
		return n.FlowID
	}
	return n.TaskID
}

type Graph struct {
	DependsOn          []string
	Parameters         []execution.Parameter
	ID, Name, FolderID string
	Nodes              []FlowNode
	Edges              [][]string
	Groups             []struct {
		ID, Parent, Name string
		IDs              []string
	}
}

type Folder struct{ ID, Name, ParentID string }

// root 是兼容存储的挂载点。用户创建的一级目录从它的子级开始计算。
const maxFolderDepth = 5

type Task struct {
	DependsOn                                    []string
	ID, Name, FolderID, Type, Mode, Code, Engine string
	Jar                                          struct{ URI, MainClass, Args string }
	Parameters                                   []execution.Parameter
}

func Directories(folders []Folder, root string) (map[string]string, error) {
	parents := map[string]string{}
	for _, f := range folders {
		if _, dup := parents[f.ID]; dup || f.ID == "" || strings.TrimSpace(f.Name) == "" {
			return nil, errors.New("目录为空或标识重复")
		}
		if (f.ID == root) != (f.ParentID == "") {
			return nil, errors.New("根目录无效")
		}
		parents[f.ID] = f.ParentID
	}
	if len(parents) == 0 || !ValidTree(parents) {
		return nil, errors.New("目录父级无效或出现循环")
	}
	if root == "root" {
		for id := range parents {
			for depth := 0; id != root; depth++ {
				if depth >= maxFolderDepth {
					return nil, errors.New("开发目录最多支持 5 层")
				}
				id = parents[id]
			}
		}
	}
	return parents, nil
}

type workspaceData struct {
	Folders []Folder
	Tasks   []Task
	Flows   []Graph
}

func readWorkspace(data []byte) (workspaceData, error) {
	var d workspaceData
	if json.Unmarshal(data, &d) != nil || len(d.Folders) == 0 || d.Tasks == nil || d.Flows == nil {
		return d, errors.New("工作区结构不完整")
	}
	return d, nil
}

func Validate(data []byte) ([2]int, error) {
	d, err := readWorkspace(data)
	if err != nil {
		return [2]int{}, err
	}
	return d.validate()
}

func ValidateSubmission(data, previous []byte, policy TaskPolicy) ([2]int, error) {
	d, err := readWorkspace(data)
	if err != nil {
		return [2]int{}, err
	}
	counts, err := d.validate()
	if err != nil {
		return counts, err
	}
	return counts, policy.CheckTasks(previous, d.Tasks)
}

func (d workspaceData) validate() ([2]int, error) {
	var empty [2]int
	parents, err := Directories(d.Folders, "root")
	if err != nil {
		return empty, err
	}
	tasks := map[string]bool{}
	for _, t := range d.Tasks {
		if _, ok := parents[t.FolderID]; !ok || t.ID == "" || tasks[t.ID] || strings.TrimSpace(t.Name) == "" {
			return empty, errors.New("任务标识、名称或目录无效")
		}
		if !execution.ValidNames(t.Parameters) {
			return empty, fmt.Errorf("%s：参数名无效或重复", t.Name)
		}
		if !slices.Contains(taskTypes, t.Type) {
			return empty, errors.New("未知任务类型")
		}
		tasks[t.ID] = true
	}
	flows := map[string]bool{}
	for _, f := range d.Flows {
		if _, ok := parents[f.FolderID]; !ok || f.ID == "" || flows[f.ID] || tasks[f.ID] || strings.TrimSpace(f.Name) == "" {
			return empty, errors.New("工作流标识、名称或目录无效")
		}
		if f.Nodes == nil || f.Edges == nil || f.Groups == nil || !execution.ValidNames(f.Parameters) {
			return empty, fmt.Errorf("%s：工作流内容不完整或参数名无效", f.Name)
		}
		flows[f.ID] = true
		if err := f.Check(tasks); err != nil {
			return empty, fmt.Errorf("%s：%w", f.Name, err)
		}
	}
	if err := NewNetwork(d.Tasks, d.Flows).validate(); err != nil {
		return empty, err
	}
	return [2]int{len(tasks), len(flows)}, nil
}

func ValidTree(parents map[string]string) bool {
	done := map[string]bool{"": true}
	for id := range parents {
		path := map[string]bool{}
		for !done[id] {
			next, exists := parents[id]
			if !exists || path[id] {
				return false
			}
			path[id] = true
			id = next
		}
		for k := range path {
			done[k] = true
		}
	}
	return true
}

func (f Graph) Check(tasks map[string]bool) error {
	deg := map[string]int{}
	positions := make(map[string]int, len(f.Nodes))
	for i, n := range f.Nodes {
		if (n.TaskID == "") == (n.FlowID == "") {
			return fmt.Errorf("第 %d 个节点必须且只能引用一个任务或子工作流，请点击自检", i+1)
		}
		if n.FlowID == f.ID && n.FlowID != "" {
			return errors.New("工作流不能引用自身")
		}
		id := n.ID()
		if n.TaskID != "" && !tasks[id] {
			return fmt.Errorf("第 %d 个节点引用的任务「%s」不存在，请点击自检", i+1, id)
		}
		if first := positions[id]; first > 0 {
			return fmt.Errorf("第 %d、%d 个节点重复引用「%s」，请点击自检", first, i+1, id)
		}
		positions[id] = i + 1
		deg[id] = 0
	}
	adj := map[string][]string{}
	seen := map[[2]string]bool{}
	for _, e := range f.Edges {
		if len(e) != 2 {
			return errors.New("连线需要两个端点")
		}
		key := [2]string{e[0], e[1]}
		_, a := deg[e[0]]
		_, b := deg[e[1]]
		if !a || !b {
			return fmt.Errorf("连线「%s → %s」缺少节点，请点击自检", e[0], e[1])
		}
		if seen[key] {
			return fmt.Errorf("连线「%s → %s」重复，请点击自检", e[0], e[1])
		}
		seen[key] = true
		deg[e[1]]++
		adj[e[0]] = append(adj[e[0]], e[1])
	}
	var q []string
	for id, d := range deg {
		if d == 0 {
			q = append(q, id)
		}
	}
	for i := 0; i < len(q); i++ {
		for _, b := range adj[q[i]] {
			deg[b]--
			if deg[b] == 0 {
				q = append(q, b)
			}
		}
	}
	if len(q) != len(deg) {
		return errors.New("存在循环依赖")
	}
	parents := map[string]string{}
	for _, g := range f.Groups {
		if _, dup := parents[g.ID]; dup || g.ID == "" || len(g.IDs) == 0 || strings.TrimSpace(g.Name) == "" {
			return errors.New("分组标识无效")
		}
		parents[g.ID] = g.Parent
		members := map[string]bool{}
		for _, k := range g.IDs {
			if members[k] {
				return fmt.Errorf("分组「%s」重复包含节点「%s」，请点击自检", g.Name, k)
			}
			members[k] = true
			if _, ok := deg[k]; !ok {
				return fmt.Errorf("分组「%s」中的节点「%s」不存在，请点击自检", g.Name, k)
			}
		}
	}
	if !ValidTree(parents) {
		return errors.New("分组嵌套无效")
	}
	return nil
}

var clockTime = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// 校验调度和基线的目标。运行历史允许保留已被删除的任务。
func ValidateOperations(data, workspace []byte) error {
	type row struct {
		ID, Name, Target, Cron, Cycle, Time, OriginStage string
		Lead                                             int
		Events                                           []string
	}
	var ops struct{ Schedules, Instances, Baselines []row }
	if json.Unmarshal(data, &ops) != nil || ops.Schedules == nil || ops.Instances == nil || ops.Baselines == nil {
		return errors.New("运维内容不完整")
	}
	for _, list := range [][]row{ops.Schedules, ops.Instances, ops.Baselines} {
		ids := map[string]bool{}
		for _, r := range list {
			if r.ID == "" || ids[r.ID] || strings.TrimSpace(r.Name) == "" {
				return errors.New("运维记录名称为空或标识重复")
			}
			ids[r.ID] = true
		}
	}
	if len(ops.Schedules) == 0 && len(ops.Baselines) == 0 {
		return nil
	}
	var doc struct {
		Tasks []Task
		Flows []Graph
	}
	if json.Unmarshal(workspace, &doc) != nil {
		return errors.New("工作区内容无效")
	}
	network := NewNetwork(doc.Tasks, doc.Flows)
	available := map[string]bool{}
	for id := range network.Tasks {
		available[id] = true
	}
	for id := range network.flows {
		available[id] = true
	}
	names := map[[2]string]bool{}
	for _, b := range ops.Baselines {
		name := strings.TrimSpace(b.Name)
		key := [2]string{b.OriginStage, name}
		if names[key] || !clockTime.MatchString(b.Time) {
			return errors.New("基线名称重复或保障时间无效")
		}
		names[key] = true
		// 旧版仅记录名称和时间。保留这些基线，待用户补充保障对象。
		if b.Target == "" && b.Events == nil {
			continue
		}
		if _, ok := available[b.Target]; !ok {
			return fmt.Errorf("基线「%s」需要已提交的保障对象", name)
		}
		for _, event := range b.Events {
			switch event {
			case "warning":
				if b.Lead < 1 || b.Lead > 1440 {
					return errors.New("提前预警时间应为 1 至 1440 分钟")
				}
			case "late", "failed":
			default:
				return errors.New("不支持的基线告警规则")
			}
		}
	}
	schedules, err := ReadSchedules(data)
	if err != nil {
		return err
	}
	for _, s := range schedules {
		chain, err := network.Expand(s.Target)
		if err != nil || !available[s.Target] || chain.streaming {
			return fmt.Errorf("请先调整周期任务「%s」的调度对象", s.Name)
		}
		if _, err := s.Parse(); err != nil {
			return fmt.Errorf("调度「%s」%w", s.Name, err)
		}
	}
	return nil
}

func ValidateQueries(data []byte) error {
	var q struct {
		Folders        []Folder
		Tasks, History []Task
	}
	if json.Unmarshal(data, &q) != nil || q.Tasks == nil || q.History == nil {
		return errors.New("查询内容不完整")
	}
	parents, err := Directories(q.Folders, "qroot")
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, t := range q.Tasks {
		if _, ok := parents[t.FolderID]; !ok || t.ID == "" || seen[t.ID] || strings.TrimSpace(t.Name) == "" || t.Type != "sql" || !execution.ValidNames(t.Parameters) {
			return errors.New("查询文件标识、目录或参数无效")
		}
		seen[t.ID] = true
	}
	return nil
}

var JarClass = regexp.MustCompile(`^[A-Za-z_$][\w$]*(\.[A-Za-z_$][\w$]*)*$`)
var JarFile = regexp.MustCompile(`(?i)\.jar([?#].*)?$`)
