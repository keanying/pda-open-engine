/**
 * [INPUT]: 配置目录下旧版 metadata.db、runs.db 的只读快照和未提交的 MySQL 初始化事务。
 * [OUTPUT]: 首次导入工作区、上线审批、任务配置、作业、实例历史与完整运行摘要。阻止活动写入期间迁移。
 * [POS]: 只在初始快照首次插入时调用。任何失败整批回滚，保留旧库以便复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ncruces/go-sqlite3/driver"

	"pda-open-engine/backend/common-open-engine/storage"
)

// 复制顺序保持旧工作区和运行记录的展示顺序。租约和登录会话不跨库复用。
type legacyTable struct {
	selectRows string
	insertRow  string
}

var metadataTables = []legacyTable{
	{"SELECT stage FROM main.stages", "INSERT INTO pda.src_opr_pdg_stage_f(stage_code) VALUES(?)"},
	{"SELECT stage,id,summary,workspace,ops,queries FROM main.catalog ORDER BY rowid",
		"INSERT INTO pda.src_opr_pdg_workspace_f(stage_code,workspace_id,summary_body,workspace_body,operation_body,query_body) VALUES(?,?,?,?,?,?)"},
	{"SELECT stage,space,revision,author,created,body FROM main.versions",
		"INSERT INTO pda.src_opr_pdg_version_f(stage_code,workspace_id,revision_no,author_id,created_time,workspace_body) VALUES(?,?,?,?,?,?)"},
	{"SELECT stage,space,id,kind,name,folder,body FROM main.objects",
		"INSERT INTO pda.src_opr_pdg_object_f(stage_code,workspace_id,object_id,object_type,object_name,folder_id,object_body) VALUES(?,?,?,?,?,?,?)"},
	{"SELECT id,source,target,created,status,record,bundle FROM main.tickets",
		"INSERT INTO pda.src_opr_pdg_release_f(ticket_id,source_code,target_code,created_time,ticket_status,ticket_body,bundle_body) VALUES(?,?,?,?,?,?,?)"},
	{"SELECT seq,at,actor,stage,subject,action,detail FROM main.audit ORDER BY seq",
		"INSERT INTO pda.src_opr_pdg_audit_f(audit_no,action_time,actor_id,stage_code,subject_id,action_code,action_detail) VALUES(?,?,?,?,?,?,?)"},
	{"SELECT stage,task,job,revision,action,state,version,request,updated FROM main.streams",
		"INSERT INTO pda.src_opr_pdg_stream_f(stage_code,task_id,job_id,revision_no,action_code,job_status,version_no,receipt_body,updated_time) VALUES(?,?,?,?,?,?,?,?,?)"},
}

var runTables = []legacyTable{
	{"SELECT seq,id,space,plan,live,beat,stop,lost,body FROM main.runs ORDER BY seq",
		"INSERT INTO pda.src_opr_pdg_run_f(run_no,run_id,workspace_id,plan_id,live_status,heartbeat_time,stop_status,lost_status,run_body) VALUES(?,?,?,?,?,?,?,?,?)"},
	{"SELECT space,mode,target,id,status,finished FROM main.outcomes",
		"INSERT INTO pda.src_opr_pdg_outcome_f(workspace_id,engine_type,target_id,run_id,run_status,finished_time) VALUES(?,?,?,?,?,?)"},
	{"SELECT space,plan,minute FROM main.ticks",
		"INSERT INTO pda.src_opr_pdg_tick_f(workspace_id,plan_id,scheduled_minute) VALUES(?,?,?)"},
}

func oldDB(dir, file string) (*sql.DB, error) {
	path, err := filepath.Abs(filepath.Join(dir, file))
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, fmt.Errorf("%s 旧库异常，停止导入", file)
	}
	db, err := driver.Open(path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA query_only=ON"); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func legacySeed(dir string) ([]byte, error) {
	db, err := oldDB(dir, "metadata.db")
	if err != nil || db == nil {
		return nil, err
	}
	defer db.Close()
	var seed []byte
	err = db.QueryRow("SELECT seed FROM main.origin WHERE singleton=1").Scan(&seed)
	return seed, err
}

func (s *Catalog) importLegacy(dest *storage.Tx, seed []byte) (bool, error) {
	db, err := oldDB(s.Dir, "metadata.db")
	if err != nil || db == nil {
		return false, err
	}
	defer db.Close()
	src, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer src.Rollback()
	var initial []byte
	if err = src.QueryRow("SELECT seed FROM main.origin WHERE singleton=1").Scan(&initial); err != nil {
		return false, err
	}
	if !bytes.Equal(initial, seed) {
		return false, errors.New("读取期间旧工作区已切换，停止导入")
	}
	var count int
	if err = src.QueryRow("SELECT COUNT(*) FROM main.leases WHERE expires>?", time.Now().UnixMilli()).Scan(&count); err != nil {
		return false, err
	}
	if count != 0 {
		return false, errors.New("旧工作区仍有编辑锁，请关闭原服务并等待租约释放")
	}
	jobs, err := oldDB(s.Dir, "runs.db")
	if err != nil {
		return false, err
	}
	if jobs != nil {
		defer jobs.Close()
		runs, err := jobs.Begin()
		if err != nil {
			return false, err
		}
		defer runs.Rollback()
		if err = runs.QueryRow("SELECT COUNT(*) FROM main.runs WHERE live=1").Scan(&count); err != nil {
			return false, err
		}
		if count != 0 {
			return false, errors.New("旧工作区仍有活动实例，请待运行结束后迁移")
		}
		if err = copyTables(runs, dest, runTables); err != nil {
			return false, err
		}
		if err = copyOptional(runs, dest, "run_checks", legacyTable{
			"SELECT space,mode,target,seq,revision,body FROM main.run_checks",
			"INSERT INTO pda.src_opr_pdg_run_check_f(workspace_id,engine_type,target_id,run_no,revision_no,result_body) VALUES(?,?,?,?,?,?)",
		}); err != nil {
			return false, fmt.Errorf("上线运行摘要导入失败，已回滚: %w", err)
		}
	}
	if err = copyTables(src, dest, metadataTables); err != nil {
		return false, err
	}
	if err = copyOptional(src, dest, "task_policy", legacyTable{
		"SELECT revision,body,actor,updated FROM main.task_policy ORDER BY revision",
		"INSERT INTO pda.src_opr_pds_task_policy_f(revision_no,policy_body,actor_id,updated_time) VALUES(?,?,?,?)",
	}); err != nil {
		return false, fmt.Errorf("新建任务配置导入失败，已回滚: %w", err)
	}
	if _, err = ReadTaskPolicy(dest); err != nil {
		return false, fmt.Errorf("新建任务配置校验失败，已回滚: %w", err)
	}
	return true, nil
}

// 老版本尚未创建的表可以跳过。表已存在则必须完整复制。
func copyOptional(src *sql.Tx, dest *storage.Tx, name string, table legacyTable) error {
	var count int
	if err := src.QueryRow("SELECT COUNT(*) FROM main.sqlite_schema WHERE type='table' AND name=?", name).Scan(&count); err != nil || count == 0 {
		return err
	}
	return copyRows(src, dest, table)
}

func copyTables(src *sql.Tx, dest *storage.Tx, tables []legacyTable) error {
	for _, table := range tables {
		if err := copyRows(src, dest, table); err != nil {
			return fmt.Errorf("旧库导入已回滚，读取 %s: %w", table.selectRows, err)
		}
	}
	return nil
}

func copyRows(src *sql.Tx, dest *storage.Tx, table legacyTable) error {
	rows, err := src.Query(table.selectRows)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	stmt, err := dest.Prepare(dest.SQL(table.insertRow, ""))
	if err != nil {
		return err
	}
	defer stmt.Close()
	values := make([]any, len(columns))
	refs := make([]any, len(values))
	for i := range refs {
		refs[i] = &values[i]
	}
	for rows.Next() {
		if err = rows.Scan(refs...); err != nil {
			return err
		}
		if _, err = stmt.Exec(values...); err != nil {
			return err
		}
	}
	return rows.Err()
}
