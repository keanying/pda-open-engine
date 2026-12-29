/**
 * [INPUT]: 已提交的源工作区、上线范围和 domain 的运行图展开规则。
 * [OUTPUT]: RequiredRuns 返回需要整体通过的根工作流和独立任务。Verification 记录源版本的运行依据。
 * [POS]: 成员单独打包仍需验证所属主流程。上游随整体执行验证，空节点只保留结构。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

type Verification struct {
	Source   string     `json:"source"`
	Mode     string     `json:"mode"`
	Revision int        `json:"revision"`
	Runs     []RunProof `json:"runs"`
}

type RunProof struct {
	Target string `json:"target"`
	Name   string `json:"name"`
	RunID  string `json:"runId,omitempty"`
	End    int64  `json:"end,omitempty"`
	Count  int    `json:"count"`
	Empty  int    `json:"empty"`
}

type RunTarget struct {
	ID, Name string
	Tasks    []string
	Empty    int
}

func RequiredRuns(source domain.Project, in Selection) ([]RunTarget, error) {
	var doc struct {
		Tasks []domain.Task
		Flows []domain.Graph
	}
	if err := json.Unmarshal(source.Workspace, &doc); err != nil {
		return nil, errors.New("无法读取来源环境的工作区")
	}
	parents := map[string][]string{}
	children := map[string][]string{}
	for _, f := range doc.Flows {
		children[f.ID] = slices.Clone(f.DependsOn)
		for _, node := range f.Nodes {
			id := node.ID()
			parents[id] = append(parents[id], f.ID)
			children[f.ID] = append(children[f.ID], id)
		}
	}
	for _, t := range doc.Tasks {
		children[t.ID] = t.DependsOn
	}

	// 只向上追溯画布包含关系。普通依赖不能把无关下游引入本次上线。
	network := domain.NewNetwork(doc.Tasks, doc.Flows)
	seen, roots := map[string]bool{}, map[string]bool{}
	queue := slices.Clone(in.Tasks)
	for _, id := range in.Flows {
		// 单独发布空子流程的结构时，不要求先跑未选中的父流程。
		if len(parents[id]) > 0 {
			plan, err := network.Expand(id)
			if err != nil {
				return nil, err
			}
			if len(plan.IDs) == len(plan.Empty) {
				roots[id] = true
				continue
			}
		}
		queue = append(queue, id)
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if seen[id] {
			continue
		}
		seen[id] = true
		if len(parents[id]) == 0 {
			roots[id] = true
		}
		queue = append(queue, parents[id]...)
	}
	// 勾选的上游已在另一根流程的完整运行中覆盖，无需再次单跑。
	queue = queue[:0]
	for id := range roots {
		queue = append(queue, id)
	}
	clear(seen)
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if seen[id] {
			continue
		}
		seen[id] = true
		for _, child := range children[id] {
			delete(roots, child)
			queue = append(queue, child)
		}
	}
	if len(roots) == 0 {
		return nil, errors.New("未找到可核验的根工作流或独立任务")
	}

	required := make([]RunTarget, 0, len(roots))
	for id := range roots {
		plan, err := network.Expand(id)
		if err != nil {
			return nil, err
		}
		target := RunTarget{ID: id, Name: plan.Target.Name, Empty: len(plan.Empty)}
		for _, key := range plan.IDs {
			if plan.Empty[key] == "" {
				target.Tasks = append(target.Tasks, key)
			}
		}
		slices.Sort(target.Tasks)
		required = append(required, target)
	}
	slices.SortFunc(required, func(a, b RunTarget) int { return strings.Compare(a.ID, b.ID) })
	return required, nil
}
