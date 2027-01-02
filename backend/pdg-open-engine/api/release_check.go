/**
 * [INPUT]: 来源版本、上线范围、调度器时区、完整实例摘要和可选的提交时间上限。
 * [OUTPUT]: 预检和提交按来源环境执行模式在来源库核验完整运行。旧单比对历史快照、原包及提交前的成功记录。
 * [POS]: 详情和审批共用检查。此处不写单据，审批事务决定是否保存补验结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func (s *Workspace) checkReleaseRuns(w http.ResponseWriter, r *http.Request, tx *storage.Tx, src domain.Project, in release.Selection, manifest *release.Manifest) bool {
	proof, issue, err := s.verifyRuns(r.Context(), tx, src, in, 0)
	if err != nil {
		log.Ctx(r.Context()).Error().Err(err).Str("stage", in.Source).Msg("读取上线运行记录失败")
		http.Error(w, "无法核验来源环境的运行记录，请重试", http.StatusServiceUnavailable)
		return false
	}
	if issue != "" {
		http.Error(w, fmt.Sprintf("来源环境 v%d 整体运行未通过。%s。请清空节点选择，整体运行已提交版本，成功后重新预检。", src.Revision, issue), http.StatusUnprocessableEntity)
		return false
	}
	manifest.Verification = proof
	return true
}

func (s *Workspace) verifyRuns(ctx context.Context, tx *storage.Tx, src domain.Project, in release.Selection, submittedAt int64) (*release.Verification, string, error) {
	required, err := release.RequiredRuns(src, in)
	if err != nil {
		return nil, err.Error(), nil
	}
	runner, err := s.runner.ForStage(in.Source)
	if err != nil {
		return nil, "", err
	}
	var latest map[string]scheduler.FullRun
	if slices.ContainsFunc(required, func(t release.RunTarget) bool { return len(t.Tasks) > 0 }) {
		source, err := tx.In(in.Source)
		if err != nil {
			return nil, "", err
		}
		latest, err = runner.ReleaseRunsAt(ctx, source, src.ID, src.Revision, submittedAt)
		if err != nil {
			return nil, "", err
		}
	}
	check := &release.Verification{Source: in.Source, Mode: runner.Mode, Timezone: runner.Zone.String(), Revision: src.Revision}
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
		return nil, message, nil
	}
	return check, "", nil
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

// 详情与审批共用同一检查。只有缺少冻结凭据的待审批旧单能补验。
// 返回的补验结果仅在审批成功后写入单据，原包始终只读。
func (s *Workspace) reviewProof(ctx context.Context, tx *storage.Tx, t release.Ticket, b release.Bundle, dst domain.Project) (*release.Verification, string, error) {
	if !s.adjacent(t.Source, t.Target) {
		return nil, "上线环境顺序已调整", nil
	}
	if t.TargetRevision == nil || dst.Revision != *t.TargetRevision || dst.Revision != b.Manifest.TargetRevision {
		return nil, "目标版本已变更", nil
	}
	if b.Manifest.Revision != t.Revision {
		return nil, "原包与上线单的源版本不一致", nil
	}
	check := b.Manifest.Verification
	if check == nil && t.Status == "approved" {
		check = t.ReviewVerification
	}
	if check != nil {
		runner, err := s.runner.ForStage(t.Source)
		if err != nil {
			return nil, "", err
		}
		if len(check.Runs) == 0 || check.Revision != t.Revision || check.Source != t.Source || check.Mode != runner.Mode {
			return nil, "整体运行凭据与当前执行模式或源版本不符", nil
		}
		return nil, "", nil
	}
	if t.Status != "pending" {
		return nil, "审批时未记录整体运行依据", nil
	}
	if t.Created <= 0 || len(t.Events) != 1 || t.Events[0].Action != "submit" || t.Events[0].User != t.Applicant ||
		t.Events[0].Stage != t.Source || t.Events[0].Time <= 0 || t.Changed <= 0 || t.Changed != b.Manifest.Changed {
		return nil, "旧单提交记录或变更清单不完整", nil
	}

	// 从版本表读取当时的工作区，不能用今天的开发内容替代历史版本。
	info, err := s.ActiveSummary(tx, t.Source)
	if err != nil {
		return nil, "", err
	}
	raw, err := repository.VersionBody(tx, t.Source, info.ID, t.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Sprintf("找不到源环境 v%d 的快照", t.Revision), nil
	}
	if err != nil {
		return nil, "", err
	}
	info.Revision = t.Revision
	src := domain.Project{Summary: info, Workspace: raw}
	rebuilt, err := release.Pack(src, dst, t.Selection)
	if err != nil {
		return nil, "原包无法按提交范围重建", nil
	}
	if err := s.checkJars(rebuilt.Manifest, false); err != nil {
		return nil, "原包引用的程序包无法核验", nil
	}
	if !b.SameContent(rebuilt) {
		return nil, "原包与提交版本的内容不一致", nil
	}
	verified, issue, err := s.verifyRuns(ctx, tx, src, t.Selection, min(t.Created, t.Events[0].Time))
	if issue != "" {
		return nil, fmt.Sprintf("提交前的整体运行未通过核验：%s", issue), nil
	}
	return verified, "", err
}
