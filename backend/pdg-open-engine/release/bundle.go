/**
 * [INPUT]: domain 提供工作区校验和索引。源版本、目标版本、工作流及任务选择。
 * [OUTPUT]: 按范围收集成员、目录、调度和基线。工作流和任务保留完整参数。生成合并结果与变更清单。基线摘要标明创建环境。补验旧单时比对原包。
 * [POS]: 预览和提交共用打包逻辑。任务被排除时复用目标已有版本，禁止悬空引用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

type Selection struct {
	Source            string   `json:"source"`
	Target            string   `json:"target"`
	Revision          int      `json:"revision"`
	OpsRevision       *int     `json:"opsRevision,omitempty"`
	TargetOpsRevision *int     `json:"targetOpsRevision,omitempty"`
	TargetRevision    *int     `json:"targetRevision,omitempty"`
	Flows             []string `json:"flows"`
	Tasks             []string `json:"tasks"`
	Exclude           []string `json:"exclude"`
	Reason            string   `json:"reason"`
}

type Item struct {
	Binding     string          `json:"binding,omitempty"`
	OriginStage string          `json:"originStage,omitempty"`
	JarDigest   string          `json:"jarDigest,omitempty"`
	Kind        string          `json:"kind"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Table       string          `json:"table,omitempty"`
	Status      string          `json:"status"`
	Before      json.RawMessage `json:"before,omitempty"`
	After       json.RawMessage `json:"after,omitempty"`
}

type Manifest struct {
	OpsRevision       int           `json:"opsRevision"`
	TargetOpsRevision int           `json:"targetOpsRevision"`
	Verification      *Verification `json:"verification,omitempty"`
	Items             []Item        `json:"items"`
	Changed           int           `json:"changed"`
	Revision          int           `json:"revision"`
	TargetRevision    int           `json:"targetRevision"`
}
type Bundle struct {
	Manifest  Manifest        `json:"manifest"`
	Workspace json.RawMessage `json:"workspace"`
}

// 比较整份合并结果及逐项差异。只忽略 JSON 对象的键顺序和排版。
func (b Bundle) SameContent(other Bundle) bool {
	m, n := b.Manifest, other.Manifest
	return m.Revision == n.Revision && m.TargetRevision == n.TargetRevision && m.Changed == n.Changed &&
		slices.EqualFunc(m.Items, n.Items, func(a, b Item) bool {
			return a.ID == b.ID && a.Kind == b.Kind && a.Binding == b.Binding && a.Name == b.Name && a.Table == b.Table &&
				a.Status == b.Status && a.JarDigest == b.JarDigest &&
				domain.SameJSON(a.Before, b.Before) && domain.SameJSON(a.After, b.After)
		}) && domain.SameJSON(b.Workspace, other.Workspace)
}

func (b *Bundle) add(kind string, row json.RawMessage, previous json.RawMessage, keep bool) {
	entry := domain.Describe(row)
	v := Item{Kind: kind, ID: entry.ID, Name: entry.Name, Table: entry.Table, Before: previous, After: row, Status: "modified"}
	if kind == "schedule" || kind == "baseline" {
		v.Binding = entry.Target
	}
	if kind == "baseline" {
		v.OriginStage = entry.OriginStage
	}
	switch {
	case keep:
		v.Status = "retained"
		v.After = previous
		kept := domain.Describe(previous)
		v.Name, v.Table = kept.Name, kept.Table
	case previous == nil:
		v.Status = "added"
	case domain.SameJSON(previous, row):
		v.Status = "same"
	}
	if v.Status == "added" || v.Status == "modified" {
		b.Manifest.Changed++
	}
	b.Manifest.Items = append(b.Manifest.Items, v)
}

func (b *Bundle) merge(kind string, src []json.RawMessage, dst *[]json.RawMessage, want, exclude map[string]bool) error {
	positions := map[string]int{}
	for i, row := range *dst {
		positions[domain.Describe(row).ID] = i
	}
	for _, row := range src {
		obj := domain.Describe(row)
		if !want[obj.ID] {
			continue
		}
		var old json.RawMessage
		pos, exists := positions[obj.ID]
		if exists {
			old = (*dst)[pos]
			prior := domain.Describe(old)
			if kind == "task" && (prior.Engine != obj.Engine || prior.Type != obj.Type || prior.Mode != obj.Mode) {
				return fmt.Errorf("任务「%s」的引擎或类型与目标环境不一致", obj.Name)
			}
		}
		if exclude[obj.ID] && !exists {
			return fmt.Errorf("目标环境缺少任务「%s」，请一起上线", obj.Name)
		}
		b.add(kind, row, old, exclude[obj.ID])
		if exclude[obj.ID] {
			continue
		}
		if exists {
			(*dst)[pos] = row
		} else {
			*dst = append(*dst, row)
		}
	}
	return nil
}

func distinct(ids []string) map[string]bool {
	out := map[string]bool{}
	for _, k := range ids {
		out[k] = true
	}
	return out
}

func newBundle(source, dest domain.Project) Bundle {
	return Bundle{Manifest: Manifest{
		Items: []Item{}, Revision: source.Revision, TargetRevision: dest.Revision,
		OpsRevision: source.OpsRevision, TargetOpsRevision: dest.OpsRevision,
	}}
}

func Pack(source, dest domain.Project, in Selection) (Bundle, error) {
	b := newBundle(source, dest)
	var src, dst domain.Document
	if json.Unmarshal(source.Workspace, &src) != nil || json.Unmarshal(dest.Workspace, &dst) != nil {
		return b, errors.New("工作区读取失败")
	}
	if len(in.Flows)+len(in.Tasks) == 0 {
		return b, errors.New("请选择工作流或任务")
	}
	folders, tasks, flows := domain.Index(src.Folders), domain.Index(src.Tasks), domain.Index(src.Flows)
	wantFolders, wantTasks, wantFlows := map[string]bool{}, map[string]bool{}, map[string]bool{}
	exclude := distinct(in.Exclude)
	if len(exclude) != len(in.Exclude) || len(distinct(in.Tasks)) != len(in.Tasks) || len(distinct(in.Flows)) != len(in.Flows) {
		return b, errors.New("打包选择不能重复")
	}
	addFolder := func(k string) error {
		for k != "" && k != "root" && !wantFolders[k] {
			if folders[k] == nil {
				return errors.New("打包对象的目录已不存在")
			}
			wantFolders[k] = true
			k = domain.Describe(folders[k]).ParentID
		}
		return nil
	}
	flowQueue, taskQueue := slices.Clone(in.Flows), slices.Clone(in.Tasks)
	for i := 0; i < len(flowQueue); i++ {
		k := flowQueue[i]
		if wantFlows[k] {
			continue
		}
		var f domain.Graph
		if json.Unmarshal(flows[k], &f) != nil {
			return b, errors.New("工作流或上游不存在")
		}
		wantFlows[k] = true
		if err := addFolder(f.FolderID); err != nil {
			return b, err
		}
		flowQueue = append(flowQueue, f.DependsOn...)
		for _, n := range f.Nodes {
			if n.FlowID != "" {
				flowQueue = append(flowQueue, n.FlowID)
			} else {
				taskQueue = append(taskQueue, n.TaskID)
			}
		}
	}
	for i := 0; i < len(taskQueue); i++ {
		k := taskQueue[i]
		if wantTasks[k] {
			continue
		}
		if tasks[k] == nil {
			return b, errors.New("任务或上游不存在")
		}
		wantTasks[k] = true
		if exclude[k] {
			continue
		}
		t := domain.Describe(tasks[k])
		if err := addFolder(t.FolderID); err != nil {
			return b, err
		}
		taskQueue = append(taskQueue, t.DependsOn...)
	}
	for k := range exclude {
		if !wantTasks[k] || slices.Contains(in.Tasks, k) {
			return b, errors.New("仅可沿用关联任务的目标版本")
		}
	}
	if err := b.merge("folder", src.Folders, &dst.Folders, wantFolders, nil); err != nil {
		return b, err
	}
	if err := b.merge("flow", src.Flows, &dst.Flows, wantFlows, nil); err != nil {
		return b, err
	}
	if err := b.merge("task", src.Tasks, &dst.Tasks, wantTasks, exclude); err != nil {
		return b, err
	}
	if err := b.includeSettings(source, dest, func(id string) bool {
		return wantFlows[id] || (wantTasks[id] && !exclude[id])
	}); err != nil {
		return b, err
	}
	var err error
	b.Workspace, err = json.Marshal(dst)
	if err != nil {
		return b, err
	}
	if _, err = domain.Validate(b.Workspace); err == nil {
		var next json.RawMessage
		next, _, err = b.ApplyOperations(dest.Ops)
		if err == nil {
			err = domain.ValidateOperations(next, b.Workspace)
		}
	}
	if err != nil {
		return b, fmt.Errorf("合并到目标环境后校验失败：%w", err)
	}
	if len(b.Workspace) > 24<<20 {
		return b, errors.New("目标工作区内容超过 24 MB")
	}
	return b, nil
}
