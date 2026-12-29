/**
 * [INPUT]: 业务库、离线库、domain.TaskPolicy 和工作区写事务。
 * [OUTPUT]: 读取最新配置。按版本追加配置并同时记录审计。
 * [POS]: 所有环境共享配置。只有从未保存时才默认全部启用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

type PolicyVersion struct {
	domain.TaskPolicy
	Revision  int    `json:"revision"`
	UpdatedBy string `json:"updatedBy,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
}

func ReadTaskPolicy(db Reader) (PolicyVersion, error) {
	var p PolicyVersion
	rows, err := db.Query(db.SQL(
		"SELECT revision_no,policy_body,actor_id,updated_time FROM pda.src_opr_pds_task_policy_f ORDER BY revision_no DESC LIMIT 1",
		"SELECT revision,body,actor,updated FROM main.task_policy ORDER BY revision DESC LIMIT 1",
	))
	if err != nil {
		return p, err
	}
	defer rows.Close()
	if !rows.Next() {
		return PolicyVersion{TaskPolicy: domain.DefaultTaskPolicy()}, rows.Err()
	}
	var body []byte
	if err = rows.Scan(&p.Revision, &body, &p.UpdatedBy, &p.UpdatedAt); err != nil {
		return p, err
	}
	if err = json.Unmarshal(body, &p.TaskPolicy); err != nil {
		return p, err
	}
	return p, p.Validate()
}

func SaveTaskPolicy(tx *storage.Tx, old PolicyVersion, next domain.TaskPolicy, user string) (PolicyVersion, error) {
	detail := old.Changes(next)
	if detail == "" {
		return old, nil
	}
	p := PolicyVersion{TaskPolicy: next, Revision: old.Revision + 1, UpdatedBy: user, UpdatedAt: time.Now().UnixMilli()}
	body, err := json.Marshal(next)
	if err != nil {
		return p, err
	}
	_, err = tx.Exec(tx.SQL(
		"INSERT INTO pda.src_opr_pds_task_policy_f(revision_no,policy_body,actor_id,updated_time) VALUES(?,?,?,?)",
		"INSERT INTO main.task_policy(revision,body,actor,updated) VALUES(?,?,?,?)",
	), p.Revision, body, user, p.UpdatedAt)
	if err != nil {
		return p, err
	}
	return p, Audit(tx, user, "global", fmt.Sprintf("新建开发任务 v%d", p.Revision), "taskPolicy.update", detail)
}
