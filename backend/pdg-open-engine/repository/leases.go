/**
 * [INPUT]: 元数据事务、工作区、目标环境和 domain.Lease。
 * [OUTPUT]: 读取占锁摘要，执行过期清理、抢占、续期和释放。
 * [POS]: 接受外层事务，确保一批锁和审计记录同时生效。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
)

func ReadLeases(db Reader, space, stage string, now int64) (map[string]domain.Lease, error) {
	rows, err := db.Query("SELECT asset,owner,name,session,client,token,since,expires FROM leases WHERE space=? AND stage=? AND expires>?", space, stage, now)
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
	return out, rows.Err()
}

// 轮询只取当前工作区标识和版本，避免每个窗口反复加载代码、查询和运维内容。
func (s *Catalog) LockSummary(tx *sql.Tx, stage string) (domain.Summary, error) {
	var info domain.Summary
	var raw []byte
	err := tx.QueryRow("SELECT summary FROM catalog WHERE stage=? ORDER BY (id=?) DESC,rowid LIMIT 1", stage, s.Initial.ID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.WorkspaceRows(nil)[0].Summary, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &info)
	}
	return info, err
}

func ExpireLeases(tx *sql.Tx, now int64) error {
	_, err := tx.Exec("DELETE FROM leases WHERE expires<=?", now)
	return err
}

func ReleaseLease(tx *sql.Tx, space, stage, key string) error {
	_, err := tx.Exec("DELETE FROM leases WHERE space=? AND stage=? AND asset=?", space, stage, key)
	return err
}

func RenewLease(tx *sql.Tx, space, stage string, v domain.Lease) error {
	_, err := tx.Exec("UPDATE leases SET expires=? WHERE space=? AND stage=? AND asset=?", v.Expires, space, stage, v.ID)
	return err
}

func SaveLease(tx *sql.Tx, space, stage string, v domain.Lease) error {
	_, err := tx.Exec("INSERT OR REPLACE INTO leases(space,stage,asset,owner,name,session,client,token,since,expires) VALUES(?,?,?,?,?,?,?,?,?,?)",
		space, stage, v.ID, v.Owner, v.Name, v.Session, v.Client, v.Token, v.Since, v.Expires)
	return err
}
