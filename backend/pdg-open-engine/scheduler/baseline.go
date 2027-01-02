/**
 * [INPUT]: 完整实例的节点终态、依赖跳过原因、子流程成员与服务时钟。
 * [OUTPUT]: MemberOutcomes 为每个任务和子流程返回当天最近的保障结果。
 * [POS]: 运行列表和历史裁剪共用快照。成员结果不作为独立上线凭据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import "time"

func (v *Instance) baselineEligible() bool {
	return !v.Partial && !v.Draft && !v.Historical && v.End > 0 && v.Status != "skipped"
}

// 上游失败时下游未执行。保留阻塞状态，避免把无关分支的成功或失败套给所有成员。
func (v *Instance) memberOutcomes() map[string]Outcome {
	results := make(map[string]Outcome)
	if !v.baselineEligible() {
		return results
	}
	for id, n := range v.Nodes {
		if n == nil || id == v.Target || n.End == 0 {
			continue
		}
		status := n.Status
		switch status {
		case "skipped":
			if len(n.Parents) == 0 {
				continue
			}
			status = "blocked"
		case "success", "failed", "unknown", "stopped":
		default:
			continue
		}
		results[id] = Outcome{ID: v.ID, Target: id, Status: status, End: n.End}
	}
	// 使用当时的成员快照。忽略空节点，子流程按最晚完成时间和最严重的结果汇总。
	priority := map[string]int{"success": 1, "stopped": 2, "blocked": 3, "failed": 4, "unknown": 5}
	seen := make(map[string]bool)
	var group func(string) Outcome
	group = func(id string) Outcome {
		if item, ok := results[id]; ok {
			return item
		}
		if seen[id] || id == v.Target {
			return Outcome{}
		}
		seen[id] = true
		result := Outcome{ID: v.ID, Target: id}
		for _, member := range v.Subflows[id] {
			item := group(member)
			if priority[item.Status] > priority[result.Status] {
				result.Status = item.Status
			}
			result.End = max(result.End, item.End)
		}
		if result.End > 0 {
			results[id] = result
		}
		return result
	}
	for id := range v.Subflows {
		group(id)
	}
	return results
}

func (r *Runner) MemberOutcomes(runs []Instance, now time.Time) []Outcome {
	midnight := r.journal.midnight(now)
	latest := map[string]Outcome{}
	for i := range runs {
		v := &runs[i]
		if v.Mode != r.Mode || v.End < midnight {
			continue
		}
		for target, item := range v.memberOutcomes() {
			if item.End >= midnight && item.End > latest[target].End {
				latest[target] = item
			}
		}
	}
	rows := make([]Outcome, 0, len(latest))
	for _, item := range latest {
		rows = append(rows, item)
	}
	return rows
}
