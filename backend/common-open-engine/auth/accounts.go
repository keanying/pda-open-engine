/**
 * [INPUT]: 统一账号目录、平台角色、请求内的授权目录与环境授权库。离线使用会话所在的 SQLite 文件。
 * [OUTPUT]: 预置和托管账号共用角色默认数据范围。分两次批量查询账号角色和环境授权。建号与初始授权同事务提交。
 * [POS]: 账号存储层。配置提供预置账号，PDS 维护新增账号与授权历史。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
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
	u.Data = spec.dataAccess()
	return u
}

func (s *Identity) effective(ctx context.Context, id, name string, revision int64, body []byte) (Account, error) {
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
	if err := policy.restore(u, s.catalog(ctx)); err != nil {
		return Account{}, err
	}
	u.Revision, u.Modules, u.Data, u.Features, u.Roles = revision, policy.Modules, policy.Data, policy.Features, policy.Roles
	return u, nil
}

// 环境快照先读，随后按公共库的角色版本排除旧授权。全量目录也只查两次。
type snapshot struct {
	revision int64
	body     []byte
}

func (s *Identity) policies(ctx context.Context, id string) (map[string]snapshot, error) {
	q := `SELECT p.account_id,p.revision_no,p.policy_body FROM pda.src_opr_pds_access_f p
 WHERE p.provider_type=? AND p.revision_no=(SELECT MAX(v.revision_no) FROM pda.src_opr_pds_access_f v
 WHERE v.provider_type=p.provider_type AND v.account_id=p.account_id)`
	args := []any{s.config.Mode}
	if id != "" {
		q += " AND p.account_id=?"
		args = append(args, id)
	}
	rows, err := s.policyDB.QueryContext(ctx, s.accountSQL(q), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]snapshot{}
	for rows.Next() {
		var key string
		var p snapshot
		if err = rows.Scan(&key, &p.revision, &p.body); err != nil {
			return nil, err
		}
		out[key] = p
	}
	return out, rows.Err()
}

func (s *Identity) readAccounts(ctx context.Context, id string) ([]Account, error) {
	policies, err := s.policies(ctx, id)
	if err != nil {
		return nil, err
	}
	users := make([]Account, 0)
	for _, base := range s.config.Users {
		if id != "" && id != base.ID {
			continue
		}
		user := s.users[base.ID]
		if p, ok := policies[base.ID]; ok {
			user, err = s.effective(ctx, base.ID, "", p.revision, p.body)
			if err != nil {
				return nil, err
			}
		}
		users = append(users, user)
	}
	if id != "" && len(users) > 0 {
		return users, nil
	}
	q := `SELECT g.account_id,a.display_name,g.role_code,g.role_revision,g.last_revision
 FROM pda.src_opr_pds_role_f g JOIN pda.src_opr_pds_account_f a
 ON a.provider_type=g.provider_type AND a.account_id=g.account_id WHERE g.provider_type=?`
	args := []any{s.config.Mode}
	if id != "" {
		q += " AND g.account_id=?"
		args = append(args, id)
	}
	rows, err := s.db.QueryContext(ctx, s.accountSQL(q+" ORDER BY g.account_id"), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, name, role string
		var revision, last int64
		if err = rows.Scan(&key, &name, &role, &revision, &last); err != nil {
			return nil, err
		}
		if _, ok := s.users[key]; ok {
			continue
		}
		if _, _, ok := profile([]string{role}); !ok {
			return nil, errors.New("平台账号基础角色无效")
		}
		user := configured(Account{ID: key, Name: name, Managed: true, Revision: revision, Roles: []string{role}})
		if p, ok := policies[key]; ok && p.revision >= revision {
			user, err = s.effective(ctx, key, name, p.revision, p.body)
			if err != nil {
				return nil, err
			}
			if p.revision > last || !slices.Equal(user.Roles, []string{role}) {
				return nil, errors.New("环境授权与公共库角色版本不一致")
			}
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Identity) lookup(ctx context.Context, id string) (Account, error) {
	if !accountID.MatchString(id) {
		return Account{}, nil
	}
	users, err := s.readAccounts(ctx, id)
	if err != nil || len(users) == 0 {
		return Account{}, err
	}
	return users[0], nil
}

func (s *Identity) directory(ctx context.Context) ([]Account, error) { return s.readAccounts(ctx, "") }

func (s *Identity) passwordHash(ctx context.Context, u Account) ([]byte, error) {
	if !u.Managed || s.config.Mode != "platform" {
		return s.hashes[u.ID], nil
	}
	var hash []byte
	err := s.db.QueryRowContext(ctx, s.accountSQL("SELECT password_hash FROM pda.src_opr_pds_account_f WHERE provider_type=? AND account_id=?"), s.config.Mode, u.ID).Scan(&hash)
	return hash, err
}

// 公共库按账号分配版本。同角色的其他环境不需要刷新，变更基础角色则全站失效。
func (s *Identity) allocate(ctx context.Context, tx, localTx *storage.Tx, actor string, u *Account) (bool, error) {
	q := s.accountSQL("SELECT role_code,role_revision,last_revision FROM pda.src_opr_pds_role_f WHERE provider_type=? AND account_id=?")
	if tx.IsMySQL() {
		q += " FOR UPDATE"
	}
	var role string
	var base, last, local int64
	if err := tx.QueryRowContext(ctx, q, s.config.Mode, u.ID).Scan(&role, &base, &last); err != nil {
		return false, err
	}
	err := localTx.QueryRowContext(ctx, s.accountSQL("SELECT COALESCE(MAX(revision_no),0) FROM pda.src_opr_pds_access_f WHERE provider_type=? AND account_id=?"), s.config.Mode, u.ID).Scan(&local)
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
	localTx, err := tx.In(s.stage)
	if err != nil {
		return err
	}
	changed := false
	if create {
		_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_account_f
            (provider_type,account_id,display_name,password_hash) VALUES(?,?,?,?)`), s.config.Mode, u.ID, u.Name, hash)
		if err == nil {
			_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_role_f(provider_type,account_id,role_code,role_revision,last_revision,actor_id) VALUES(?,?,?,1,1,?)`), s.config.Mode, u.ID, u.Roles[0], actor)
		}
	} else if u.Managed {
		changed, err = s.allocate(ctx, tx, localTx, actor, u)
	}
	if err == nil {
		_, err = localTx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_access_f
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
			target, err := tx.In(stage)
			if err != nil {
				return err
			}
			if _, err = target.ExecContext(ctx, env.accountSQL("UPDATE "+requestTable+" SET export_body=NULL WHERE provider_type=? AND account_id=? AND revision_no<? AND export_body IS NOT NULL"), s.config.Mode, u.ID, u.Revision); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
