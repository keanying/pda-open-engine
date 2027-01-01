/**
 * [INPUT]: 已启用的服务器环境、同源请求头及全局登录目录。
 * [OUTPUT]: 为每个环境绑定独立的授权库连接。初始化离线授权、申请和审计表。拒绝未知环境。
 * [POS]: 会话、账号、角色和密码失败计数全站共享。授权、审批和导出清理按环境独立。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"errors"
	"net/http"
	"strings"

	"pda-open-engine/backend/common-open-engine/records"
)

const stageHeader = "X-PDA-Environment"

func (root *Identity) bindEnvironments() (*Identity, error) {
	root.environments = make(map[string]*Identity)
	for i, stage := range root.config.Stages {
		d, err := root.db.In(stage)
		if err != nil {
			root.Close()
			return nil, err
		}
		s := root
		if i > 0 {
			s = &Identity{db: root.db, config: root.config, users: root.users, hashes: root.hashes,
				gateway: root.gateway, mu: root.mu, failures: root.failures, environments: root.environments}
		}
		s.stage, s.policyDB = stage, d
		root.environments[stage] = s
	}
	if !root.db.IsMySQL() {
		if err := records.InitLocal(root.db); err != nil {
			root.Close()
			return nil, err
		}
		if err := root.initLocalAccounts(); err != nil {
			root.Close()
			return nil, err
		}
	}
	return root, nil
}

func (s *Identity) environment(w http.ResponseWriter, r *http.Request) (*Identity, bool) {
	stage := s.stage
	values := r.Header.Values(stageHeader)
	if len(values) > 0 {
		stage = values[0]
	}
	selected, ok := s.environments[stage]
	if !ok || len(values) > 1 {
		http.Error(w, "环境未启用或请求头无效，请刷新页面", http.StatusBadRequest)
		return nil, false
	}
	r.Header.Set(stageHeader, stage)
	w.Header().Set(stageHeader, stage)
	w.Header().Add("Vary", stageHeader)
	return selected, true
}

// 只有当前库的授权和申请参与查询。账号、角色始终指向平台库。
func (s *Identity) accountSQL(query string) string {
	if s.db.IsMySQL() {
		return s.policyDB.SQL(strings.NewReplacer(
			"pda.src_opr_pds_account_f", "platform.src_opr_pds_account_f",
			"pda.src_opr_pds_role_f", "platform.src_opr_pds_role_f").Replace(query), "")
	}
	// 离线共用会话文件。开发沿用旧授权表，申请按原归属迁入各环境表。
	sql := strings.ReplaceAll(query, "pda.src_opr_", "main.src_opr_")
	if s.stage != "dev" {
		sql = strings.ReplaceAll(sql, "src_opr_pds_access_f", "src_opr_pds_access_"+s.stage+"_f")
	}
	return strings.ReplaceAll(sql, "src_opr_pds_request_f", s.localRequestTable())
}

func (s *Identity) initLocalAccounts() error {
	if err := s.initLocalAudit(); err != nil {
		return err
	}
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS main.src_opr_pds_account_f (
 provider_type TEXT NOT NULL, account_id TEXT NOT NULL, display_name TEXT NOT NULL,
 password_hash BLOB, PRIMARY KEY(provider_type,account_id));
 CREATE TABLE IF NOT EXISTS main.src_opr_pds_role_f (
 provider_type TEXT NOT NULL,account_id TEXT NOT NULL,role_code TEXT NOT NULL,
 role_revision INTEGER NOT NULL,last_revision INTEGER NOT NULL, actor_id TEXT NOT NULL,
 updated_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,PRIMARY KEY(provider_type,account_id))`); err != nil {
		return err
	}
	const policy = `CREATE TABLE IF NOT EXISTS pda.src_opr_pds_access_f (
 provider_type TEXT NOT NULL, account_id TEXT NOT NULL, revision_no INTEGER NOT NULL,
 policy_body BLOB NOT NULL, actor_id TEXT NOT NULL, updated_time INTEGER NOT NULL,
 PRIMARY KEY(provider_type,account_id,revision_no))`
	// 先保留旧版单库的授权，确保预发担任开发端时也能恢复全站账号。
	if _, err := s.db.Exec(strings.ReplaceAll(policy, "pda.", "main.")); err != nil {
		return err
	}
	for _, env := range s.environments {
		if _, err := s.db.Exec(env.accountSQL(policy)); err != nil {
			return err
		}
		if err := env.initLocalRequests(); err != nil {
			return err
		}
	}
	_, err := s.db.Exec(`INSERT OR IGNORE INTO main.src_opr_pds_role_f(provider_type,account_id,role_code,role_revision,last_revision,actor_id)
 SELECT a.provider_type,a.account_id,json_extract(CAST(p.policy_body AS TEXT),'$.roles[0]'),p.revision_no,p.revision_no,'migration'
 FROM main.src_opr_pds_account_f a JOIN main.src_opr_pds_access_f p ON p.account_id=a.account_id AND p.provider_type=a.provider_type
 WHERE p.revision_no=(SELECT MAX(revision_no) FROM main.src_opr_pds_access_f v WHERE v.account_id=a.account_id AND v.provider_type=a.provider_type)`)
	if err != nil {
		return errors.New("无法恢复旧版账号基础角色: " + err.Error())
	}
	return nil
}
