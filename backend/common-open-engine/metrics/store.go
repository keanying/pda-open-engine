/**
 * [INPUT]: 环境业务库、登录来源及已通过校验的定义。
 * [OUTPUT]: 按版本追加指标、任务和服务。首次签发凭据只插入，禁止覆盖。目录序号串行化跨实例指标变更。凭据只存摘要，订阅绑定版本。
 * [POS]: 仅操作元数据。环境库迁移和 SQLite 保持相同唯一键。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"pda-open-engine/backend/common-open-engine/storage"
)

const localSchema = `CREATE TABLE IF NOT EXISTS main.src_opr_pdt_plan_f (
  stage_code TEXT NOT NULL,
  provider_type TEXT NOT NULL,
  plan_type TEXT NOT NULL,
  plan_code TEXT NOT NULL,
  revision_no BIGINT NOT NULL,
  owner_id TEXT NOT NULL,
  author_id TEXT NOT NULL,
  created_ms BIGINT NOT NULL,
  plan_body TEXT NOT NULL,
  catalog_seq BIGINT,
  UNIQUE (stage_code,provider_type,catalog_seq),
  PRIMARY KEY (stage_code,provider_type,plan_type,plan_code,revision_no)
);
CREATE TABLE IF NOT EXISTS main.src_opr_pdd_credential_f (
  stage_code TEXT NOT NULL,
  provider_type TEXT NOT NULL,
  account_id TEXT NOT NULL,
  key_digest TEXT NOT NULL,
  PRIMARY KEY (stage_code,provider_type,account_id),
  UNIQUE (stage_code,provider_type,key_digest)
);
CREATE TABLE IF NOT EXISTS main.src_opr_pdd_subscription_f (
  stage_code TEXT NOT NULL,
  provider_type TEXT NOT NULL,
  api_code TEXT NOT NULL,
  account_id TEXT NOT NULL,
  revision_no BIGINT NOT NULL,
  grantor_id TEXT NOT NULL,
  PRIMARY KEY (stage_code,provider_type,api_code,account_id)
);
CREATE TABLE IF NOT EXISTS main.src_opr_pdt_refresh_f (
  stage_code TEXT NOT NULL,
  provider_type TEXT NOT NULL,
  plan_type TEXT NOT NULL,
  plan_code TEXT NOT NULL,
  revision_no BIGINT NOT NULL,
  claim_ms BIGINT NOT NULL,
  batch_id TEXT NOT NULL,
  scope_hash TEXT NOT NULL,
  ready_ms BIGINT NOT NULL,
  run_state TEXT NOT NULL,
  PRIMARY KEY (stage_code,provider_type,plan_type,plan_code,revision_no)
);
CREATE TABLE IF NOT EXISTS main.src_opr_pdt_audit_f(
 audit_no INTEGER PRIMARY KEY AUTOINCREMENT,stage_code TEXT NOT NULL,provider_type TEXT NOT NULL,
 action_ms BIGINT NOT NULL,actor_id TEXT NOT NULL,action_code TEXT NOT NULL,subject_id TEXT NOT NULL,
 target_id TEXT NOT NULL,revision_no BIGINT NOT NULL,http_status INTEGER NOT NULL,result_code INTEGER NOT NULL,
 elapsed_ms BIGINT NOT NULL,trace_id TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS main.idx_metric_actor ON src_opr_pdt_audit_f(stage_code,provider_type,actor_id,audit_no);
CREATE TABLE IF NOT EXISTS main.src_opr_pdt_result_f(
 batch_id TEXT, part_no INTEGER, part_body TEXT, PRIMARY KEY(batch_id,part_no));`

type store struct {
	db              *storage.Database
	stage, provider string
}

func (s store) sql(q string) string {
	return s.db.SQL(q, strings.ReplaceAll(q, "pda.src_opr_", "main.src_opr_"))
}
func (s store) args(rest ...any) []any { return append([]any{s.stage, s.provider}, rest...) }

const scopeSQL = "stage_code=? AND provider_type=?"

type JobRef struct {
	Code     string `json:"code"`
	Revision int64  `json:"revision"`
}

type Publication struct {
	Job        *JobRef  `json:"job,omitempty"`
	Name       string   `json:"name"`
	Method     string   `json:"method"`
	Mode       string   `json:"mode"`
	Interval   int      `json:"interval,omitempty"`
	Disabled   bool     `json:"disabled,omitempty"`
	Parameters []string `json:"parameters,omitempty"`
	Plan       Plan     `json:"plan"`
}

type asset struct {
	Kind     string          `json:"-"`
	Code     string          `json:"code"`
	Revision int64           `json:"revision"`
	Owner    string          `json:"owner"`
	Author   string          `json:"author"`
	Created  int64           `json:"created"`
	Body     json.RawMessage `json:"body"`
}

func (s store) list(ctx context.Context, kind, code string) ([]asset, error) {
	query := "SELECT plan_code,revision_no,owner_id,author_id,created_ms,plan_body FROM pda.src_opr_pdt_plan_f a WHERE " + scopeSQL + " AND plan_type=?"
	args := s.args(kind)
	if code != "" {
		query += " AND plan_code=? ORDER BY revision_no DESC LIMIT 1"
		args = append(args, code)
	} else {
		query += ` AND revision_no=(SELECT MAX(b.revision_no) FROM pda.src_opr_pdt_plan_f b
 WHERE b.stage_code=a.stage_code AND b.provider_type=a.provider_type AND b.plan_type=a.plan_type AND b.plan_code=a.plan_code) ORDER BY plan_code`
	}
	rows, err := s.db.QueryContext(ctx, s.sql(query), args...)
	if err != nil {
		return nil, unavailable
	}
	defer rows.Close()
	out := []asset{}
	for rows.Next() {
		a := asset{Kind: kind}
		var raw []byte
		if rows.Scan(&a.Code, &a.Revision, &a.Owner, &a.Author, &a.Created, &raw) != nil {
			return nil, unavailable
		}
		a.Body = raw
		out = append(out, a)
	}
	if rows.Err() != nil {
		return nil, unavailable
	}
	return out, nil
}
func (s store) latest(ctx context.Context, kind, code string) (asset, error) {
	if !identifier.MatchString(code) {
		return asset{}, errors.New("编码需为字母、数字和下划线，不能以数字开头")
	}
	values, err := s.list(ctx, kind, code)
	if err != nil || len(values) == 0 {
		return asset{}, err
	}
	return values[0], nil
}
func (s store) save(ctx context.Context, kind, code, by string, revision int64, value Publication, admin bool) (asset, error) {
	return s.appendPlan(ctx, kind, code, by, revision, value, admin, nil)
}
func (s store) appendPlan(ctx context.Context, kind, code, by string, revision int64, value any, admin bool, seq *int64) (asset, error) {
	old, err := s.latest(ctx, kind, code)
	if err != nil {
		return asset{}, err
	}
	if old.Revision != revision {
		return asset{}, conflict
	}
	if old.Owner == "" {
		old.Owner = by
	}
	if old.Owner != by && !admin {
		return asset{}, denied
	}
	raw, err := json.Marshal(value)
	if err != nil || len(raw) > 256<<10 {
		return asset{}, errors.New("定义超过 256 KiB")
	}
	a := asset{kind, code, revision + 1, old.Owner, by, time.Now().UnixMilli(), raw}
	_, err = s.db.ExecContext(ctx, s.sql(`INSERT INTO pda.src_opr_pdt_plan_f
 (stage_code,provider_type,plan_type,plan_code,revision_no,owner_id,author_id,created_ms,plan_body,catalog_seq)
 VALUES(?,?,?,?,?,?,?,?,?,?)`), s.args(kind, code, a.Revision, a.Owner, by, a.Created, string(raw), seq)...)
	if err != nil {
		if seq != nil {
			var count int
			if s.db.QueryRowContext(ctx, s.sql("SELECT COUNT(*) FROM pda.src_opr_pdt_plan_f WHERE "+scopeSQL+" AND catalog_seq=?"), s.args(*seq)...).Scan(&count) == nil && count > 0 {
				return asset{}, conflict
			}
		}
		if current, e := s.latest(ctx, kind, code); e == nil && current.Revision > revision {
			return asset{}, conflict
		}
		return asset{}, unavailable
	}
	return a, nil
}

func randomID() string       { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func digest(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }

// 两个页面同时读取“未创建”时，只允许一方签发。
func (s store) issue(ctx context.Context, id string) (string, error) {
	key := randomID()
	_, err := s.db.ExecContext(ctx, s.sql("INSERT INTO pda.src_opr_pdd_credential_f (stage_code,provider_type,account_id,key_digest) VALUES(?,?,?,?)"), s.args(id, digest(key))...)
	if err != nil {
		if exists, _ := s.hasCredential(ctx, id); exists {
			return "", conflict
		}
		return "", unavailable
	}
	return key, nil
}

func (s store) rotate(ctx context.Context, id string, revoke bool) (string, error) {
	if revoke {
		_, err := s.db.ExecContext(ctx, s.sql("DELETE FROM pda.src_opr_pdd_credential_f WHERE "+scopeSQL+" AND account_id=?"), s.args(id)...)
		if err != nil {
			return "", unavailable
		}
		return "", nil
	}
	key := randomID()
	_, err := s.db.ExecContext(ctx, s.sql("REPLACE INTO pda.src_opr_pdd_credential_f (stage_code,provider_type,account_id,key_digest) VALUES(?,?,?,?)"), s.args(id, digest(key))...)
	if err != nil {
		return "", unavailable
	}
	return key, nil
}
func (s store) hasCredential(ctx context.Context, id string) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, s.sql("SELECT COUNT(*) FROM pda.src_opr_pdd_credential_f WHERE "+scopeSQL+" AND account_id=?"), s.args(id)...).Scan(&count); err != nil {
		return false, unavailable
	}
	return count > 0, nil
}

func (s store) identify(ctx context.Context, key string) (string, error) {
	if len(key) != 64 {
		return "", nil
	}
	var id string
	err := s.db.QueryRowContext(ctx, s.sql("SELECT account_id FROM pda.src_opr_pdd_credential_f WHERE "+scopeSQL+" AND key_digest=?"), s.args(digest(key))...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}
func (s store) subscribe(ctx context.Context, a asset, id, by string, remove bool) error {
	var err error
	if remove {
		_, err = s.db.ExecContext(ctx, s.sql("DELETE FROM pda.src_opr_pdd_subscription_f WHERE "+scopeSQL+" AND api_code=? AND account_id=? AND revision_no=?"), s.args(a.Code, id, a.Revision)...)
	} else {
		_, err = s.db.ExecContext(ctx, s.sql(`REPLACE INTO pda.src_opr_pdd_subscription_f
 (stage_code,provider_type,api_code,account_id,revision_no,grantor_id) VALUES(?,?,?,?,?,?)`), s.args(a.Code, id, a.Revision, by)...)
	}
	if err != nil {
		return unavailable
	}
	return nil
}
func (s store) subscribed(ctx context.Context, a asset, id string) error {
	var found int
	err := s.db.QueryRowContext(ctx, s.sql("SELECT 1 FROM pda.src_opr_pdd_subscription_f WHERE "+scopeSQL+" AND api_code=? AND account_id=? AND revision_no=?"), s.args(a.Code, id, a.Revision)...).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return denied
	}
	if err != nil {
		return unavailable
	}
	return nil
}
