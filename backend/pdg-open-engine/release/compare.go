/**
 * [INPUT]: 同一事务中的源、目标工作区与运维配置，选填对象类型和标识。
 * [OUTPUT]: Compare 返回环境摘要，或返回单项代码和配置。
 * [POS]: 复用打包的变更判定。目标独有项在上线时沿用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"errors"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

// Compare 对全部对象返回摘要。指定 kind 与 id 时只返回该对象的两侧内容。
// 对比不需要选择或校验依赖。打包时仍由 Pack 对最终范围重新检查。
func Compare(source, dest domain.Project, kind, id string) (Manifest, error) {
	b := newBundle(source, dest)
	var src, dst domain.Document
	if json.Unmarshal(source.Workspace, &src) != nil || json.Unmarshal(dest.Workspace, &dst) != nil {
		return Manifest{}, errors.New("工作区读取失败")
	}
	configs, err := configurations(source.Ops, dest.Ops)
	if err != nil {
		return Manifest{}, err
	}
	groups := []group{{"flow", src.Flows, dst.Flows}, {"task", src.Tasks, dst.Tasks}, {"folder", src.Folders, dst.Folders}}
	for _, group := range append(groups, configs...) {
		if kind != "" && kind != group.kind {
			continue
		}
		// root 是工作区挂载点，不随打包发布。
		matches := func(key string) bool {
			return !(group.kind == "folder" && key == "root") && (id == "" || id == key)
		}
		previous := domain.Index(group.to)
		for _, row := range group.from {
			entry := domain.Describe(row)
			if group.kind == "baseline" && entry.Target == "" {
				continue
			}
			key := entry.ID
			if !matches(key) {
				continue
			}
			b.add(group.kind, row, previous[key], false)
			delete(previous, key)
		}
		// 目标独有的对象不会因打包被删除。按目标原始顺序列出沿用项。
		for _, row := range group.to {
			key := domain.Describe(row).ID
			if previous[key] != nil && matches(key) {
				b.add(group.kind, row, row, true)
				// 仅目标环境存在。单项对比的源栏保持空白。
				b.Manifest.Items[len(b.Manifest.Items)-1].After = nil
			}
		}
	}
	if id == "" {
		for i := range b.Manifest.Items {
			b.Manifest.Items[i].Before = nil
			b.Manifest.Items[i].After = nil
		}
	}
	return b.Manifest, nil
}
