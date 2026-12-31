/**
 * [INPUT]: 共享 storage.Tx、已经校验的目标环境、工作区与 domain.Lease。
 * [OUTPUT]: 按环境与工作区过滤租约。合并任务租约和优先级更高的上线锁。过期清理与手动操作只写当前环境的普通租约。
 * [POS]: 接受外层事务，确保一批锁和审计记录同时生效。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"maps"
	"strings"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

// WorkflowIDs 在发放租约前查询已提交的工作流。新任务须在首次提交前领锁。
func WorkflowIDs(db Reader, space, stage string, ids []string) (map[string]bool, error) {
	toSkip := make(map[string]bool)
	if len(ids) == 0 {
		return toSkip, nil
	}
	args := []any{space, stage}
	for _, id := range ids {
		args = append(args, id)
	}
	set := "(?" + strings.Repeat(",?", len(ids)-1) + ")"
	d, err := db.ForStage(stage)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(d.SQL(
		"SELECT object_id FROM pda.src_opr_pdg_object_f WHERE workspace_id=? AND stage_code=? AND object_type='flow' AND object_id IN "+set,
		"SELECT id FROM main.objects WHERE space=? AND stage=? AND kind='flow' AND id IN "+set,
	), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		toSkip[id] = true
	}
	return toSkip, rows.Err()
}

func ReadLeases(db Reader, space, stage string, now int64) (map[string]domain.Lease, error) {
	d, err := db.ForStage(stage)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(d.SQL(
		`SELECT asset_id,owner_id,owner_name,session_id,client_id,lease_token,acquired_time,expire_time
 FROM pda.src_opr_pdg_lease_f l WHERE workspace_id=? AND stage_code=? AND expire_time>?
 AND NOT EXISTS (SELECT 1 FROM pda.src_opr_pdg_object_f f WHERE f.stage_code=l.stage_code AND f.workspace_id=l.workspace_id AND f.object_type='flow' AND f.object_id=l.asset_id)`,
		`SELECT asset,owner,name,session,client,token,since,expires FROM main.leases l WHERE space=? AND stage=? AND expires>?
 AND NOT EXISTS (SELECT 1 FROM main.objects f WHERE f.stage=l.stage AND f.space=l.space AND f.kind='flow' AND f.id=l.asset)`,
	), space, stage, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]domain.Lease{}
	for rows.Next() {
		var v domain.Lease
		if err := rows.Scan(&v.ID, &v.Owner, &v.Name, &v.Session, &v.Client, &v.Token, &v.Since, &v.Expires); err != nil {
			return nil, err
		}
		out[v.ID] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	frozen, err := ReleaseLocks(db, space, stage)
	if err != nil {
		return nil, err
	}
	maps.Copy(out, frozen)
	return out, nil
}

func ExpireLeases(tx *storage.Tx, stage string, now int64) error {
	d, err := tx.ForStage(stage)
	if err != nil {
		return err
	}
	_, err = tx.Exec(d.SQL(
		"DELETE FROM pda.src_opr_pdg_lease_f WHERE stage_code=? AND expire_time<=?",
		"DELETE FROM main.leases WHERE stage=? AND expires<=?",
	), stage, now)
	return err
}

func ReleaseLease(tx *storage.Tx, space, stage, key string) error {
	d, err := tx.ForStage(stage)
	if err != nil {
		return err
	}
	_, err = tx.Exec(d.SQL(
		"DELETE FROM pda.src_opr_pdg_lease_f WHERE workspace_id=? AND stage_code=? AND asset_id=?",
		"DELETE FROM main.leases WHERE space=? AND stage=? AND asset=?",
	), space, stage, key)
	return err
}

func RenewLease(tx *storage.Tx, space, stage string, v domain.Lease) error {
	d, err := tx.ForStage(stage)
	if err != nil {
		return err
	}
	_, err = tx.Exec(d.SQL(
		"UPDATE pda.src_opr_pdg_lease_f SET expire_time=? WHERE workspace_id=? AND stage_code=? AND asset_id=?",
		"UPDATE main.leases SET expires=? WHERE space=? AND stage=? AND asset=?",
	), v.Expires, space, stage, v.ID)
	return err
}

func SaveLease(tx *storage.Tx, space, stage string, v domain.Lease) error {
	d, err := tx.ForStage(stage)
	if err != nil {
		return err
	}
	_, err = tx.Exec(d.SQL(
		`INSERT INTO pda.src_opr_pdg_lease_f(workspace_id,stage_code,asset_id,owner_id,owner_name,session_id,client_id,lease_token,acquired_time,expire_time)
 VALUES(?,?,?,?,?,?,?,?,?,?) AS incoming ON DUPLICATE KEY UPDATE owner_id=incoming.owner_id,owner_name=incoming.owner_name,session_id=incoming.session_id,
 client_id=incoming.client_id,lease_token=incoming.lease_token,acquired_time=incoming.acquired_time,expire_time=incoming.expire_time`,
		"INSERT OR REPLACE INTO main.leases(space,stage,asset,owner,name,session,client,token,since,expires) VALUES(?,?,?,?,?,?,?,?,?,?)",
	),
		space, stage, v.ID, v.Owner, v.Name, v.Session, v.Client, v.Token, v.Since, v.Expires)
	return err
}
