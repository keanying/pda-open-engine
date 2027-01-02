/**
 * [INPUT]: storage.Tx 提供业务库事务。release 的审批规则与 repository 单据事务。打包、审批、本人发布与全局发布资格，相邻环境、目标负责人、开发版本、元数据事务和打包清单。日志使用 zerolog。
 * [OUTPUT]: 本人申请按登录账号与来源环境读取。提交时冻结主流程范围和来源时区，收回旧租约。详情只读补验旧单。审批在写事务复核，按目标执行器和账号复核调度与基线。发布成功后刷新目标基线消息。
 * [POS]: 只在目标环境发布已通过的快照。发布成功、驳回或撤回后解除上线锁。目标版本变化或本地程序包缺失时阻止上线。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

func (s *Workspace) releaseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /releases", s.listTickets)
	mux.HandleFunc("GET /releases/{ticket}", s.getTicket)
	mux.HandleFunc("POST /releases/compare", s.compare)
	mux.HandleFunc("POST /releases/preview", s.submit)
	mux.HandleFunc("POST /releases", s.submit)
	mux.HandleFunc("POST /releases/{ticket}/{action}", s.review)
}

func (s *Workspace) adjacent(source, target string) bool {
	at := slices.Index(s.Stages, source)
	return at >= 0 && at+1 < len(s.Stages) && s.Stages[at+1] == target
}

func (s *Workspace) listTickets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := actor(r)
	stage := s.stage(r)
	if !slices.Contains(s.Stages, stage) {
		http.Error(w, "环境未启用", 404)
		return
	}
	scope := r.URL.Query().Get("scope")
	var list []release.Ticket
	var err error
	switch scope {
	case "mine":
		if user.ID == "" || !(user.Can("pack") || user.Can("approveRelease") || user.Can("publish")) {
			http.Error(w, "无权查看上线申请", http.StatusForbidden)
			return
		}
		list, err = s.MyTickets(r.Context(), user.ID, stage)
	case "":
		list, err = s.Tickets(r.Context(), stage)
	default:
		http.Error(w, "申请范围无效", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "读取上线单失败", 503)
		return
	}
	rosters := make(map[string]releasePeople)
	views := make([]ticketView, 0, len(list))
	for _, t := range list {
		if scope == "mine" && (t.Applicant != user.ID || t.Source != stage) {
			continue
		}
		if visibleTicket(user, t) {
			// 列表只展示流程状态，运行编号和任务明细留在详情。
			t.ReviewVerification = nil
			roster, ok := rosters[t.Target]
			if !ok {
				roster = people(r, t.Target)
				rosters[t.Target] = roster
			}
			view := roster.view(t)
			view.EditScope = nil
			views = append(views, view)
		}
	}
	common.WriteJSON(w, views)
}
func visibleTicket(u auth.Principal, t release.Ticket) bool {
	return u.Can("approveRelease") || u.Can("publish") || u.Can("pack") && u.ID == t.Applicant
}

func releaseActor(u auth.Principal) release.Actor {
	return release.Actor{
		ID: u.ID, Name: u.Name, Reviewer: u.Can("approveRelease"),
		Publisher: u.Can("publish"), PublishOwn: u.Can("publishOwn"),
	}
}
func (s *Workspace) ticket(w http.ResponseWriter, r *http.Request, tx *storage.Tx) (release.Ticket, release.Bundle, bool) {
	t, b, err := repository.ReadTicket(tx, r.PathValue("ticket"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "上线单不存在", 404)
		} else {
			http.Error(w, "上线单读取失败", 500)
		}
		return t, b, false
	}
	if !visibleTicket(actor(r), t) {
		http.Error(w, "无权查看此上线单", 403)
		return t, b, false
	}
	stage := s.stage(r)
	if !slices.Contains(s.Stages, stage) || stage != t.Source && stage != t.Target {
		http.Error(w, "请在上线单的源或目标环境查看", 403)
		return t, b, false
	}
	return t, b, true
}

type releaseDetail struct {
	Ticket           ticketView            `json:"ticket"`
	Manifest         release.Manifest      `json:"manifest"`
	Recheck          *release.Verification `json:"recheck,omitempty"`
	Blocked          string                `json:"blocked,omitempty"`
	CheckUnavailable bool                  `json:"checkUnavailable,omitempty"`
}

func (s *Workspace) getTicket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	tx, err := s.Transaction(r.Context(), false)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	t, b, ok := s.ticket(w, r, tx)
	if !ok {
		return
	}
	detail := releaseDetail{Ticket: people(r, t.Target).view(t), Manifest: b.Manifest}
	if t.Status == "pending" || t.Status == "approved" {
		dst, err := repository.Head(tx, t.Target)
		if err == nil {
			detail.Recheck, detail.Blocked, err = s.reviewProof(r.Context(), tx, t, b, dst)
			if err == nil && detail.Blocked == "" {
				if _, _, issue := s.releaseOperations(t.Target, dst, b, baselineOwners(r, t.Target)); issue != nil {
					detail.Blocked = issue.Error()
				}
			}
		}
		if err != nil {
			log.Ctx(r.Context()).Error().Err(err).Str("ticket_id", t.ID).Msg("读取上线单核验依据失败")
			detail.CheckUnavailable = true
		}
	}
	common.WriteJSON(w, detail)
}

// 对合并后的目标检查调度和基线。连同执行模式一起核对，不能在目标环境静默跳过调度。
func (s *Workspace) releaseOperations(stage string, dst domain.Project, b release.Bundle, owners map[string]string) (json.RawMessage, bool, error) {
	// 仅复核本次迁入的负责人。目标已有的独立基线不影响其他任务上线。
	for _, item := range b.Manifest.Items {
		if item.Kind != "baseline" || item.Status == "same" {
			continue
		}
		var rule domain.Baseline
		if err := json.Unmarshal(item.After, &rule); err != nil {
			return nil, false, errors.New("上线包中的基线无效")
		}
		if _, ok := owners[rule.OwnerID]; rule.OwnerID != "" && len(rule.Events) > 0 && !ok {
			return nil, false, fmt.Errorf("基线「%s」负责人在目标环境缺少工作台或数据开发权限", rule.Name)
		}
	}
	next, changed, err := b.ApplyOperations(dst.Ops)
	if err == nil {
		err = domain.ValidateOperations(next, b.Workspace)
	}
	if err == nil && s.runner != nil {
		runner, issue := s.runner.ForStage(stage)
		if issue != nil {
			return nil, false, issue
		}
		err = runner.CheckPlans(dst, b.Workspace, next)
	}
	return next, changed, err
}

func (s *Workspace) submit(w http.ResponseWriter, r *http.Request) {
	var in release.Selection
	if !decode(w, r, &in) {
		return
	}
	u := actor(r)
	if !u.Can("pack") || in.Source != s.stage(r) || !s.adjacent(in.Source, in.Target) {
		http.Error(w, "请在源环境向下一启用环境提交上线单", 403)
		return
	}
	preview := strings.HasSuffix(r.URL.Path, "/preview")
	in.Reason = strings.TrimSpace(in.Reason)
	if !preview && (in.Reason == "" || len([]rune(in.Reason)) > 500) {
		http.Error(w, "请填写 1 至 500 字的变更说明", 422)
		return
	}
	tx, err := s.Transaction(r.Context(), !preview)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	src, err := repository.Head(tx, in.Source)
	if err != nil {
		http.Error(w, "源环境读取失败", 503)
		return
	}
	dst, err := repository.Head(tx, in.Target)
	if err != nil {
		http.Error(w, "目标环境读取失败", 503)
		return
	}
	if in.Revision != src.Revision || (!preview && in.TargetRevision == nil) || (in.TargetRevision != nil && *in.TargetRevision != dst.Revision) ||
		!matchesOps(in.OpsRevision, in.TargetOpsRevision, src.OpsRevision, dst.OpsRevision) {
		http.Error(w, "源或目标版本变化，请刷新并再次预检", 409)
		return
	}
	b, err := release.Pack(src, dst, in)
	if err == nil {
		_, _, err = s.releaseOperations(in.Target, dst, b, baselineOwners(r, in.Target))
	}
	if err == nil {
		err = s.checkJars(b.Manifest, false)
	}
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if b.Manifest.Changed > 0 && !s.checkReleaseRuns(w, r, tx, src, in, &b.Manifest) {
		return
	}
	if preview {
		common.WriteJSON(w, b.Manifest)
		return
	}
	if b.Manifest.Changed == 0 {
		http.Error(w, "与目标环境无差异，无需上线", 422)
		return
	}
	scope, err := release.FreezeScope(src, in)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	locks, err := repository.ReadLeases(tx, src.ID, in.Source, time.Now().UnixMilli())
	if err != nil {
		http.Error(w, "读取编辑锁失败", 503)
		return
	}
	// 与写单共用事务。原持锁人也不能在上线期间或结束后复用旧令牌。
	for _, id := range scope.IDs {
		v, locked := locks[id]
		if !locked {
			continue
		}
		if v.ReleaseID != "" {
			http.Error(w, releaseLocked(v).Error(), http.StatusLocked)
			return
		}
		if v.Owner != u.ID || v.Session != u.Session {
			name := domain.Describe(domain.Assets(src.Workspace)[id]).Name
			http.Error(w, v.Name+" 正在编辑「"+name+"」，请确认提交版本后再上线", http.StatusLocked)
			return
		}
		if err := repository.ReleaseLease(tx, src.ID, in.Source, id); err != nil {
			http.Error(w, "上线锁定失败，未提交上线单", 503)
			return
		}
	}
	t := release.Ticket{
		Selection: in, EditScope: scope, ID: domain.NewID(), Applicant: u.ID, Name: u.Name,
		Created: time.Now().UnixMilli(), Timezone: b.Manifest.Verification.Timezone,
		Status: "pending", Changed: b.Manifest.Changed,
	}
	t.Note("submit", in.Source, in.Reason, releaseActor(u))

	s.finishTicket(w, r, tx, t, repository.InsertTicket(tx, t, b))
}
func (s *Workspace) finishTicket(w http.ResponseWriter, r *http.Request, tx *storage.Tx, t release.Ticket, err error) {
	last := t.Events[len(t.Events)-1]
	if err == nil {
		err = repository.Audit(tx, last.User, last.Stage, t.ID, last.Action, t.Status)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Ctx(r.Context()).Error().Err(err).Str("ticket_id", t.ID).Str("action", last.Action).Msg("PDG 上线事务失败")
		http.Error(w, "上线事务失败，未变更目标版本", 503)
		return
	}
	log.Ctx(r.Context()).Info().Str("ticket_id", t.ID).Str("action", last.Action).Str("stage", last.Stage).
		Str("account", last.User).Str("status", t.Status).Msg("PDG 上线单变更")
	if last.Action == "deploy" && s.runner != nil {
		if runner, err := s.runner.ForStage(t.Target); err == nil {
			runner.RefreshNotices()
		}
	}
	common.WriteJSON(w, people(r, t.Target).view(t))
}

func (s *Workspace) review(w http.ResponseWriter, r *http.Request) {
	var in struct{ Comment string }
	if !decode(w, r, &in) {
		return
	}
	action, stage, u := r.PathValue("action"), s.stage(r), actor(r)
	in.Comment = strings.TrimSpace(in.Comment)
	if len([]rune(in.Comment)) > 500 || action == "reject" && in.Comment == "" {
		http.Error(w, "驳回请填写原因，意见最多 500 字", 422)
		return
	}
	tx, err := s.Transaction(r.Context(), true)
	if err != nil {
		http.Error(w, "上线单存储忙", 503)
		return
	}
	defer tx.Rollback()
	t, b, ok := s.ticket(w, r, tx)
	if !ok {
		return
	}
	if !s.adjacent(t.Source, t.Target) && action != "withdraw" {
		http.Error(w, "已调整环境顺序，请撤回后重新提交", 409)
		return
	}
	before := t
	if err := t.Transition(action, stage, releaseActor(u)); err != nil {
		if errors.Is(err, release.ErrAction) {
			http.NotFound(w, r)
			return
		}
		status := http.StatusConflict
		if _, denied := err.(release.Denied); denied {
			status = http.StatusForbidden
		}
		http.Error(w, err.Error(), status)
		return
	}
	if action == "deploy" || action == "approve" {
		dst, err := repository.Head(tx, t.Target)
		if err != nil {
			http.Error(w, "目标环境读取失败", 503)
			return
		}
		proof, issue, err := s.reviewProof(r.Context(), tx, before, b, dst)
		if err != nil {
			log.Ctx(r.Context()).Error().Err(err).Str("ticket_id", t.ID).Msg("上线单核验失败")
			http.Error(w, "暂时无法核验上线单，请稍后重试", 503)
			return
		}
		if issue != "" {
			http.Error(w, issue+"。请提交人撤回后重新预检并提交。", 409)
			return
		}
		if action == "approve" && proof != nil {
			t.ReviewVerification = proof
			t.Timezone = proof.Timezone
		}
		counts, err := domain.Validate(b.Workspace)
		if err == nil {
			err = s.checkJars(b.Manifest, true)
		}
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		nextOps, changedOps, err := s.releaseOperations(t.Target, dst, b, baselineOwners(r, t.Target))
		if err != nil {
			http.Error(w, err.Error()+"。请提交人撤回后重新预检并提交。", 409)
			return
		}
		if action == "deploy" {
			// 三环境下，预发本身也可能有发往生产的在途单。
			frozen, err := repository.ReleaseLocks(tx, dst.ID, t.Target)
			if err != nil {
				http.Error(w, "无法核对目标环境的上线锁", 503)
				return
			}
			for _, item := range b.Manifest.Items {
				if item.Status != "added" && item.Status != "modified" {
					continue
				}
				targets := []string{item.ID}
				if item.Binding != "" {
					targets = []string{item.Binding, domain.Describe(item.Before).Target}
				}
				for _, id := range targets {
					if v := frozen[id]; v.ReleaseID != "" {
						http.Error(w, "目标环境的「"+item.Name+"」"+releaseLocked(v).Error(), http.StatusLocked)
						return
					}
				}
			}
			if changedOps {
				dst.Ops = nextOps
				dst.OpsRevision++
			}
			dst.Workspace = b.Workspace
			dst.Revision++
			dst.TaskCount, dst.FlowCount = counts[0], counts[1]
			dst.UpdatedAt = time.Now().Format(time.RFC3339)
			if err := repository.SaveProject(tx, t.Target, dst, u.ID, true); err != nil {
				s.finishTicket(w, r, tx, t, err)
				return
			}
		}
	}
	t.Note(action, stage, in.Comment, releaseActor(u))

	s.finishTicket(w, r, tx, t, repository.UpdateTicket(tx, t))
}
