/**
 * [INPUT]: 当前环境、原运维快照与用户提交的运维快照。
 * [OUTPUT]: BindBaselineOrigins 校验基线键名，为新规则标记创建环境，保留旧基线来源。
 * [POS]: 运维保存入口使用服务端环境。发布沿用包内来源，旧记录不推测归属。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"strings"
)

// 同名规则按创建环境区分。原规则即使在目标环境修改也不会变成本地新建规则。
func BindBaselineOrigins(previous, next json.RawMessage, stage string) (json.RawMessage, error) {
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
	for _, row := range prior.Baselines {
		b := Describe(row)
		origins[b.ID] = b.OriginStage
	}
	for _, row := range rows {
		var id string
		if json.Unmarshal(row["id"], &id) != nil || id == "" {
			return nil, errors.New("基线缺少标识")
		}
		origin, exists := origins[id]
		if !exists {
			origin = stage
		}
		for key := range row {
			if key != "id" && strings.EqualFold(key, "id") {
				return nil, errors.New("基线标识字段必须为 id")
			}
			if strings.EqualFold(key, "originStage") {
				delete(row, key)
			}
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
