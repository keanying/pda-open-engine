/**
 * [INPUT]: 两侧运维快照、上线清单和已选工作流与任务。按类型和标识匹配配置。
 * [OUTPUT]: 选择关联调度与基线。核对审批时冻结的目标值。仅把审批过的配置写入目标。
 * [POS]: 对比、预检、审批与发布共用。告警确认、实例、查询和目标独有配置留在各自环境。拒绝覆盖同标识的其他来源基线。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"errors"
	"fmt"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

type group struct {
	kind     string
	from, to []json.RawMessage
}

// 更新时刻与告警确认属于当前环境。同一条规则在两个环境中分别产生这些字段。
func configValue(row json.RawMessage) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(row, &fields) != nil || fields == nil {
		return nil, errors.New("调度或基线配置无效")
	}
	delete(fields, "ack")
	delete(fields, "updatedAt")
	return json.Marshal(fields)
}

type settings struct{ Schedules, Baselines []json.RawMessage }

func configRows(raw json.RawMessage) (settings, error) {
	var c settings
	if len(raw) == 0 {
		return c, nil
	}
	if json.Unmarshal(raw, &c) != nil {
		return c, errors.New("运维配置读取失败")
	}
	for _, rows := range [][]json.RawMessage{c.Schedules, c.Baselines} {
		for i, row := range rows {
			clean, err := configValue(row)
			if err != nil {
				return c, err
			}
			rows[i] = clean
		}
	}
	return c, nil
}

func configurations(src, dst json.RawMessage) ([]group, error) {
	from, err := configRows(src)
	if err != nil {
		return nil, err
	}
	to, err := configRows(dst)
	if err != nil {
		return nil, err
	}
	return []group{{"schedule", from.Schedules, to.Schedules}, {"baseline", from.Baselines, to.Baselines}}, nil
}

// 规则换绑或删除时还需检查原对象。单纯确认告警不改变发布内容。
func ChangedTargets(before, after json.RawMessage) ([]string, error) {
	groups, err := configurations(after, before)
	if err != nil {
		return nil, err
	}
	var targets []string
	add := func(row json.RawMessage) {
		if target := domain.Describe(row).Target; target != "" {
			targets = append(targets, target)
		}
	}
	for _, g := range groups {
		old := domain.Index(g.to)
		for _, row := range g.from {
			id := domain.Describe(row).ID
			if !domain.SameJSON(row, old[id]) {
				add(old[id])
				add(row)
			}
			delete(old, id)
		}
		for _, row := range old {
			add(row)
		}
	}
	return targets, nil
}

func (b *Bundle) includeSettings(source, dest domain.Project, selected func(string) bool) error {
	groups, err := configurations(source.Ops, dest.Ops)
	if err != nil {
		return err
	}
	for _, g := range groups {
		previous := domain.Index(g.to)
		for _, row := range g.from {
			entry := domain.Describe(row)
			if entry.Target == "" || !selected(entry.Target) {
				continue
			}
			old := previous[entry.ID]
			if g.kind == "baseline" && old != nil && domain.Describe(old).OriginStage != entry.OriginStage {
				return fmt.Errorf("基线「%s」与目标环境的独立基线标识冲突，请核对两条规则", entry.Name)
			}
			if old != nil && !selected(domain.Describe(old).Target) {
				return fmt.Errorf("配置「%s」在目标环境绑定了其他对象，请同时选择原对象或先核对配置", entry.Name)
			}
			b.add(g.kind, row, old, false)
		}
	}
	return nil
}

// 目标在审批期间可以确认告警或调整无关配置。不能用整份旧快照覆盖这些变化。
func (b Bundle) ApplyOperations(raw json.RawMessage) (json.RawMessage, bool, error) {
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sections); err != nil {
		return nil, false, errors.New("目标运维配置读取失败")
	}
	changed := false
	for _, kind := range []string{"schedule", "baseline"} {
		key := kind + "s"
		var rows []json.RawMessage
		if json.Unmarshal(sections[key], &rows) != nil {
			return nil, false, errors.New("目标环境缺少运维配置")
		}
		index := make(map[string]int, len(rows))
		for i, row := range rows {
			index[domain.Describe(row).ID] = i
		}
		write := false
		for _, item := range b.Manifest.Items {
			if item.Kind != kind {
				continue
			}
			pos, exists := index[item.ID]
			var current json.RawMessage
			if exists {
				var err error
				current, err = configValue(rows[pos])
				if err != nil {
					return nil, false, err
				}
			}
			if !domain.SameJSON(item.Before, current) {
				return nil, false, fmt.Errorf("目标环境的配置「%s」已变化", item.Name)
			}
			if item.Status == "same" {
				continue
			}
			if exists {
				rows[pos] = item.After
			} else {
				rows = append(rows, item.After)
			}
			write = true
		}
		if write {
			data, err := json.Marshal(rows)
			if err != nil {
				return nil, false, err
			}
			sections[key] = data
			changed = true
		}
	}
	if !changed {
		return raw, false, nil
	}
	result, err := json.Marshal(sections)
	if len(result) > 24<<20 {
		return nil, false, errors.New("目标运维配置超过 24 MB")
	}
	return result, true, err
}
