/**
 * [INPUT]: 现有 PDG 审计表、服务端授权的账号范围、动作和游标。
 * [OUTPUT]: 按流水号倒序返回当前环境及全局操作摘要。仅任务配置允许显示变更内容。
 * [POS]: PDS 访问审计的数据边界。禁止读取云端回执或脚本正文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import "strconv"

type AuditEntry struct {
	ID      string `json:"id"`
	At      int64  `json:"at"`
	Actor   string `json:"actor"`
	Stage   string `json:"stage"`
	Subject string `json:"subject"`
	Action  string `json:"action"`
	Detail  string `json:"detail,omitempty"`
}

type AuditPage struct {
	Entries []AuditEntry `json:"entries"`
	Next    string       `json:"next,omitempty"`
}

func ReadAudit(db Reader, actor, action string, before int64, stage ...string) (AuditPage, error) {
	const size = 50
	out := AuditPage{Entries: []AuditEntry{}}
	seq := db.SQL("audit_no", "seq")
	query := db.SQL(
		"SELECT audit_no,action_time,actor_id,stage_code,subject_id,action_code,CASE WHEN action_code='taskPolicy.update' THEN action_detail ELSE '' END FROM pda.src_opr_pdg_audit_f WHERE 1=1",
		"SELECT seq,at,actor,stage,subject,action,CASE WHEN action='taskPolicy.update' THEN detail ELSE '' END FROM main.audit WHERE 1=1",
	)
	var args []any
	if len(stage) > 0 {
		query += " AND " + db.SQL("stage_code", "stage") + " IN (?, 'global')"
		args = append(args, stage[0])
	}
	if actor != "" {
		query += " AND " + db.SQL("actor_id", "actor") + "=?"
		args = append(args, actor)
	}
	if action != "" {
		query += " AND " + db.SQL("action_code", "action") + "=?"
		args = append(args, action)
	}
	if before > 0 {
		query += " AND " + seq + "<?"
		args = append(args, before)
	}
	query += " ORDER BY " + seq + " DESC LIMIT ?"
	rows, err := db.Query(query, append(args, size+1)...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(out.Entries) == size {
			out.Next = out.Entries[size-1].ID
			break
		}
		var item AuditEntry
		var id int64
		if err = rows.Scan(&id, &item.At, &item.Actor, &item.Stage, &item.Subject, &item.Action, &item.Detail); err != nil {
			return out, err
		}
		item.ID = strconv.FormatInt(id, 10)
		out.Entries = append(out.Entries, item)
	}
	return out, rows.Err()
}
