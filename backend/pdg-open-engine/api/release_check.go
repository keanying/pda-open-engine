/**
 * [INPUT]: 来源工作区、打包清单、调度器的完整实例摘要。
 * [OUTPUT]: 预检与提交按同一规则比对目标、版本和任务集合，冻结成功凭据。
 * [POS]: 忽略空节点。缺少记录或最新整次运行未通过时，给出需要重跑的对象。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func (s *Workspace) checkReleaseRuns(w http.ResponseWriter, r *http.Request, tx *storage.Tx, src domain.Project, in release.Selection, manifest *release.Manifest) bool {
	required, err := release.RequiredRuns(src, in)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return false
	}
	var latest map[string]scheduler.FullRun
	if slices.ContainsFunc(required, func(t release.RunTarget) bool { return len(t.Tasks) > 0 }) {
		latest, err = s.runner.ReleaseRuns(r.Context(), tx, src.ID, src.Revision)
		if err != nil {
			log.Ctx(r.Context()).Error().Err(err).Str("stage", in.Source).Msg("读取上线运行记录失败")
			http.Error(w, "无法核验来源环境的运行记录，请重试", http.StatusServiceUnavailable)
			return false
		}
	}
	check := &release.Verification{Source: in.Source, Mode: s.runner.Mode, Revision: src.Revision}
	var issues []string
	for _, t := range required {
		proof := release.RunProof{Target: t.ID, Name: t.Name, Count: len(t.Tasks), Empty: t.Empty}
		if proof.Count > 0 {
			v := latest[t.ID]
			if issue := runIssue(t, v); issue != "" {
				issues = append(issues, fmt.Sprintf("「%s」%s", t.Name, issue))
				continue
			}
			proof.RunID, proof.End = v.ID, v.End
		}
		check.Runs = append(check.Runs, proof)
	}
	if len(issues) > 0 {
		message := strings.Join(issues[:min(len(issues), 5)], "、")
		if len(issues) > 5 {
			message += fmt.Sprintf("等 %d 项", len(issues))
		}
		http.Error(w, fmt.Sprintf("来源环境 v%d 整体运行未通过。%s。请清空节点选择，整体运行已提交版本，成功后重新预检。", src.Revision, message), http.StatusUnprocessableEntity)
		return false
	}
	manifest.Verification = check
	return true
}

func runIssue(t release.RunTarget, v scheduler.FullRun) string {
	if v.ID == "" || v.Target != t.ID {
		return "尚无完整运行记录"
	}
	switch v.Status {
	case "running":
		return "正在运行"
	case "failed":
		return "最近一次运行失败"
	case "stopped":
		return "已停止"
	case "unknown":
		return "运行状态待核对"
	case "skipped":
		return "未执行"
	case "success":
		if v.End > 0 && slices.Equal(t.Tasks, v.Tasks) {
			return ""
		}
	}
	return "未全部成功"
}
