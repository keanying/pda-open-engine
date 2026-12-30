/**
 * [INPUT]: 上线单状态和来源版本。历史单缺少锁定清单时读取原工作区快照。
 * [OUTPUT]: ReleaseLocks 按来源环境与工作区返回待审批和待发布单的上线锁。存量单按来源版本重建范围。
 * [POS]: 单据状态是上线锁的依据。读取时覆盖普通租约，不读上线包或返回代码。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
)

// 兼容无锁定清单的在途单。原版本缺失时按当前工作区保护仍存在的成员。
func ensureEditScope(db Reader, space string, t *release.Ticket) error {
	if t.EditScope != nil {
		return nil
	}
	body, err := VersionBody(db, t.Source, space, t.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		current, readErr := Head(db, t.Source)
		if readErr != nil {
			return readErr
		}
		body = current.Workspace
	} else if err != nil {
		return err
	}
	t.EditScope, err = release.FreezeScope(domain.Project{Summary: domain.Summary{ID: space}, Workspace: body}, t.Selection)
	return err
}

func ReleaseLocks(db Reader, space, stage string) (map[string]domain.Lease, error) {
	rows, err := db.Query(db.SQL(
		"SELECT ticket_body FROM pda.src_opr_pdg_release_f WHERE source_code=? AND ticket_status IN ('pending','approved') ORDER BY created_time,ticket_id",
		"SELECT record FROM main.tickets WHERE source=? AND status IN ('pending','approved') ORDER BY created,id",
	), stage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var active []release.Ticket
	for rows.Next() {
		var raw []byte
		var t release.Ticket
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &t); err != nil {
			return nil, err
		}
		if t.LocksDevelopment() && (t.EditScope == nil || t.EditScope.Workspace == space) {
			active = append(active, t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 读完结果集后再查历史版本，避免在同一事务中交叉读取。
	locks := map[string]domain.Lease{}
	for _, t := range active {
		if err := ensureEditScope(db, space, &t); err != nil {
			return nil, err
		}
		for _, id := range t.EditScope.IDs {
			// 多张旧单重叠时，先展示最早一张。它结束后其余单继续保护同一对象。
			if _, exists := locks[id]; !exists {
				locks[id] = domain.Lease{ID: id, Owner: t.Applicant, Name: t.Name, Since: t.Created,
					ReleaseID: t.ID, ReleaseStatus: t.Status}
			}
		}
	}
	return locks, nil
}
