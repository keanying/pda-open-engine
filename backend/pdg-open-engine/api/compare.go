/**
 * [INPUT]: 打包上线权限、相邻环境及两侧的开发和运维版本。
 * [OUTPUT]: 只读对比接口返回版本摘要或单项明细。版本过期要求刷新。
 * [POS]: 工作区读取与版本校验共用快照。摘要只访问源环境 Redis 库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"net/http"
	"slices"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

type comparisonRequest struct {
	Source            string `json:"source"`
	Target            string `json:"target"`
	Revision          int    `json:"revision"`
	OpsRevision       *int   `json:"opsRevision,omitempty"`
	TargetOpsRevision *int   `json:"targetOpsRevision,omitempty"`
	TargetRevision    *int   `json:"targetRevision,omitempty"`
	Kind              string `json:"kind,omitempty"`
	ID                string `json:"id,omitempty"`
}

// 兼容未传运维版本的旧客户端。新客户端必须同时核对两侧版本。
func matchesOps(source, target *int, current, next int) bool {
	return source == nil && target == nil || source != nil && target != nil && *source == current && *target == next
}

func (s *Workspace) compare(w http.ResponseWriter, r *http.Request) {
	var in comparisonRequest
	if !decode(w, r, &in) {
		return
	}
	if !actor(r).Can("pack") || in.Source != s.stage(r) || !s.adjacent(in.Source, in.Target) {
		http.Error(w, "请在源环境与下一启用环境对比", 403)
		return
	}
	detail := in.Kind != "" || in.ID != ""
	if detail && (in.ID == "" || !slices.Contains([]string{"task", "flow", "folder", "schedule", "baseline"}, in.Kind) || in.TargetRevision == nil) {
		http.Error(w, "请选择对比对象和目标版本", 422)
		return
	}
	tx, err := s.Transaction(r.Context(), false)
	if err != nil {
		http.Error(w, "环境对比存储忙", 503)
		return
	}
	defer tx.Rollback()
	src, err := s.ActiveSummary(tx, in.Source)
	if err != nil {
		http.Error(w, "源环境读取失败", 503)
		return
	}
	dst, err := s.ActiveSummary(tx, in.Target)
	if err != nil {
		http.Error(w, "目标环境读取失败", 503)
		return
	}
	if src.Revision != in.Revision || (in.TargetRevision != nil && *in.TargetRevision != dst.Revision) ||
		!matchesOps(in.OpsRevision, in.TargetOpsRevision, src.OpsRevision, dst.OpsRevision) {
		http.Error(w, "源或目标版本已变化，请刷新后重新对比", 409)
		return
	}
	cache := s.comparisons[in.Source]
	var key string
	if !detail {
		key = cache.Key(in.Source, in.Target, src, dst)
		if m, ok := cache.Load(r.Context(), key); ok && m.Revision == src.Revision && m.TargetRevision == dst.Revision &&
			m.OpsRevision == src.OpsRevision && m.TargetOpsRevision == dst.OpsRevision {
			tx.Rollback()
			common.WriteJSON(w, m)
			return
		}
	}
	a, err := repository.Head(tx, in.Source)
	if err != nil {
		http.Error(w, "源环境读取失败", 503)
		return
	}
	b, err := repository.Head(tx, in.Target)
	if err != nil {
		http.Error(w, "目标环境读取失败", 503)
		return
	}
	// 释放数据库连接后再解析大脚本或写入缓存。
	tx.Rollback()
	m, err := release.Compare(a, b, in.Kind, in.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if detail && len(m.Items) == 0 {
		http.Error(w, "对比对象不存在", 404)
		return
	}
	if !detail {
		cache.Save(r.Context(), key, m)
	}
	common.WriteJSON(w, m)
}
