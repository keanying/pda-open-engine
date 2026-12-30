/**
 * [INPUT]: 工作区内的任务、工作流画布、任务上游和工作流上游。
 * [OUTPUT]: 统一校验嵌套、上游和画布依赖。导出流程名供实例留存。按标识记录空任务与空工作流。
 * [POS]: 提交、打包和运行共用同一套依赖规则。子工作流继承父级参数，同名参数取子级。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"errors"
	"fmt"

	"pda-open-engine/backend/common-open-engine/execution"
)

const maxEdges = 50000

var errTooManyEdges = fmt.Errorf("依赖展开超过 %d 条连线，请拆分工作流", maxEdges)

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

func (n Network) FlowName(id string) string { return n.flows[id].Name }

// 独立工作流可复用任务。一次执行只产生一份任务实例，不能隐式覆盖工作流参数。
type Expansion struct {
	Target              Graph
	IDs                 []string
	Params              map[string][]execution.Parameter
	Subflows            map[string][]string
	Empty               map[string]string
	streaming, External bool
}

func (n Network) validate() error {
	taskEdges, flowEdges := map[string][]string{}, map[string][]string{}
	referenced := map[string]bool{}
	names := map[string]string{}
	for id, t := range n.Tasks {
		taskEdges[id] = t.DependsOn
		names[id] = t.Name
	}
	for id, f := range n.flows {
		flowEdges[id] = append([]string(nil), f.DependsOn...)
		for i, node := range f.Nodes {
			if node.FlowID != "" {
				if _, ok := n.flows[node.FlowID]; !ok {
					return fmt.Errorf("工作流「%s」第 %d 个节点引用的子工作流「%s」不存在，请点击自检", f.Name, i+1, node.FlowID)
				}
				flowEdges[id] = append(flowEdges[id], node.FlowID)
			}
		}
		for _, dep := range flowEdges[id] {
			referenced[dep] = true
		}
		names[id] = f.Name
	}
	if err := checkDAG("任务", taskEdges, names); err != nil {
		return err
	}
	if err := checkDAG("工作流", flowEdges, names); err != nil {
		return err
	}
	// 引用图已通过环检查。从各总流程展开一次即可覆盖所有下级，避免逐层重复展开。
	for _, f := range n.flows {
		if referenced[f.ID] {
			continue
		}
		explicit := len(flowEdges[f.ID]) > 0
		for _, node := range f.Nodes {
			if len(n.Tasks[node.TaskID].DependsOn) > 0 {
				explicit = true
				break
			}
		}
		if explicit {
			if _, err := n.expand(f.ID, true); err != nil {
				return fmt.Errorf("工作流「%s」：%w", f.Name, err)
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

// 调用前已检查画布端点。合并连线后再次校验，防止单图无环、组合后有环。
func (n Network) Expand(id string) (Expansion, error) {
	return n.expand(id, false)
}

func (n Network) expand(id string, editing bool) (Expansion, error) {
	x := Expansion{Params: map[string][]execution.Parameter{}, Subflows: map[string][]string{}, Empty: map[string]string{}}
	parents := map[string][]string{}
	names := map[string]string{}
	add := func(k string) {
		if _, seen := parents[k]; seen {
			return
		}
		parents[k] = nil
		x.IDs = append(x.IDs, k)
		if f, ok := n.flows[k]; ok {
			names[k] = f.Name
			x.Empty[k] = "工作流「" + f.Name + "」没有节点"
			return
		}
		t := n.Tasks[k]
		names[k] = t.Name
		if !editing {
			if reason := t.EmptyReason(); reason != "" {
				x.Empty[k] = "任务「" + t.Name + "」" + reason
				return
			}
		}
		x.streaming = x.streaming || t.Mode == "streaming" || t.Engine == "flink" || t.Type == "flink_jar"
	}
	edges := map[[2]string]bool{}
	edge := func(a, b string) error {
		pair := [2]string{a, b}
		if edges[pair] {
			return nil
		}
		if len(edges) >= maxEdges {
			return errTooManyEdges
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
		if err := n.compose(root, editing, &x, add, edge); err != nil {
			return x, err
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
