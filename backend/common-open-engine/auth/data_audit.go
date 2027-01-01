/**
 * [INPUT]: 当前环境授权库、会话身份、PDS 申请单和 PDQ 执行摘要。
 * [OUTPUT]: 追加查询、申请、审批、回收和下载事件。仅审计员可按账号、动作和编号翻页。
 * [POS]: 与固定授权版本分开。申请操作与审计同事务。仅保存目录编码和计数，禁止写入原文和行值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
)

const dataAuditTable = "pda.src_opr_pds_audit_f"
const dataColumns = "action_time,actor_id,account_id,action_code,result_code,object_type,object_name,request_id,query_id,field_count,row_count,elapsed_ms"

type dataEvent struct {
	ID        string `json:"id"`
	At        int64  `json:"at"`
	Actor     string `json:"actor"`
	Account   string `json:"account"`
	Action    string `json:"action"`
	Result    string `json:"result"`
	Kind      string `json:"kind"`
	Object    string `json:"object"`
	RequestID string `json:"requestId,omitempty"`
	QueryID   string `json:"queryId,omitempty"`
	Fields    int    `json:"fields"`
	Rows      int    `json:"rows"`
	MS        int64  `json:"ms"`
}

func (s *Identity) initLocalAudit() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS main.src_opr_pds_audit_f (
 audit_no INTEGER PRIMARY KEY AUTOINCREMENT, provider_type TEXT NOT NULL, stage_code TEXT NOT NULL,
 action_time INTEGER NOT NULL, actor_id TEXT NOT NULL, account_id TEXT NOT NULL, action_code TEXT NOT NULL,
 result_code TEXT NOT NULL,object_type TEXT NOT NULL,object_name TEXT NOT NULL,request_id TEXT NOT NULL,
 query_id TEXT NOT NULL,field_count INTEGER NOT NULL,row_count INTEGER NOT NULL,elapsed_ms INTEGER NOT NULL);
 CREATE INDEX IF NOT EXISTS main.idx_pds_audit ON src_opr_pds_audit_f(provider_type,stage_code,audit_no);`)
	return err
}

type auditWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (s *Identity) writeEvent(ctx context.Context, db auditWriter, e dataEvent) error {
	_, err := db.ExecContext(ctx, s.accountSQL("INSERT INTO "+dataAuditTable+" (provider_type,stage_code,"+dataColumns+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)"),
		s.config.Mode, s.stage, time.Now().UnixMilli(), e.Actor, e.Account, e.Action, e.Result, e.Kind, e.Object, e.RequestID, e.QueryID, e.Fields, e.Rows, e.MS)
	return err
}

func (a application) event(actor, action, result string) dataEvent {
	e := dataEvent{Actor: actor, Account: a.Owner, Action: action, Result: result, Kind: a.Kind, Object: a.Asset,
		RequestID: a.ID, Fields: len(a.Fields), Rows: a.Total}
	if a.FieldOnly {
		e.Kind = "field"
	}
	if a.Kind == "export" {
		e.QueryID, e.Object = a.Asset, a.Format
	}
	return e
}

// 拒绝操作只记录已存在的单据和已知动作，不记录客户端提供的路径或意见。
func (s *Identity) denyEvent(ctx context.Context, a application, actor, action string) {
	if !slices.Contains([]string{"approve", "reject", "withdraw", "revoke", "download"}, action) {
		return
	}
	if err := s.writeEvent(ctx, s.policyDB, a.event(actor, action, "denied")); err != nil {
		log.Ctx(ctx).Error().Str("stage", s.stage).Str("action", action).Msg("拒绝事件写入失败")
	}
}

// QuerySummary 只接收只读引擎确认的对象编码。调用方不得传入 SQL、别名和错误原文。
type QuerySummary struct {
	ID, Mode, Status string
	Models           []string
	Fields, Rows     int
	MS               int64
}

// BindQueryAudit 在提交时固定身份和环境。异步终态不持有 HTTP 请求或登录凭据。
func BindQueryAudit(r *http.Request) func(QuerySummary) error {
	s, _ := r.Context().Value(approvalKey{}).(*Identity)
	actor := Current(r).ID
	if s == nil || actor == "" {
		return nil
	}
	return func(q QuerySummary) error {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return s.writeEvent(ctx, s.policyDB, dataEvent{Actor: actor, Account: actor, Action: "query", Result: q.Status,
			Kind: q.Mode, Object: strings.Join(q.Models, "、"), QueryID: q.ID, Fields: q.Fields, Rows: q.Rows, MS: q.MS})
	}
}

func (s *Identity) dataAudit(w http.ResponseWriter, r *http.Request, u Account) {
	w.Header().Set("Cache-Control", "no-store")
	if !u.HasFeature("audit") {
		http.Error(w, "无权查看数据访问审计", 403)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "仅支持查询", 405)
		return
	}
	p := r.URL.Query()
	query := "SELECT audit_no," + dataColumns + " FROM " + dataAuditTable + " WHERE provider_type=? AND stage_code=?"
	args := []any{s.config.Mode, s.stage}
	if key := strings.TrimSpace(p.Get("key")); key != "" {
		if !accountID.MatchString(key) {
			http.Error(w, "请输入完整账号、查询编号或申请单号", 400)
			return
		}
		query += " AND (account_id=? OR actor_id=? OR request_id=? OR query_id=?)"
		args = append(args, key, key, key, key)
	}
	if action := p.Get("action"); action != "" {
		if !slices.Contains([]string{"query", "submit", "approve", "reject", "withdraw", "revoke", "download"}, action) {
			http.Error(w, "操作类型无效", 400)
			return
		}
		query += " AND action_code=?"
		args = append(args, action)
	}
	if p.Has("before") {
		cursor, err := strconv.ParseInt(p.Get("before"), 10, 64)
		if err != nil || cursor <= 0 {
			http.Error(w, "审计游标无效", 400)
			return
		}
		query += " AND audit_no<?"
		args = append(args, cursor)
	}
	const size = 30
	rows, err := s.policyDB.QueryContext(r.Context(), s.accountSQL(query+" ORDER BY audit_no DESC LIMIT ?"), append(args, size+1)...)
	if err != nil {
		accountError(w, r, err)
		return
	}
	defer rows.Close()
	entries := []dataEvent{}
	next := ""
	for rows.Next() {
		if len(entries) == size {
			next = entries[size-1].ID
			break
		}
		var e dataEvent
		if err = rows.Scan(&e.ID, &e.At, &e.Actor, &e.Account, &e.Action, &e.Result, &e.Kind, &e.Object, &e.RequestID, &e.QueryID, &e.Fields, &e.Rows, &e.MS); err != nil {
			accountError(w, r, err)
			return
		}
		entries = append(entries, e)
	}
	if err = rows.Err(); err != nil {
		accountError(w, r, err)
		return
	}
	common.WriteJSON(w, map[string]any{"entries": entries, "next": next})
}
