/**
 * [INPUT]: 当前环境、可选负责人目录、原运维快照与用户提交的运维快照。
 * [OUTPUT]: BindBaselines 固定基线来源，按账号绑定负责人，启用告警时复核权限。Baseline 供调度器读取保障规则。
 * [POS]: 运维保存入口使用服务端环境。发布沿用包内来源，旧记录不推测归属。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

type Baseline struct {
	ID, Name, Target, Time, OwnerID string
	Enabled                         bool
	Lead                            int
	Events                          []string
}

func ReadBaselines(data []byte) ([]Baseline, error) {
	var ops struct{ Baselines []Baseline }
	if err := json.Unmarshal(data, &ops); err != nil {
		return nil, err
	}
	return ops.Baselines, nil
}

// 旧规则允许确认、暂停或随其他运维配置原样保存。启用或调整告警时须复核账号。
func (b Baseline) unchangedOrPaused(old Baseline) bool {
	return b.Target == old.Target && b.Time == old.Time && b.Lead == old.Lead &&
		b.OwnerID == old.OwnerID && slices.Equal(b.Events, old.Events) && (!b.Enabled || old.Enabled)
}

// 同名规则按创建环境区分。原规则即使在目标环境修改也不会变成本地新建规则。
func BindBaselines(previous, next json.RawMessage, stage string, owners map[string]string) (json.RawMessage, error) {
	var prior struct{ Baselines []json.RawMessage }
	var ops map[string]json.RawMessage
	var rows []map[string]json.RawMessage
	if json.Unmarshal(previous, &prior) != nil || json.Unmarshal(next, &ops) != nil ||
		json.Unmarshal(ops["baselines"], &rows) != nil || rows == nil {
		return nil, errors.New("基线配置不完整")
	}
	// Go 结构体忽略字段大小写，前端和发布清单按原键读取。禁止两端读取不同的规则。
	for key := range ops {
		if key != "baselines" && strings.EqualFold(key, "baselines") {
			return nil, errors.New("基线列表字段必须为 baselines")
		}
	}
	origins := make(map[string]string, len(prior.Baselines))
	priorRules := make(map[string]Baseline, len(prior.Baselines))
	for _, row := range prior.Baselines {
		b := Describe(row)
		origins[b.ID] = b.OriginStage
		var baseline Baseline
		if json.Unmarshal(row, &baseline) == nil {
			priorRules[b.ID] = baseline
		}
	}
	rules, err := ReadBaselines(next)
	if err != nil || len(rules) != len(rows) {
		return nil, errors.New("基线参数格式无效，请检查启用状态、负责人和告警规则")
	}
	for i, row := range rows {
		rule := rules[i]
		id := rule.ID
		if id == "" {
			return nil, errors.New("基线缺少标识")
		}
		origin, exists := origins[id]
		if !exists {
			origin = stage
		}
		for key := range row {
			for _, field := range []string{"id", "name", "ownerId", "owner", "enabled", "target", "time", "events", "lead"} {
				if key != field && strings.EqualFold(key, field) {
					return nil, errors.New("基线字段必须为 " + field)
				}
			}
			if strings.EqualFold(key, "originStage") {
				delete(row, key)
			}
		}
		// 旧基线允许保留负责人文本。姓名不作为投递依据，禁止同名误投。
		old := priorRules[id]
		needsOwner := owners != nil && len(rule.Events) != 0 && (!exists || !rule.unchangedOrPaused(old))
		if rule.OwnerID != "" {
			name, ok := owners[rule.OwnerID]
			if !ok && (needsOwner || old.OwnerID != rule.OwnerID) {
				return nil, errors.New("基线负责人需要当前环境的工作台和数据开发权限")
			}
			if ok {
				row["owner"], _ = json.Marshal(name)
			}
		} else if needsOwner {
			return nil, errors.New("请为基线告警选择负责人账号")
		}
		if exists && old.OwnerID != rule.OwnerID {
			delete(row, "ack")
		}
		if origin != "" {
			value, err := json.Marshal(origin)
			if err != nil {
				return nil, err
			}
			row["originStage"] = value
		}
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	ops["baselines"] = data
	return json.Marshal(ops)
}
