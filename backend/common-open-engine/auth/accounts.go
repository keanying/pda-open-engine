/**
 * [INPUT]: 统一账号目录、平台角色与环境授权库。离线使用会话所在的 SQLite 文件。
 * [OUTPUT]: 全站读取账号与角色，仅从当前环境还原永久授权。建号与初始授权同事务提交。
 * [POS]: 账号存储层。配置提供预置账号，PDS 维护新增账号与授权历史。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"pda-open-engine/backend/common-open-engine/storage"
)

var errConflict = errors.New("账号已存在或授权已更新，请刷新后重试")

func configured(u Account) Account {
	role, spec, _ := profile(u.Roles)
	u.Roles = []string{role}
	u.Modules = slices.Clone(spec.Modules)
	u.Features = slices.Clone(spec.Features)
	u.Data = emptyData()
	return u
}

func (s *Identity) effective(id, name string, revision int64, body []byte) (Account, error) {
	u, known := s.users[id]
	if !known && name == "" {
		return Account{}, nil
	}
	var policy accessPolicy
	if err := json.Unmarshal(body, &policy); err != nil {
		return Account{}, err
	}
	if !known {
		u = Account{ID: id, Name: name, Managed: true, Roles: policy.Roles}
	} else if role, _, _ := profile(policy.Roles); role != u.Roles[0] {
		// 身份配置变更后，旧角色的快照和数据授权不能继承到新角色。
		u.Revision = revision
		return u, nil
	}
	if err := policy.restore(u); err != nil {
		return Account{}, err
	}
	u.Revision, u.Modules, u.Data, u.Features, u.Roles = revision, policy.Modules, policy.Data, policy.Features, policy.Roles
	return u, nil
}

// 角色变更是全站撤权边界。当前环境没有新授权时，只使用角色模板，不继承其他库的业务权限。
func (s *Identity) readPolicy(id string) (string, []any) {
	q := `SELECT p.account_id AS account_id,COALESCE(a.display_name,''),p.revision_no,p.policy_body,COALESCE(g.role_code,'')
    FROM pda.src_opr_pds_access_f p
    LEFT JOIN pda.src_opr_pds_account_f a ON a.provider_type=p.provider_type AND a.account_id=p.account_id
    LEFT JOIN pda.src_opr_pds_role_f g ON g.provider_type=p.provider_type AND g.account_id=p.account_id
    WHERE p.provider_type=? AND p.revision_no>=COALESCE(g.role_revision,0) AND p.revision_no=(
        SELECT MAX(v.revision_no) FROM pda.src_opr_pds_access_f v
        WHERE v.provider_type=p.provider_type AND v.account_id=p.account_id)`
	args := []any{s.config.Mode}
	if id != "" {
		q += " AND p.account_id=?"
		args = append(args, id)
	}
	q += ` UNION ALL SELECT g.account_id,a.display_name,g.role_revision,NULL,g.role_code
    FROM pda.src_opr_pds_role_f g JOIN pda.src_opr_pds_account_f a
    ON g.provider_type=a.provider_type AND g.account_id=a.account_id
    WHERE g.provider_type=? AND NOT EXISTS(
        SELECT 1 FROM pda.src_opr_pds_access_f v WHERE v.provider_type=g.provider_type
        AND v.account_id=g.account_id AND v.revision_no>=g.role_revision)`
	args = append(args, s.config.Mode)
	if id != "" {
		q += " AND g.account_id=?"
		args = append(args, id)
	} else {
		q += " ORDER BY account_id"
	}
	return s.accountSQL(q), args
}

func (s *Identity) readAccount(row interface{ Scan(...any) error }) (Account, error) {
	var id, name, role string
	var revision int64
	var body []byte
	if err := row.Scan(&id, &name, &revision, &body, &role); err != nil {
		return Account{}, err
	}
	if body != nil {
		return s.effective(id, name, revision, body)
	}
	if u, ok := s.users[id]; ok {
		u.Revision = revision
		return u, nil
	}
	if _, _, ok := profile([]string{role}); !ok {
		return Account{}, errors.New("平台账号基础角色无效")
	}
	return configured(Account{ID: id, Name: name, Managed: true, Revision: revision, Roles: []string{role}}), nil
}

func (s *Identity) lookup(ctx context.Context, id string) (Account, error) {
	if !accountID.MatchString(id) {
		return Account{}, nil
	}
	q, args := s.readPolicy(id)
	u, err := s.readAccount(s.db.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return s.users[id], nil
	}
	return u, err
}

// 清单只取每个账号的最新授权。口令哈希仅在校验密码时读取。
func (s *Identity) directory(ctx context.Context) ([]Account, error) {
	q, args := s.readPolicy("")
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]Account, 0, len(s.users))
	index := map[string]int{}
	for _, base := range s.config.Users {
		index[base.ID] = len(users)
		users = append(users, s.users[base.ID])
	}
	for rows.Next() {
		u, err := s.readAccount(rows)
		if err != nil {
			return nil, err
		}
		if i, ok := index[u.ID]; ok {
			users[i] = u
		} else if u.ID != "" {
			users = append(users, u)
		}
	}
	return users, rows.Err()
}

func (s *Identity) passwordHash(ctx context.Context, u Account) ([]byte, error) {
	if !u.Managed || s.config.Mode != "platform" {
		return s.hashes[u.ID], nil
	}
	var hash []byte
	err := s.db.QueryRowContext(ctx, s.accountSQL("SELECT password_hash FROM pda.src_opr_pds_account_f WHERE provider_type=? AND account_id=?"), s.config.Mode, u.ID).Scan(&hash)
	return hash, err
}

// 公共库按账号分配版本。同角色的其他环境不需要刷新，变更基础角色则全站失效。
func (s *Identity) allocate(ctx context.Context, tx *storage.Tx, actor string, u *Account) (bool, error) {
	q := s.accountSQL("SELECT role_code,role_revision,last_revision FROM pda.src_opr_pds_role_f WHERE provider_type=? AND account_id=?")
	if tx.IsMySQL() {
		q += " FOR UPDATE"
	}
	var role string
	var base, last, local int64
	if err := tx.QueryRowContext(ctx, q, s.config.Mode, u.ID).Scan(&role, &base, &last); err != nil {
		return false, err
	}
	err := tx.QueryRowContext(ctx, s.accountSQL("SELECT COALESCE(MAX(revision_no),0) FROM pda.src_opr_pds_access_f WHERE provider_type=? AND account_id=?"), s.config.Mode, u.ID).Scan(&local)
	if err != nil {
		return false, err
	}
	if max(local, base) != u.Revision-1 {
		return false, errConflict
	}
	u.Revision = last + 1
	changed := u.Roles[0] != role
	if changed {
		_, err = tx.ExecContext(ctx, s.accountSQL(`UPDATE pda.src_opr_pds_role_f SET last_revision=?,role_revision=?,role_code=?,actor_id=?,updated_time=CURRENT_TIMESTAMP WHERE provider_type=? AND account_id=?`), u.Revision, u.Revision, u.Roles[0], actor, s.config.Mode, u.ID)
	} else {
		_, err = tx.ExecContext(ctx, s.accountSQL("UPDATE pda.src_opr_pds_role_f SET last_revision=? WHERE provider_type=? AND account_id=?"), u.Revision, s.config.Mode, u.ID)
	}
	return changed, err
}

func (s *Identity) savePolicy(ctx context.Context, actor string, u *Account, create bool, hash []byte) error {
	body, err := json.Marshal(accessPolicy{Roles: u.Roles, Modules: u.Modules, Features: u.Features, Data: u.Data})
	if err != nil {
		return err
	}
	tx, err := s.db.Begin(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	changed := false
	if create {
		_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_account_f
            (provider_type,account_id,display_name,password_hash) VALUES(?,?,?,?)`), s.config.Mode, u.ID, u.Name, hash)
		if err == nil {
			_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_role_f(provider_type,account_id,role_code,role_revision,last_revision,actor_id) VALUES(?,?,?,1,1,?)`), s.config.Mode, u.ID, u.Roles[0], actor)
		}
	} else if u.Managed {
		changed, err = s.allocate(ctx, tx, actor, u)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_access_f
            (provider_type,account_id,revision_no,policy_body,actor_id,updated_time) VALUES(?,?,?,?,?,?)`),
			s.config.Mode, u.ID, u.Revision, body, actor, time.Now().UnixMilli())
	}
	if err != nil {
		tx.Rollback()
		if now, check := s.lookup(ctx, u.ID); check == nil && now.Revision >= u.Revision {
			return errConflict
		}
		return err
	}
	// 撤权后清除该账号旧版本的导出内容。保留单据供审计。
	if !create {
		for _, stage := range s.config.Stages {
			if !changed && stage != s.stage {
				continue
			}
			env := s.environments[stage]
			if _, err = tx.ExecContext(ctx, env.accountSQL("UPDATE "+requestTable+" SET export_body=NULL WHERE provider_type=? AND account_id=? AND revision_no<? AND export_body IS NOT NULL"), s.config.Mode, u.ID, u.Revision); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
