/**
 * [INPUT]: 经过鉴权和校验的 Scope、业务记录及 storage 的当前环境库。
 * [OUTPUT]: 一致读取个人目录。按集合版本串行更新，只写入变化的记录。跨集合修改在同一事务生效。
 * [POS]: 环境库保存账号私有的可编辑元数据。离线演示沿用同一契约，以环境码区分。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package records

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/storage"
)

var errConflict = errors.New("业务记录版本冲突")

type change struct {
	revision int64
	rows     []record
}

func InitLocal(db *storage.Database) error {
	if db.IsMySQL() {
		return nil
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS main.src_opr_pda_collection_f (
 stage_code TEXT,provider_type TEXT,account_id TEXT,module_code TEXT,collection_code TEXT,
 format_version INTEGER NOT NULL DEFAULT 1,revision_no INTEGER NOT NULL DEFAULT 0,record_count INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(stage_code,provider_type,account_id,module_code,collection_code));
CREATE TABLE IF NOT EXISTS main.src_opr_pda_record_f (
 stage_code TEXT,provider_type TEXT,account_id TEXT,module_code TEXT,collection_code TEXT,
 record_id TEXT,display_name TEXT NOT NULL,sort_no INTEGER NOT NULL,record_body TEXT NOT NULL,
 PRIMARY KEY(stage_code,provider_type,account_id,module_code,collection_code,record_id))`)
	return err
}

func sqlText(d storage.Dialect, query string) string {
	return d.SQL(query, strings.ReplaceAll(query, "pda.src_opr_", "main.src_opr_"))
}

func load(ctx context.Context, db *storage.Database, s Scope) (map[string]*collection, error) {
	result := make(map[string]*collection)
	for name := range modules {
		if s.allows(name) {
			result[name] = &collection{Name: name, Rows: []json.RawMessage{}}
		}
	}
	if len(result) == 0 {
		return result, nil
	}
	// 一次查询同时获取版本和记录，避免保存期间前后两次 SELECT 得到不同版本。
	query := `SELECT c.module_code,c.collection_code,c.format_version,c.revision_no,c.record_count,r.record_body
 FROM pda.src_opr_pda_collection_f c LEFT JOIN pda.src_opr_pda_record_f r
 USING(stage_code,provider_type,account_id,module_code,collection_code)
 WHERE c.stage_code=? AND c.provider_type=? AND c.account_id=? AND c.module_code IN ( ` +
		strings.Repeat("?,", len(s.Modules)-1) + `?) ORDER BY c.module_code,c.collection_code,r.sort_no`
	args := []any{s.Stage, s.Provider, s.Account}
	for _, mod := range s.Modules {
		args = append(args, mod)
	}
	rows, err := db.QueryContext(ctx, sqlText(db.Dialect, query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var mod, name string
		var schema, total int
		var revision int64
		var raw []byte
		if err = rows.Scan(&mod, &name, &schema, &revision, &total, &raw); err != nil {
			return nil, err
		}
		c := result[name]
		if c == nil || mod != modules[name] {
			continue
		}
		if schema != 1 {
			return nil, errors.New("记录结构版本不兼容")
		}
		counts[name] = total
		c.Revision = revision
		if raw != nil {
			if !json.Valid(raw) {
				return nil, errors.New("业务记录内容无效")
			}
			c.Rows = append(c.Rows, json.RawMessage(raw))
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for name, n := range counts {
		if len(result[name].Rows) != n {
			return nil, errors.New("业务记录数量不一致")
		}
	}
	return result, nil
}

func save(ctx context.Context, db *storage.Database, s Scope, changes map[string]change) (map[string]int64, error) {
	tx, err := db.Begin(ctx, true)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	revisions := map[string]int64{}
	// 固定获取锁的次序。目录重命名与其下的文件归属在同一事务完成。
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		key := []any{s.Stage, s.Provider, s.Account, modules[name], name}
		patch := changes[name]
		if err = apply(ctx, tx, key, patch); err != nil {
			return nil, err
		}
		revisions[name] = patch.revision + 1
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return revisions, nil
}

const whereCollection = " WHERE stage_code=? AND provider_type=? AND account_id=? AND module_code=? AND collection_code=?"

// SQLite 保留原文。MySQL 的 JSON 可调整键顺序和空格，比较时不能丢失大整数精度。
func equalBody(a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	decode := func(data []byte, value *any) error {
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		return d.Decode(value)
	}
	var left, right any
	return decode(a, &left) == nil && decode(b, &right) == nil && reflect.DeepEqual(left, right)
}

func apply(ctx context.Context, tx *storage.Tx, key []any, c change) error {
	if c.revision == 0 {
		insert := sqlText(tx.Dialect, `INSERT INTO pda.src_opr_pda_collection_f
 (stage_code,provider_type,account_id,module_code,collection_code) VALUES(?,?,?,?,?)`)
		insert += tx.SQL(" ON DUPLICATE KEY UPDATE revision_no=revision_no", " ON CONFLICT DO NOTHING")
		if _, err := tx.ExecContext(ctx, insert, key...); err != nil {
			return err
		}
	}
	args := append([]any{len(c.rows)}, key...)
	stmt := sqlText(tx.Dialect, "UPDATE pda.src_opr_pda_collection_f SET record_count=?,revision_no=revision_no+1"+whereCollection+" AND format_version=1 AND revision_no=?")
	res, err := tx.ExecContext(ctx, stmt, append(args, c.revision)...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return errConflict
	}

	// 按标识删除已移除的记录。未变更的行保留首次保存时间和最后更新时间。
	ids, err := tx.QueryContext(ctx, sqlText(tx.Dialect, "SELECT record_id,sort_no,record_body FROM pda.src_opr_pda_record_f"+whereCollection), key...)
	if err != nil {
		return err
	}
	old := make(map[string]record)
	for ids.Next() {
		var prev record
		if err = ids.Scan(&prev.key, &prev.position, &prev.body); err != nil {
			ids.Close()
			return err
		}
		old[prev.key] = prev
	}
	if err = ids.Close(); err != nil {
		return err
	}
	if err = ids.Err(); err != nil {
		return err
	}
	insert := "INSERT INTO pda.src_opr_pda_record_f(stage_code,provider_type,account_id,module_code,collection_code,record_id,display_name,sort_no,record_body) VALUES(?,?,?,?,?,?,?,?,?)"
	update := "UPDATE pda.src_opr_pda_record_f SET display_name=?,sort_no=?,record_body=?" + whereCollection + " AND record_id=?"
	for _, row := range c.rows {
		if prev, exists := old[row.key]; exists {
			delete(old, row.key)
			if row.position == prev.position && equalBody(prev.body, row.body) {
				continue
			}
			params := append([]any{row.name, row.position, string(row.body)}, key...)
			_, err = tx.ExecContext(ctx, sqlText(tx.Dialect, update), append(params, row.key)...)
		} else {
			_, err = tx.ExecContext(ctx, sqlText(tx.Dialect, insert), append(key, row.key, row.name, row.position, string(row.body))...)
		}
		if err != nil {
			return err
		}
	}
	for id := range old {
		_, err = tx.ExecContext(ctx, sqlText(tx.Dialect, "DELETE FROM pda.src_opr_pda_record_f"+whereCollection+" AND record_id=?"), append(key, id)...)
		if err != nil {
			return err
		}
	}
	return nil
}
