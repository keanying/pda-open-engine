/**
 * [INPUT]: 已提交的工作区或待预演草稿，当前任务或工作流标识。
 * [OUTPUT]: 按目标校验依赖。按成员和上游变更找出受影响的运行目标。空节点保留选区内最近的有效前驱。
 * [POS]: 运行范围与提交分离。空节点保留图上的位置，待选区确定后再跨过它连接上下游。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/execution"
)

// AffectedTargets 只用于校验通过后的工作区。成员移除或断开上游时，父对象本身也已变更。
func AffectedTargets(before, after []byte) map[string]bool {
	old := Assets(before)
	consumers := map[string][]string{}
	changed := map[string]bool{}
	var queue []string
	for id, raw := range Assets(after) {
		var g Graph
		if !SameJSON(old[id], raw) || json.Unmarshal(raw, &g) != nil {
			changed[id] = true
			queue = append(queue, id)
			continue
		}
		for _, member := range g.Nodes {
			consumers[member.ID()] = append(consumers[member.ID()], id)
		}
		for _, upstream := range g.DependsOn {
			consumers[upstream] = append(consumers[upstream], id)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, id := range consumers[queue[i]] {
			if !changed[id] {
				changed[id] = true
				queue = append(queue, id)
			}
		}
	}
	return changed
}

// 保留原切片中的重复对象，不能用索引覆盖重名标识后再校验。
func RunNetwork(data []byte, target string) (Network, error) {
	d, err := readWorkspace(data)
	if err != nil {
		return Network{}, err
	}
	index := NewNetwork(d.Tasks, d.Flows)
	seen := map[string]bool{}
	queue := []string{target}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		if t, ok := index.Tasks[id]; ok {
			queue = append(queue, t.DependsOn...)
		} else if f, ok := index.flows[id]; ok {
			queue = append(queue, f.DependsOn...)
			for _, node := range f.Nodes {
				queue = append(queue, node.ID())
			}
		} else if id == target {
			return Network{}, errors.New("运行目标不存在")
		}
	}
	d.Tasks = slices.DeleteFunc(d.Tasks, func(t Task) bool { return !seen[t.ID] })
	d.Flows = slices.DeleteFunc(d.Flows, func(f Graph) bool { return !seen[f.ID] })
	// 新增但未填写的参数不应阻塞空节点。仅忽略本次计划的参数副本，提交时仍完整校验。
	for i, t := range d.Tasks {
		if len(t.Parameters) > 0 && t.EmptyReason() != "" {
			d.Tasks[i].Parameters = nil
		}
	}
	for i, f := range d.Flows {
		if len(f.Nodes) == 0 {
			d.Flows[i].Parameters = nil
		}
	}
	if _, err := d.validate(); err != nil {
		return Network{}, err
	}
	return NewNetwork(d.Tasks, d.Flows), nil
}

// 只跳过确定没有内容的任务。未闭合的注释、可执行注释和部分填写的 JAR 都交给正常校验。
func (t Task) EmptyReason() string {
	switch t.Type {
	case "spark_jar", "flink_jar":
		if strings.TrimSpace(t.Jar.URI+t.Jar.MainClass+t.Jar.Args) == "" {
			return "未配置程序包"
		}
	case "python", "shell":
		for _, line := range strings.Split(t.Code, "\n") {
			if s := strings.TrimSpace(line); s != "" && !strings.HasPrefix(s, "#") {
				return ""
			}
		}
		return "没有脚本正文"
	case "sql":
		code := strings.TrimSpace(t.Code)
		for code != "" {
			token, err := execution.ReadToken(code)
			if err != nil || (!token.Comment && token.Text != ";") || strings.HasPrefix(token.Text, "/*!") {
				return ""
			}
			code = strings.TrimSpace(code[len(token.Text):])
		}
		return "没有 SQL 正文"
	}
	return ""
}

// RunnableParents 在选区内跨过空节点。断开的选区之间不补连线。
// 从实际任务反向查找最近的有效前驱，串行空链和并行汇合都只保留一份依赖。
func (x Expansion) RunnableParents(selected map[string]bool) (map[string][]string, error) {
	inScope := func(id string) bool { return selected == nil || selected[id] }
	parents := make(map[string][]string)
	for _, e := range x.Target.Edges {
		if inScope(e[0]) && inScope(e[1]) {
			parents[e[1]] = append(parents[e[1]], e[0])
		}
	}
	if len(x.Empty) == 0 {
		return parents, nil
	}
	result := make(map[string][]string)
	count := 0
	for _, id := range x.IDs {
		if !inScope(id) || x.Empty[id] != "" {
			continue
		}
		seen := map[string]bool{}
		queue := slices.Clone(parents[id])
		for i := 0; i < len(queue); i++ {
			up := queue[i]
			if seen[up] {
				continue
			}
			seen[up] = true
			if x.Empty[up] != "" {
				queue = append(queue, parents[up]...)
				continue
			}
			count++
			if count > maxEdges {
				return nil, errTooManyEdges
			}
			result[id] = append(result[id], up)
		}
	}
	return result, nil
}
