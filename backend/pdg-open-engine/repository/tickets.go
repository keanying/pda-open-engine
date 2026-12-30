/**
 * [INPUT]: storage.Tx 提供业务库事务。元数据事务、release.Ticket 和不可变上线内容。
 * [OUTPUT]: 按操作环境或当前提交账号读取结构化单据，创建时冻结工作区和清单。审批时只更新单据状态与记录。
 * [POS]: 与目标版本和审计共用调用方事务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"context"
	"encoding/json"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/release"
)

func (s *Catalog) Tickets(ctx context.Context, stage string) ([]release.Ticket, error) {
	return s.queryTickets(ctx, s.DB.SQL(
		"SELECT ticket_body FROM pda.src_opr_pdg_release_f WHERE source_code=? OR target_code=? ORDER BY created_time DESC,ticket_id",
		"SELECT record FROM main.tickets WHERE source=? OR target=? ORDER BY created DESC",
	), stage, stage)
}

// MyTickets 直接按提交账号取单。同一张单涉及两个环境，只返回一次。
func (s *Catalog) MyTickets(ctx context.Context, owner string) ([]release.Ticket, error) {
	return s.queryTickets(ctx, s.DB.SQL(
		"SELECT ticket_body FROM pda.src_opr_pdg_release_f WHERE JSON_UNQUOTE(JSON_EXTRACT(CONVERT(ticket_body USING utf8mb4), '$.applicant'))=? ORDER BY created_time DESC,ticket_id",
		"SELECT record FROM main.tickets WHERE json_extract(CAST(record AS TEXT), '$.applicant')=? ORDER BY created DESC,id",
	), owner)
}

func (s *Catalog) queryTickets(ctx context.Context, query string, args ...any) ([]release.Ticket, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []release.Ticket{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var t release.Ticket
		if err := json.Unmarshal(raw, &t); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func ReadTicket(tx *storage.Tx, key string) (release.Ticket, release.Bundle, error) {
	var t release.Ticket
	var b release.Bundle
	var raw, frozen []byte
	err := tx.QueryRow(tx.SQL(
		"SELECT ticket_body,bundle_body FROM pda.src_opr_pdg_release_f WHERE ticket_id=?",
		"SELECT record,bundle FROM main.tickets WHERE id=?",
	), key).Scan(&raw, &frozen)
	if err == nil {
		err = json.Unmarshal(raw, &t)
	}
	if err == nil {
		err = json.Unmarshal(frozen, &b)
	}
	return t, b, err
}

func InsertTicket(tx *storage.Tx, t release.Ticket, b release.Bundle) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	frozen, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = tx.Exec(tx.SQL(
		"INSERT INTO pda.src_opr_pdg_release_f(ticket_id,source_code,target_code,created_time,ticket_status,ticket_body,bundle_body) VALUES(?,?,?,?,?,?,?)",
		"INSERT INTO main.tickets VALUES(?,?,?,?,?,?,?)",
	), t.ID, t.Source, t.Target, t.Created, t.Status, raw, frozen)
	return err
}

func UpdateTicket(tx *storage.Tx, t release.Ticket) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = tx.Exec(tx.SQL(
		"UPDATE pda.src_opr_pdg_release_f SET ticket_body=?,ticket_status=? WHERE ticket_id=?",
		"UPDATE main.tickets SET record=?,status=? WHERE id=?",
	), raw, t.Status, t.ID)
	return err
}
