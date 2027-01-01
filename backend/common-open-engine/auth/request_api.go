/**
 * [INPUT]: 当前会话、请求内固定的环境授权目录、审核功能、本人身份及带版本的申请单。
 * [OUTPUT]: 查询与审批单据、回收授权和下载导出。拒绝越权处理并记录。下载先写入审计，只有申请人可读快照。
 * [POS]: PDS 统一身份接口。会话身份确定操作人与可见范围，客户端不能提交状态。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
)

type requestView struct {
	application
	Actions  []string `json:"actions"`
	Handlers []string `json:"handlers"`
}

func (a application) view(actor, owner Account, people []Account, now int64) requestView {
	a.State = a.status(owner, now)
	v := requestView{application: a, Actions: a.actions(actor, a.State), Handlers: []string{}}
	if a.State == "pending" {
		for _, person := range people {
			if person.ID != a.Owner && person.HasFeature(a.reviewer()) {
				v.Handlers = append(v.Handlers, person.Name)
			}
		}
	}
	return v
}

func (s *Identity) listRequests(w http.ResponseWriter, r *http.Request, u Account) {
	ctx := r.Context()
	box := r.URL.Query().Get("box")
	filter := "AND account_id=?"
	var args = []any{u.ID}
	switch box {
	case "", "mine":
	case "review", "ops", "grants":
		if box == "ops" && !u.HasFeature("approveOps") || box == "review" && !u.HasFeature("review") || box == "grants" && !u.HasFeature("review") && !u.HasFeature("approveOps") {
			http.Error(w, "无该类审批权限", 403)
			return
		}
		filter = "AND request_type<>'ops'"
		if box == "ops" || box == "grants" && !u.HasFeature("review") {
			filter = "AND request_type='ops'"
		}
		if box == "grants" && u.HasFeature("review") && u.HasFeature("approveOps") {
			filter = ""
		}
		if box == "grants" {
			filter += " AND request_state IN ('approved','revoked')"
		}
		args = nil
	default:
		http.Error(w, "未知的申请范围", 400)
		return
	}
	if err := s.clearExpiredFiles(ctx); err != nil {
		accountError(w, r, err)
		return
	}
	rows, err := s.readRequests(ctx, filter+" ORDER BY created_time DESC,request_id DESC", args...)
	if err != nil {
		accountError(w, r, err)
		return
	}
	people, err := s.directory(ctx)
	if err != nil {
		accountError(w, r, err)
		return
	}
	accounts := make(map[string]Account)
	for _, user := range people {
		accounts[user.ID] = user
	}
	accounts[u.ID] = u
	now := time.Now().UnixMilli()
	list := make([]requestView, 0, len(rows))
	for _, a := range rows {
		owner := accounts[a.Owner]
		if a.Kind == "export" && owner.ID != "" && owner.Scope == "" && (a.State == "pending" || a.State == "approved") {
			owner, err = s.withGrants(ctx, owner)
			if err != nil {
				accountError(w, r, err)
				return
			}
			accounts[a.Owner] = owner
		}
		list = append(list, a.view(u, owner, people, now))
	}
	common.WriteJSON(w, list)
}

func (s *Identity) queue(w http.ResponseWriter, r *http.Request, u Account, a application, file []byte) {
	a.Reason = strings.TrimSpace(a.Reason)
	saved, err := s.submitRequest(r.Context(), u, a, file)
	if errors.Is(err, errDuplicate) {
		http.Error(w, err.Error(), 409)
		return
	}
	if err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(r.Context()).Info().Str("request", saved.ID).Str("actor", u.ID).Str("kind", saved.Kind).Msg("PDS 提交申请")
	common.WriteJSON(w, saved)
}

func (s *Identity) requests(w http.ResponseWriter, r *http.Request, u Account, rest string) {
	w.Header().Set("Cache-Control", "no-store")
	if rest == "session/requests" {
		switch r.Method {
		case "GET":
			s.listRequests(w, r, u)
		case "POST":
			if slices.Contains(u.Roles, "ops") {
				http.Error(w, "运维角色仅处理运维审批，数据权限请联系管理员", 403)
				return
			}
			var input RequestInput
			if !readAccountRequest(w, r, &input) {
				return
			}
			if input.Kind == "ops" && input.Asset != s.stage {
				http.Error(w, "请先切换到申请运维的目标环境", 422)
				return
			}
			if err := input.valid(u, s.config.Stages, s.catalog(r.Context())); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			fieldOnly := input.Kind == "model" && u.Data.Model(input.Asset)
			s.queue(w, r, u, application{RequestInput: input, FieldOnly: fieldOnly}, nil)
		default:
			http.Error(w, "不支持此操作", 405)
		}
		return
	}
	id, action, _ := strings.Cut(strings.TrimPrefix(rest, "session/requests/"), "/")
	ctx := r.Context()
	rows, err := s.readRequests(ctx, "AND request_id=?", id)
	if err != nil {
		accountError(w, r, err)
		return
	}
	if len(rows) != 1 {
		http.Error(w, "申请不存在", 404)
		return
	}
	a := rows[0]
	if u.ID != a.Owner && !u.HasFeature(a.reviewer()) {
		s.denyEvent(ctx, a, u.ID, action)
		http.Error(w, "无权处理此申请", 403)
		return
	}
	owner, err := s.liveAccount(ctx, a.Owner)
	if err != nil {
		accountError(w, r, err)
		return
	}
	now := time.Now().UnixMilli()
	state := a.status(owner, now)
	if action == "download" {
		if r.Method != "GET" {
			http.Error(w, "请使用 GET 下载", 405)
			return
		}
		if !slices.Contains(a.actions(u, state), "download") {
			s.denyEvent(ctx, a, u.ID, action)
			http.Error(w, "只能下载本人已批准且仍有效的查询结果", 403)
			return
		}
		tx, err := s.policyDB.BeginLocal(ctx, true)
		if err != nil {
			accountError(w, r, err)
			return
		}
		defer tx.Rollback()
		query := "SELECT export_body" + requestWhere + "AND request_id=? AND account_id=? AND request_state='approved' AND expire_time>?"
		if tx.IsMySQL() {
			query += " FOR UPDATE"
		}
		var raw []byte
		err = tx.QueryRowContext(ctx, s.accountSQL(query), s.config.Mode, id, u.ID, time.Now().UnixMilli()).Scan(&raw)
		if err != nil || len(raw) == 0 {
			http.Error(w, "导出内容已失效", 409)
			return
		}
		if err = s.writeEvent(ctx, tx, a.event(u.ID, action, "success")); err == nil {
			err = tx.Commit()
		}
		if err != nil {
			accountError(w, r, err)
			return
		}
		log.Ctx(ctx).Info().Str("actor", u.ID).Str("request", id).Msg("PDQ 下载审批结果")
		common.WriteJSON(w, json.RawMessage(raw))
		return
	}
	if r.Method != "POST" {
		http.Error(w, "请使用 POST 处理申请", 405)
		return
	}
	next := map[string]string{"approve": "approved", "reject": "rejected", "revoke": "revoked", "withdraw": "withdrawn"}[action]
	if next == "" {
		http.Error(w, "未知申请操作", 400)
		return
	}
	if state != "pending" && !(state == "approved" && action == "revoke") {
		http.Error(w, "申请状态已变更，请刷新列表", 409)
		return
	}
	if !slices.Contains(a.actions(u, state), action) {
		s.denyEvent(ctx, a, u.ID, action)
		http.Error(w, "无权执行该操作，申请人不能审批自己的申请", 403)
		return
	}
	var in struct{ Comment string }
	if !readAccountRequest(w, r, &in) {
		return
	}
	in.Comment = strings.TrimSpace(in.Comment)
	if utf8.RuneCountInString(in.Comment) > 500 || (action == "reject" || action == "revoke") && in.Comment == "" {
		http.Error(w, "驳回或回收必须填写原因，处理意见限 500 字", 422)
		return
	}
	if action == "approve" && a.Kind != "export" {
		if a.Kind == "model" && a.FieldOnly != owner.Data.Model(a.Asset) {
			http.Error(w, "模型授权范围已变化，请重新申请", 409)
			return
		}
		if err := a.RequestInput.valid(owner, s.config.Stages, s.catalog(r.Context())); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		a.Until = now + int64(a.Days)*dayMillis
	}
	a.State = next
	a.Trail = append(a.Trail, decision{Action: action, Actor: u.ID, Name: u.Name, Time: now, Comment: in.Comment})
	if err := s.writeDecision(ctx, a, state); err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(ctx).Info().Str("actor", u.ID).Str("request", id).Str("action", action).Msg("PDS 处理申请")
	common.WriteJSON(w, a)
}
