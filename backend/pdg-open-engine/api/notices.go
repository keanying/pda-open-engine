/**
 * [INPUT]: 可信会话、环境账号目录与 PDG 当前工作区。已读请求只接受消息标识和版本。
 * [OUTPUT]: 负责人候选、个人基线收件箱和已读回执。
 * [POS]: PDA 读取本站个人消息。PDG 保留基线确认、实例详情和重跑的独立授权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"net/http"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func baselineOwners(r *http.Request, stage string) map[string]string {
	list := auth.BaselineOwners(r, stage)
	if list == nil {
		return nil
	}
	owners := make(map[string]string, len(list))
	for _, user := range list {
		owners[user.ID] = user.Name
	}
	return owners
}

func (s *Workspace) registerNotices(mux *http.ServeMux) {
	mux.HandleFunc("GET /baseline-owners", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		stage := s.stage(r)
		if !actor(r).HasModule("PDG") || !s.operator(r, stage) {
			http.Error(w, "当前环境没有配置基线的权限", 403)
			return
		}
		common.WriteJSON(w, auth.BaselineOwners(r, stage))
	})
	mux.HandleFunc("GET /baseline-notices", s.notices)
	mux.HandleFunc("POST /baseline-notices/read", s.notices)
}

func (s *Workspace) notices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := actor(r)
	if user.ID == "" || !user.HasModule("PDA") || !user.HasModule("PDG") {
		http.Error(w, "当前账号无权查看基线消息", 403)
		return
	}
	stage := s.stage(r)
	runner, err := s.runner.ForStage(stage)
	if err != nil {
		http.Error(w, "环境未启用", 404)
		return
	}
	tx, err := s.Transaction(r.Context(), false)
	if err != nil {
		http.Error(w, "无法读取环境元数据", 503)
		return
	}
	p, err := s.ActiveSummary(tx, stage)
	tx.Rollback()
	if err != nil {
		http.Error(w, "无法确认当前工作区", 503)
		return
	}
	if r.Method == http.MethodPost {
		var seen []scheduler.NoticeVersion
		if !decode(w, r, &seen) {
			return
		}
		if len(seen) == 0 || len(seen) > 500 {
			http.Error(w, "每次可标记 1 至 500 条基线消息", 422)
			return
		}
		if err = runner.MarkNotices(p.ID, user.ID, seen); err != nil {
			http.Error(w, "基线消息已读状态保存失败", 503)
			return
		}
		common.WriteJSON(w, map[string]bool{"ok": true})
		return
	}
	rows, err := runner.Notices(p.ID, user.ID)
	if err != nil {
		http.Error(w, "基线消息暂时不可用", 503)
		return
	}
	common.WriteJSON(w, rows)
}
