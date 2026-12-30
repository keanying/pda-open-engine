/**
 * [INPUT]: 来源工作区的画布包含关系、任务依赖和工作流依赖。
 * [OUTPUT]: FreezeScope 固定主流程、全部成员及其上游的标识。运行核验复用同一份关系定义。
 * [POS]: 只沿画布向上找主流程。目录和共享上游的其他下游不属于锁定范围。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

type EditScope struct {
	Workspace string   `json:"workspace"`
	IDs       []string `json:"ids"`
}

type sourceGraph struct {
	Tasks             []domain.Task
	Flows             []domain.Graph
	parents, children map[string][]string
}

func readGraph(source domain.Project) (sourceGraph, error) {
	var graph sourceGraph
	if err := json.Unmarshal(source.Workspace, &graph); err != nil {
		return graph, errors.New("无法读取来源环境的工作区")
	}
	graph.parents = map[string][]string{}
	graph.children = map[string][]string{}
	for _, f := range graph.Flows {
		graph.children[f.ID] = slices.Clone(f.DependsOn)
		for _, node := range f.Nodes {
			id := node.ID()
			graph.parents[id] = append(graph.parents[id], f.ID)
			graph.children[f.ID] = append(graph.children[f.ID], id)
		}
	}
	for _, t := range graph.Tasks {
		graph.children[t.ID] = t.DependsOn
	}
	return graph, nil
}

func reachable(ids []string, links map[string][]string) map[string]bool {
	seen := make(map[string]bool)
	queue := slices.Clone(ids)
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if seen[id] {
			continue
		}
		seen[id] = true
		queue = append(queue, links[id]...)
	}
	return seen
}

// 即使只选了一个成员，也要锁住每个所属主流程。空节点和沿用目标版本的成员仍属于画布。
func FreezeScope(source domain.Project, in Selection) (*EditScope, error) {
	graph, err := readGraph(source)
	if err != nil {
		return nil, err
	}
	ancestors := reachable(slices.Concat(in.Flows, in.Tasks), graph.parents)
	all := reachable(slices.Collect(maps.Keys(ancestors)), graph.children)
	return &EditScope{Workspace: source.ID, IDs: slices.Sorted(maps.Keys(all))}, nil
}
