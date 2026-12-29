/**
 * [INPUT]: Network 的工作流引用、画布连线、上游和分层参数。
 * [OUTPUT]: 将子工作流替换为实际任务的入口和出口。记录成员和空工作流的占位端点。重复引用时指出来源工作流。
 * [POS]: 只构造计划。依赖去重、总边数限制和任务环检查由 dependencies.go 统一执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"errors"
	"fmt"

	"pda-open-engine/backend/common-open-engine/execution"
)

type ports struct {
	first, last []string
}

type composition struct {
	network  Network
	plan     *Expansion
	editing  bool
	owner    map[string]string
	visiting map[string]bool
	done     map[string]ports
	add      func(string)
	edge     func(string, string) error
}

func (n Network) compose(root Graph, editing bool, plan *Expansion, add func(string), edge func(string, string) error) error {
	c := composition{
		network: n, plan: plan, editing: editing, add: add, edge: edge,
		owner: map[string]string{}, visiting: map[string]bool{}, done: map[string]ports{},
	}
	if _, err := c.expand(root.ID); err != nil {
		return err
	}
	if editing {
		return nil
	}
	// 先确定包含关系。显式上游的访问顺序不改变参数归属。
	cache := map[string][]execution.Parameter{}
	for _, id := range plan.IDs {
		if plan.Empty[id] == "" {
			plan.Params[id] = c.parameters(c.owner[id], cache)
		}
	}
	return nil
}

func (c *composition) connect(from, to ports) error {
	for _, a := range from.last {
		for _, b := range to.first {
			if err := c.edge(a, b); err != nil {
				return err
			}
		}
	}
	return nil
}

// 同一个上游只展开一次。一个节点在同一计划内只能有一个直属工作流。
func (c *composition) member(parent string, node FlowNode) (ports, error) {
	id := node.ID()
	if first := c.owner[id]; first != "" {
		kind, name := "任务", c.network.Tasks[id].Name
		if node.FlowID != "" {
			kind, name = "子工作流", c.network.flows[id].Name
		}
		return ports{}, fmt.Errorf("「%s」和「%s」重复引用%s「%s」，请在其中一个工作流移除该节点",
			c.network.flows[first].Name, c.network.flows[parent].Name, kind, name)
	}
	c.owner[id] = parent
	if node.FlowID != "" {
		child, err := c.expand(id)
		if err != nil {
			return ports{}, err
		}
		if c.editing {
			return child, nil
		}
		for _, m := range c.network.flows[id].Nodes {
			c.plan.Subflows[id] = append(c.plan.Subflows[id], m.ID())
		}
		return child, nil
	}
	if _, ok := c.network.Tasks[id]; !ok {
		return ports{}, errors.New("节点引用的任务不存在")
	}
	c.add(id)
	return ports{first: []string{id}, last: []string{id}}, nil
}

func (c *composition) expand(id string) (ports, error) {
	if p, ok := c.done[id]; ok {
		return p, nil
	}
	f, ok := c.network.flows[id]
	if !ok {
		return ports{}, fmt.Errorf("引用的工作流 %s 不存在", id)
	}
	if c.visiting[id] {
		return ports{}, fmt.Errorf("工作流「%s」存在循环引用", f.Name)
	}
	c.visiting[id] = true
	nodes := map[string]ports{}
	for _, node := range f.Nodes {
		p, err := c.member(id, node)
		if err != nil {
			return ports{}, err
		}
		nodes[node.ID()] = p
	}
	in, out := map[string]bool{}, map[string]bool{}
	for _, e := range f.Edges {
		if len(e) != 2 {
			return ports{}, errors.New("连线需要两个端点")
		}
		out[e[0]], in[e[1]] = true, true
		if err := c.connect(nodes[e[0]], nodes[e[1]]); err != nil {
			return ports{}, err
		}
	}
	var result ports
	if len(f.Nodes) == 0 {
		// 空工作流也保留一个入口和出口。直接抹去会让后继早于前驱运行。
		c.add(id)
		result = ports{first: []string{id}, last: []string{id}}
	}
	for _, node := range f.Nodes {
		k := node.ID()
		if !in[k] {
			result.first = append(result.first, nodes[k].first...)
		}
		if !out[k] {
			result.last = append(result.last, nodes[k].last...)
		}
	}
	for _, upstream := range f.DependsOn {
		c.plan.External = true
		prev, err := c.expand(upstream)
		if err != nil {
			return ports{}, err
		}
		if err := c.connect(prev, result); err != nil {
			return ports{}, err
		}
	}
	delete(c.visiting, id)
	c.done[id] = result
	return result, nil
}

func (c *composition) parameters(id string, cache map[string][]execution.Parameter) []execution.Parameter {
	if params, ok := cache[id]; ok {
		return params
	}
	local := c.network.flows[id].Parameters
	if parent := c.owner[id]; parent != "" {
		inherited := c.parameters(parent, cache)
		if len(local) == 0 {
			cache[id] = inherited
			return inherited
		}
		names := make(map[string]bool, len(local))
		for _, p := range local {
			names[p.Name] = true
		}
		merged := make([]execution.Parameter, 0, len(inherited)+len(local))
		for _, p := range inherited {
			if !names[p.Name] {
				merged = append(merged, p)
			}
		}
		local = append(merged, local...)
	}
	cache[id] = local
	return local
}
