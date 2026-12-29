/**
 * [INPUT]: 工作区内的任务、工作流画布、任务上游和工作流上游。
 * [OUTPUT]: 校验引用和环。把上游工作流的末节点连接到下游起点。
 * [POS]: 提交、打包和运行共用同一套依赖规则。各工作流保留自己的参数。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"errors"
	"fmt"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
)

type Network struct {
	Tasks map[string]Task
	flows map[string]Graph
}

func NewNetwork(tasks []Task, flows []Graph) Network {
	n := Network{map[string]Task{}, map[string]Graph{}}
	for _, t := range tasks {
		n.Tasks[t.ID] = t
	}
	for _, f := range flows {
		n.flows[f.ID] = f
	}
	return n
}

// 独立工作流可复用任务。一次执行只产生一份任务实例，不能隐式覆盖工作流参数。
type Expansion struct {
	Target              Graph
	IDs                 []string
	Params              map[string][]execution.Parameter
	streaming, External bool
}

func (n Network) validate() error {
	taskEdges, flowEdges := map[string][]string{}, map[string][]string{}
	names := map[string]string{}
	for id, t := range n.Tasks {
		taskEdges[id] = t.DependsOn
		names[id] = t.Name
	}
	for id, f := range n.flows {
		flowEdges[id] = f.DependsOn
		names[id] = f.Name
	}
	if err := checkDAG("任务", taskEdges, names); err != nil {
		return err
	}
	if err := checkDAG("工作流", flowEdges, names); err != nil {
		return err
	}
	for _, f := range n.flows {
		explicit := len(f.DependsOn) > 0
		for _, node := range f.Nodes {
			explicit = explicit || len(n.Tasks[node.TaskID].DependsOn) > 0
		}
		if explicit {
			if _, err := n.Expand(f.ID); err != nil {
				return fmt.Errorf("工作流「%s」%w", f.Name, err)
			}
		}
	}
	return nil
}

func checkDAG(kind string, parents map[string][]string, names map[string]string) error {
	degree := map[string]int{}
	children := map[string][]string{}
	var ready []string
	for k, up := range parents {
		seen := map[string]bool{}
		for _, dep := range up {
			if _, ok := parents[dep]; !ok {
				return fmt.Errorf("%s「%s」缺少上游 %s", kind, names[k], dep)
			}
			if seen[dep] || k == dep {
				return fmt.Errorf("%s「%s」存在重复依赖或自依赖", kind, names[k])
			}
			seen[dep] = true
			children[dep] = append(children[dep], k)
		}
		if len(up) == 0 {
			ready = append(ready, k)
		}
		degree[k] = len(up)
	}
	for i := 0; i < len(ready); i++ {
		for _, child := range children[ready[i]] {
			degree[child]--
			if degree[child] == 0 {
				ready = append(ready, child)
			}
		}
	}
	if len(ready) != len(parents) {
		for k, d := range degree {
			if d != 0 {
				return fmt.Errorf("%s「%s」存在循环依赖", kind, names[k])
			}
		}
	}
	return nil
}

func endpoints(f Graph, starts bool) []string {
	skip := map[string]bool{}
	for _, edge := range f.Edges {
		if starts {
			skip[edge[1]] = true
		} else {
			skip[edge[0]] = true
		}
	}
	var list []string
	for _, v := range f.Nodes {
		if !skip[v.TaskID] {
			list = append(list, v.TaskID)
		}
	}
	return list
}

// 调用前已检查画布端点。合并连线后再次校验，防止单图无环、组合后有环。
func (n Network) Expand(id string) (Expansion, error) {
	x := Expansion{Params: map[string][]execution.Parameter{}}
	parents := map[string][]string{}
	names := map[string]string{}
	add := func(k string) {
		if _, seen := parents[k]; seen {
			return
		}
		t := n.Tasks[k]
		parents[k] = nil
		names[k] = t.Name
		x.IDs = append(x.IDs, k)
		x.streaming = x.streaming || t.Mode == "streaming" || t.Engine == "flink" || t.Type == "flink_jar"
	}
	edges := map[[2]string]bool{}
	edge := func(a, b string) error {
		pair := [2]string{a, b}
		if edges[pair] {
			return nil
		}
		if len(edges) >= 50000 {
			return errors.New("依赖展开超过 50000 条连线，请拆分工作流")
		}
		edges[pair] = true
		x.Target.Edges = append(x.Target.Edges, []string{a, b})
		parents[b] = append(parents[b], a)
		return nil
	}
	if t, ok := n.Tasks[id]; ok {
		add(id)
		x.Target = Graph{ID: id, Name: t.Name}
	} else if root, ok := n.flows[id]; ok {
		x.Target = root
		x.Target.Edges = nil
		queue := []string{id}
		visited := map[string]bool{}
		owners := map[string]string{}
		for i := 0; i < len(queue); i++ {
			f, ok := n.flows[queue[i]]
			if !ok {
				return x, errors.New("上游工作流不存在")
			}
			if visited[f.ID] {
				continue
			}
			visited[f.ID] = true
			if len(f.Nodes) == 0 && (f.ID != id || len(f.DependsOn) > 0) {
				return x, fmt.Errorf("依赖链中的工作流「%s」为空", f.Name)
			}
			for _, v := range f.Nodes {
				if owners[v.TaskID] != "" {
					return x, fmt.Errorf("依赖链中多个工作流引用同一任务「%s」", n.Tasks[v.TaskID].Name)
				}
				owners[v.TaskID] = f.ID
				add(v.TaskID)
				x.Params[v.TaskID] = f.Parameters
			}
			for _, e := range f.Edges {
				if err := edge(e[0], e[1]); err != nil {
					return x, err
				}
			}
			for _, prev := range f.DependsOn {
				x.External = true
				queue = append(queue, prev)
				first := endpoints(f, true)
				for _, end := range endpoints(n.flows[prev], false) {
					for _, start := range first {
						if err := edge(end, start); err != nil {
							return x, err
						}
					}
				}
			}
		}
	} else {
		return x, errors.New("运行目标不存在")
	}
	for i := 0; i < len(x.IDs); i++ {
		k := x.IDs[i]
		for _, up := range n.Tasks[k].DependsOn {
			x.External = true
			if _, ok := n.Tasks[up]; !ok {
				return x, errors.New("上游任务不存在")
			}
			add(up)
			if err := edge(up, k); err != nil {
				return x, err
			}
		}
	}
	return x, checkDAG("任务", parents, names)
}
