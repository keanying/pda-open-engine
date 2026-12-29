/**
 * [INPUT]: 元数据事务、release.Ticket 和不可变上线内容。
 * [OUTPUT]: 按环境查询单据，创建时冻结工作区和清单。审批时只更新单据状态与记录。
 * [POS]: 与目标版本和审计共用调用方事务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/release"
)

func (s *Catalog) Tickets(ctx context.Context, stage string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT record FROM tickets WHERE source=? OR target=? ORDER BY created DESC", stage, stage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		list = append(list, raw)
	}
	return list, rows.Err()
}

func ReadTicket(tx *sql.Tx, key string) (release.Ticket, release.Bundle, error) {
	var t release.Ticket
	var b release.Bundle
	var raw, frozen []byte
	err := tx.QueryRow("SELECT record,bundle FROM tickets WHERE id=?", key).Scan(&raw, &frozen)
	if err == nil {
		err = json.Unmarshal(raw, &t)
	}
	if err == nil {
		err = json.Unmarshal(frozen, &b)
	}
	return t, b, err
}

func InsertTicket(tx *sql.Tx, t release.Ticket, b release.Bundle) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	frozen, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO tickets VALUES(?,?,?,?,?,?,?)", t.ID, t.Source, t.Target, t.Created, t.Status, raw, frozen)
	return err
}

func UpdateTicket(tx *sql.Tx, t release.Ticket) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE tickets SET record=?,status=? WHERE id=?", raw, t.Status, t.ID)
	return err
}
