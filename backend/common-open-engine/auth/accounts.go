/**
 * [INPUT]: 统一身份配置与业务库。离线时使用会话所在的 SQLite 文件。
 * [OUTPUT]: 按身份来源读取账号，按角色边界还原永久授权。建号与初始授权同事务提交。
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
	"strings"
	"time"
)

var errConflict = errors.New("账号已存在或授权已更新，请刷新后重试")

func initLocalAccounts(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS main.src_opr_pds_account_f (
        provider_type TEXT NOT NULL, account_id TEXT NOT NULL, display_name TEXT NOT NULL,
        password_hash BLOB, PRIMARY KEY(provider_type,account_id))`); err != nil {
		return err
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS main.src_opr_pds_access_f (
        provider_type TEXT NOT NULL, account_id TEXT NOT NULL, revision_no INTEGER NOT NULL,
        policy_body BLOB NOT NULL, actor_id TEXT NOT NULL, updated_time INTEGER NOT NULL,
        PRIMARY KEY(provider_type,account_id,revision_no))`)
	if err != nil {
		return err
	}
	return initLocalRequests(db)
}

func (s *Identity) accountSQL(query string) string {
	return s.db.SQL(query, strings.ReplaceAll(query, "pda.src_opr_", "main.src_opr_"))
}

// 角色只给入口和操作能力。数据始终单独授权。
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

const readPolicy = `SELECT p.account_id,COALESCE(a.display_name,''),p.revision_no,p.policy_body
    FROM pda.src_opr_pds_access_f p LEFT JOIN pda.src_opr_pds_account_f a
    ON a.provider_type=p.provider_type AND a.account_id=p.account_id WHERE p.provider_type=? `

func (s *Identity) lookup(ctx context.Context, id string) (Account, error) {
	if !accountID.MatchString(id) {
		return Account{}, nil
	}
	var uid, name string
	var revision int64
	var body []byte
	err := s.db.QueryRowContext(ctx, s.accountSQL(readPolicy+"AND p.account_id=? ORDER BY p.revision_no DESC LIMIT 1"), s.config.Mode, id).Scan(&uid, &name, &revision, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return s.users[id], nil
	}
	if err != nil {
		return Account{}, err
	}
	return s.effective(uid, name, revision, body)
}

// 清单只取每个账号的最新授权。口令哈希仅在校验密码时读取。
func (s *Identity) directory(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, s.accountSQL(readPolicy+`AND p.revision_no=(
        SELECT MAX(r.revision_no) FROM pda.src_opr_pds_access_f r
        WHERE r.provider_type=p.provider_type AND r.account_id=p.account_id) ORDER BY p.account_id`), s.config.Mode)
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
		var id, name string
		var revision int64
		var body []byte
		if err := rows.Scan(&id, &name, &revision, &body); err != nil {
			return nil, err
		}
		u, err := s.effective(id, name, revision, body)
		if err != nil {
			return nil, err
		}
		if i, ok := index[id]; ok {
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

// 版本号参与唯一键。并发提交同一版本时只允许一个写入成功。
func (s *Identity) savePolicy(ctx context.Context, actor string, u Account, create bool, hash []byte) error {
	body, err := json.Marshal(accessPolicy{Roles: u.Roles, Modules: u.Modules, Features: u.Features, Data: u.Data})
	if err != nil {
		return err
	}
	tx, err := s.db.Begin(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if create {
		_, err = tx.ExecContext(ctx, s.accountSQL(`INSERT INTO pda.src_opr_pds_account_f
            (provider_type,account_id,display_name,password_hash) VALUES(?,?,?,?)`), s.config.Mode, u.ID, u.Name, hash)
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
		if _, err = tx.ExecContext(ctx, s.accountSQL("UPDATE "+requestTable+" SET export_body=NULL WHERE provider_type=? AND account_id=? AND revision_no<? AND export_body IS NOT NULL"), s.config.Mode, u.ID, u.Revision); err != nil {
			return err
		}
	}
	return tx.Commit()
}
