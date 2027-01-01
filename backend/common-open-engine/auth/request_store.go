/**
 * [INPUT]: 当前环境的 MySQL 连接池或 SQLite 申请分表、身份来源、请求内的环境授权目录与申请范围。
 * [OUTPUT]: 读取本人和分类待办，按唯一键防重，用旧状态保护审批与回收。限频清理过期导出。
 * [POS]: 首次分表时保留旧库，按运维目标分配历史申请。查询结果与单据信息分列，只有下载路径读取内容。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var errDuplicate = errors.New("同一范围已有申请或有效授权，请刷新后查看")

func (s *Identity) localRequestTable() string {
	return "src_opr_pds_request_" + s.stage + "_f"
}

func (s *Identity) initLocalRequests() error {
	tx, err := s.policyDB.Begin(context.Background(), true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existing, legacy bool
	const exists = "SELECT EXISTS(SELECT 1 FROM main.sqlite_schema WHERE type='table' AND name=?)"
	if err = tx.QueryRow(exists, s.localRequestTable()).Scan(&existing); err != nil || existing {
		return err
	}
	if err = tx.QueryRow(exists, "src_opr_pds_request_f").Scan(&legacy); err != nil {
		return err
	}
	_, err = tx.Exec(s.accountSQL(`CREATE TABLE IF NOT EXISTS pda.src_opr_pds_request_f (
 provider_type TEXT NOT NULL,request_id TEXT NOT NULL,account_id TEXT NOT NULL,
 revision_no INTEGER NOT NULL,request_type TEXT NOT NULL,claim_key TEXT,
 request_state TEXT NOT NULL,request_body BLOB NOT NULL,created_time INTEGER NOT NULL,
 expire_time INTEGER NOT NULL,export_body BLOB,PRIMARY KEY(provider_type,request_id),
 UNIQUE(provider_type,account_id,revision_no,claim_key))`))
	if err != nil {
		return err
	}
	if legacy {
		const columns = "provider_type,request_id,account_id,revision_no,request_type,claim_key,request_state,request_body,created_time,expire_time,export_body"
		q := s.accountSQL("INSERT INTO "+requestTable+"("+columns+")") +
			" SELECT " + columns + ` FROM main.src_opr_pds_request_f WHERE
			CASE WHEN request_type='ops' THEN json_extract(CAST(request_body AS TEXT),'$.asset') ELSE 'dev' END=?`
		if _, err = tx.Exec(q, s.stage); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const requestTable = "pda.src_opr_pds_request_f"
const requestWhere = " FROM " + requestTable + " WHERE provider_type=? "

func (s *Identity) readRequests(ctx context.Context, filter string, args ...any) ([]application, error) {
	rows, err := s.policyDB.QueryContext(ctx, s.accountSQL("SELECT request_body"+requestWhere+filter), append([]any{s.config.Mode}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []application{}
	for rows.Next() {
		var raw []byte
		var a application
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *Identity) withGrants(ctx context.Context, u Account) (Account, error) {
	if u.ID == "" {
		return u, nil
	}
	now := time.Now().UnixMilli()
	list, err := s.readRequests(ctx, `AND account_id=? AND revision_no=? AND request_state='approved'
 AND expire_time>? AND request_type<>'export' ORDER BY request_id`, u.ID, u.Revision, now)
	if err != nil {
		return Account{}, err
	}
	u = applyGrants(u, list, now)
	s.catalog(ctx).restrict(u.Data)
	return u, nil
}

func (s *Identity) liveAccount(ctx context.Context, id string) (Account, error) {
	u, err := s.lookup(ctx, id)
	if err != nil {
		return Account{}, err
	}
	return s.withGrants(ctx, u)
}

// 提交时锁定申请人和授权版本。唯一键在驳回、撤回、回收或到期后释放。
func (s *Identity) submitRequest(ctx context.Context, u Account, a application, file []byte) (application, error) {
	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return a, err
	}
	now := time.Now().UnixMilli()
	a.ID = hex.EncodeToString(key[:])
	a.Owner, a.Name, a.Role, a.Revision = u.ID, u.Name, u.Roles[0], u.Revision
	a.State, a.Created = "pending", now
	a.Trail = []decision{{Action: "submit", Actor: u.ID, Name: u.Name, Time: now}}
	if a.Kind == "export" {
		a.Until = now + 7*dayMillis
	}
	raw, err := json.Marshal(a)
	if err != nil {
		return a, err
	}
	claim := a.Kind + ":" + a.Asset
	mode := s.config.Mode
	tx, err := s.policyDB.Begin(ctx, true)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, s.accountSQL("UPDATE "+requestTable+` SET claim_key=NULL,export_body=NULL
 WHERE provider_type=? AND account_id=? AND revision_no=? AND claim_key=? AND expire_time>0 AND expire_time<=?`),
		mode, u.ID, u.Revision, claim, now)
	if err != nil {
		return a, err
	}
	_, err = tx.ExecContext(ctx, s.accountSQL("INSERT INTO "+requestTable+`
 (provider_type,request_id,account_id,revision_no,request_type,claim_key,request_state,request_body,created_time,expire_time,export_body)
 VALUES(?,?,?,?,?,?,?,?,?,?,?)`), mode, a.ID, u.ID, u.Revision, a.Kind, claim, a.State, raw, now, a.Until, file)
	if err != nil {
		tx.Rollback()
		var exists int
		if check := s.policyDB.QueryRowContext(ctx, s.accountSQL("SELECT 1"+requestWhere+"AND account_id=? AND revision_no=? AND claim_key=?"), mode, u.ID, u.Revision, claim).Scan(&exists); check == nil {
			return a, errDuplicate
		}
		return a, err
	}
	return a, tx.Commit()
}

func (s *Identity) writeDecision(ctx context.Context, a application, prior string) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	clear := ""
	if a.State != "approved" {
		clear = ",claim_key=NULL,export_body=NULL"
	}
	res, err := s.policyDB.ExecContext(ctx, s.accountSQL("UPDATE "+requestTable+" SET request_state=?,request_body=?,expire_time=?"+clear+
		" WHERE provider_type=? AND request_id=? AND request_state=? AND (expire_time=0 OR expire_time>?)"), a.State, raw, a.Until, s.config.Mode, a.ID, prior, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errConflict
	}
	return nil
}

// 每分钟至多清理一次文件。下载时仍按当前时间单独校验。
func (s *Identity) clearExpiredFiles(ctx context.Context) error {
	now, next := time.Now().UnixMilli(), s.nextFileCleanup.Load()
	if now < next || !s.nextFileCleanup.CompareAndSwap(next, now+time.Minute.Milliseconds()) {
		return nil
	}
	_, err := s.policyDB.ExecContext(ctx, s.accountSQL("UPDATE "+requestTable+` SET export_body=NULL,claim_key=NULL
 WHERE provider_type=? AND expire_time>0 AND expire_time<=? AND export_body IS NOT NULL`), s.config.Mode, now)
	if err != nil {
		s.nextFileCleanup.Store(0)
	}
	return err
}
