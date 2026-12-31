/**
 * [INPUT]: PDS 账号、受信路由、操作对象和响应状态。
 * [OUTPUT]: 在当前环境追加审计摘要。审计员按游标查阅，个人只看自己的调用。
 * [POS]: PDS 访问审计与 PDD 调用监控共用。禁止记录密钥、筛选值或结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"
)

type event struct {
	ID       string `json:"id"`
	Time     int64  `json:"time"`
	Actor    string `json:"actor"`
	Action   string `json:"action"`
	Subject  string `json:"subject"`
	Target   string `json:"target"`
	Revision int64  `json:"revision"`
	Status   int    `json:"status"`
	Code     int    `json:"code"`
	Duration int64  `json:"duration"`
	Trace    string `json:"traceId"`
}

const auditFields = "action_ms,actor_id,action_code,subject_id,target_id,revision_no,http_status,result_code,elapsed_ms,trace_id"

func (r request) record(started time.Time, status int, result any) {
	e := r.audit
	if e.Action == "" {
		return
	}
	e.Time, e.Actor, e.Status, e.Duration = started.UnixMilli(), r.user.ID, status, time.Since(started).Milliseconds()
	if item, ok := result.(asset); ok {
		e.Subject, e.Revision = item.Code, item.Revision
	}
	if response, ok := result.(row); ok {
		e.Code, _ = response["code"].(int)
		if trace, ok := response["traceId"].(string); ok {
			e.Trace = trace
		}
	}
	if !identifier.MatchString(e.Subject) {
		e.Subject = ""
	}
	if len(e.Target) > 96 {
		e.Target = ""
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(ctx, r.sql("INSERT INTO pda.src_opr_pdt_audit_f (stage_code,provider_type,"+auditFields+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)"),
		r.args(e.Time, e.Actor, e.Action, e.Subject, e.Target, e.Revision, e.Status, e.Code, e.Duration, e.Trace)...)
	if err != nil {
		log.Ctx(r.Context()).Error().Str("trace_id", e.Trace).Str("action", e.Action).Str("actor", e.Actor).Str("stage", r.stage).Msg("写入指标审计摘要失败")
	}
}

func history(r request) (any, error) {
	const size = 50
	p := r.URL.Query()
	actor, action, subject := p.Get("actor"), p.Get("action"), p.Get("subject")
	if !r.user.HasFeature("audit") {
		if actor != "" && actor != r.user.ID || action != "" && action != "invoke" {
			return nil, denied
		}
		actor, action = r.user.ID, "invoke"
	}
	if len(actor) > 96 || len(action) > 32 || len(subject) > 128 {
		return nil, invalid
	}
	sql := "SELECT audit_no," + auditFields + " FROM pda.src_opr_pdt_audit_f WHERE " + scopeSQL
	args := r.args()
	if actor != "" {
		sql += " AND actor_id=?"
		args = append(args, actor)
	}
	if action != "" {
		sql += " AND action_code=?"
		args = append(args, action)
	}
	if subject != "" {
		sql += " AND subject_id=?"
		args = append(args, subject)
	}
	if raw := p.Get("before"); raw != "" {
		before, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || before <= 0 {
			return nil, invalid
		}
		sql += " AND audit_no<?"
		args = append(args, before)
	}
	rows, err := r.db.QueryContext(r.Context(), r.sql(sql+" ORDER BY audit_no DESC LIMIT 51"), args...)
	if err != nil {
		return nil, unavailable
	}
	defer rows.Close()
	entries := []event{}
	next := ""
	for rows.Next() {
		if len(entries) == size {
			next = entries[size-1].ID
			break
		}
		var e event
		if rows.Scan(&e.ID, &e.Time, &e.Actor, &e.Action, &e.Subject, &e.Target, &e.Revision, &e.Status, &e.Code, &e.Duration, &e.Trace) != nil {
			return nil, unavailable
		}
		entries = append(entries, e)
	}
	if rows.Err() != nil {
		return nil, unavailable
	}
	return row{"entries": entries, "next": next}, nil
}
