/**
 * [INPUT]: storage.Tx 提供业务库事务。domain 工作区、环境顺序、旧 projects.json 和初始数据源目录。
 * [OUTPUT]: 按已验证的环境路由工作区。读写工作区分区、对象索引、开发版本和审计记录。基线刷新只读取摘要与运维配置。离线库同时初始化全局任务配置。
 * [POS]: 平台事务按需访问环境实例。已初始化的库沿用原数据。新库仅在显式启用时导入旧文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"

	"pda-open-engine/backend/common-open-engine/config"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

const schema = `CREATE TABLE IF NOT EXISTS origin (
 singleton INTEGER PRIMARY KEY CHECK(singleton=1), seed BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS stages (stage TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS catalog (
 stage TEXT, id TEXT, summary BLOB NOT NULL, workspace BLOB NOT NULL, ops BLOB NOT NULL, queries BLOB NOT NULL,
 PRIMARY KEY(stage,id));
CREATE TABLE IF NOT EXISTS versions (
 stage TEXT, space TEXT, revision INTEGER, author TEXT NOT NULL, created INTEGER NOT NULL, body BLOB NOT NULL,
 PRIMARY KEY(stage,space,revision));
CREATE TABLE IF NOT EXISTS objects (
 stage TEXT,space TEXT,id TEXT,kind TEXT,name TEXT,folder TEXT,body BLOB NOT NULL,PRIMARY KEY(stage,space,kind,id));
CREATE INDEX IF NOT EXISTS by_name ON objects(stage,space,kind,name);
CREATE TABLE IF NOT EXISTS leases (
 space TEXT,stage TEXT,asset TEXT,owner TEXT,name TEXT,session TEXT,client TEXT,token TEXT,since INTEGER,expires INTEGER,
 PRIMARY KEY(space,stage,asset));
CREATE TABLE IF NOT EXISTS tickets (
 id TEXT PRIMARY KEY, source TEXT, target TEXT, created INTEGER, status TEXT, record BLOB, bundle BLOB);
CREATE TABLE IF NOT EXISTS audit (
 seq INTEGER PRIMARY KEY, at INTEGER, actor TEXT, stage TEXT, subject TEXT, action TEXT, detail TEXT);
CREATE INDEX IF NOT EXISTS by_audit_actor ON audit(actor,seq);
CREATE TABLE IF NOT EXISTS task_policy (
 revision INTEGER PRIMARY KEY, body BLOB NOT NULL, actor TEXT NOT NULL, updated INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS streams (
 stage TEXT,task TEXT,job TEXT,revision INTEGER,action TEXT,state TEXT,version INTEGER,request TEXT,updated INTEGER,
 PRIMARY KEY(stage,task));`

func (s *Catalog) Configure(c execution.Config) error {
	var err error
	s.Stages, s.Runtime, err = config.Stages(c.PDG.Environments, c.PDG.Runtime)
	return err
}
func (s *Catalog) Transaction(ctx context.Context, write bool) (*storage.Tx, error) {
	if !write {
		return s.DB.Begin(ctx, false)
	}
	return BeginWrite(ctx, s.DB)
}

// 单一开发工作区的版本、租约和发布依赖必须基于同一份快照。
// InnoDB 在修改前锁定初始化行，串行化多个进程的读后写事务。
func BeginWrite(ctx context.Context, db *storage.Database) (*storage.Tx, error) {
	tx, err := db.Root().Begin(ctx, true)
	if err != nil {
		return nil, err
	}
	if tx.IsMySQL() {
		var seed int
		err = tx.QueryRowContext(ctx, tx.Platform().SQL("SELECT seed_no FROM pda.src_opr_pdg_origin_f WHERE seed_no=1 FOR UPDATE", "")).Scan(&seed)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			tx.Rollback()
			return nil, err
		}
	}
	if db.Stage() != "" {
		branch, err := tx.In(db.Stage())
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		return branch, nil
	}
	return tx, nil
}

func (s *Catalog) connectCatalog(dir string, importLegacy bool) ([]byte, error) {
	if len(s.Stages) == 0 {
		s.Stages = []string{"dev"}
		s.Runtime = "dev"
	}
	if s.DB == nil {
		path, err := filepath.Abs(filepath.Join(dir, "metadata.db"))
		if err != nil {
			return nil, err
		}
		db, err := driver.Open(path)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(1)
		s.DB = storage.Local(db)
		if _, err = db.Exec(schema); err != nil {
			return nil, err
		}
	}
	var data []byte
	err := s.DB.QueryRow(s.DB.SQL("SELECT seed_body FROM pda.src_opr_pdg_origin_f WHERE seed_no=1", "SELECT seed FROM main.origin WHERE singleton=1")).Scan(&data)
	if !errors.Is(err, sql.ErrNoRows) {
		return data, err
	}
	if !importLegacy {
		return emptySeed()
	}
	if s.DB.IsMySQL() {
		if raw, err := legacySeed(dir); err != nil || raw != nil {
			return raw, err
		}
	}
	data, err = os.ReadFile(filepath.Join(dir, "seed.json"))
	if errors.Is(err, os.ErrNotExist) {
		return emptySeed()
	}
	return data, err
}

func emptySeed() ([]byte, error) {
	return json.Marshal(initialData{Project: domain.WorkspaceRows(nil)[0]})
}

// 导入与初始化标记在一个事务内。任一步失败，下次启动仍从原文件导入。
func (s *Catalog) openCatalog(seed []byte, importLegacy bool) error {
	tx, err := s.Transaction(context.Background(), true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(tx.SQL(
		"INSERT INTO pda.src_opr_pdg_origin_f(seed_no,seed_body) VALUES(1,?) ON DUPLICATE KEY UPDATE seed_no=1",
		"INSERT OR IGNORE INTO main.origin VALUES(1,?)",
	), seed)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		rows := []domain.Project{s.Initial}
		if importLegacy {
			if _, err := os.Stat(filepath.Join(s.Dir, ".writing")); !errors.Is(err, os.ErrNotExist) {
				return errors.New("旧目录处于写入状态，禁止迁移")
			}
			if tx.IsMySQL() {
				migrated, err := s.importLegacy(tx, seed)
				if err != nil {
					return err
				}
				if migrated {
					for _, stage := range s.Stages {
						if err = storage.ImportDevelopment(tx, stage); err != nil {
							return err
						}
					}
					return s.ensureStages(tx)
				}
			}
			data, err := os.ReadFile(filepath.Join(s.Dir, "projects.json"))
			if err == nil {
				rows = nil
				if json.Unmarshal(data, &rows) != nil || rows == nil {
					return errors.New("原工作区格式无效，迁移已回滚")
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		stage := s.Stages[0]
		if _, err = tx.Exec(tx.SQL(
			"INSERT INTO pda.src_opr_pdg_stage_f(stage_code) VALUES(?)",
			"INSERT INTO main.stages VALUES(?)",
		), stage); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, p := range rows {
			if !filepath.IsLocal(p.ID) || p.ID == "." || strings.ContainsAny(p.ID, "/\\") || seen[p.ID] {
				return errors.New("旧工作区标识无效或重复")
			}
			seen[p.ID] = true
			p.HasMetadata = s.Initial.HasMetadata && p.ID == s.Initial.ID
			counts, err := domain.Validate(p.Workspace)
			if err != nil {
				return fmt.Errorf("旧工作区 %s 校验失败: %w", p.ID, err)
			}
			p.TaskCount, p.FlowCount = counts[0], counts[1]
			if len(p.Ops) == 0 {
				p.Ops = domain.WorkspaceRows(nil)[0].Ops
			}
			if len(p.Queries) == 0 {
				p.Queries = json.RawMessage("{}")
			}
			if err = domain.ValidateOperations(p.Ops, p.Workspace); err != nil {
				return fmt.Errorf("旧工作区 %s 运维校验失败: %w", p.ID, err)
			}
			if !domain.SameJSON(p.Queries, json.RawMessage("{}")) {
				if err = domain.ValidateQueries(p.Queries); err != nil {
					return fmt.Errorf("旧工作区 %s 查询校验失败: %w", p.ID, err)
				}
			}
			if err = SaveProject(tx, stage, p, "migration", true); err != nil {
				return err
			}
		}
	}
	return s.ensureStages(tx)
}

func (s *Catalog) ensureStages(tx *storage.Tx) error {
	for _, stage := range s.Stages {
		result, err := tx.Exec(tx.SQL(
			"INSERT INTO pda.src_opr_pdg_stage_f(stage_code) VALUES(?) ON DUPLICATE KEY UPDATE stage_code=stage_code",
			"INSERT OR IGNORE INTO main.stages VALUES(?)",
		), stage)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n == 0 {
			continue
		}
		// 新环境从空目录开始。开发脚本与周期计划均不得自动流入受控环境。
		p := domain.WorkspaceRows(nil)[0]
		p.ID = s.Initial.ID + "~" + stage
		if err = SaveProject(tx, stage, p, "system", true); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Reader = storage.Reader

func ReadCatalog(db Reader, stage string) ([]domain.Project, error) {
	d, err := db.ReadIn(stage)
	if err != nil {
		return nil, err
	}
	rows, err := d.Query(d.SQL(
		"SELECT summary_body,workspace_body,operation_body,query_body FROM pda.src_opr_pdg_workspace_f WHERE stage_code=? ORDER BY workspace_no",
		"SELECT summary,workspace,ops,queries FROM main.catalog WHERE stage=? ORDER BY rowid",
	), stage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Project{}
	for rows.Next() {
		var p domain.Project
		var raw []byte
		if err = rows.Scan(&raw, &p.Workspace, &p.Ops, &p.Queries); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &p.Summary); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Catalog) Read() ([]domain.Project, error) { return ReadCatalog(s.DB, s.Stages[0]) }

// 锁轮询和对比缓存只读当前工作区摘要。选择顺序与 ActiveWorkspace 一致。
func (s *Catalog) ActiveSummary(tx *storage.Tx, stage string) (domain.Summary, error) {
	p, err := s.activeHead(tx, stage, false)
	return p.Summary, err
}

// 基线时钟与每次完整运行都要检查保障规则，无需加载工作流代码和查询文件。
func (s *Catalog) ActiveOperations(stage string) (domain.Project, error) {
	return s.activeHead(s.DB, stage, true)
}

func (s *Catalog) activeHead(db Reader, stage string, withOps bool) (domain.Project, error) {
	var p domain.Project
	d, err := db.ReadIn(stage)
	if err != nil {
		return p, err
	}
	preferredID := ""
	if s.Initial.HasMetadata {
		preferredID = s.Initial.ID
	}
	var raw []byte
	fields := d.SQL("summary_body", "summary")
	values := []any{&raw}
	if withOps {
		fields += d.SQL(",operation_body", ",ops")
		values = append(values, &p.Ops)
	}
	err = d.QueryRow("SELECT "+fields+d.SQL(
		" FROM pda.src_opr_pdg_workspace_f WHERE stage_code=? ORDER BY (workspace_id=?) DESC,workspace_no LIMIT 1",
		" FROM main.catalog WHERE stage=? ORDER BY (id=?) DESC,rowid LIMIT 1",
	), stage, preferredID).Scan(values...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ActiveWorkspace(nil), nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &p.Summary)
	}
	return p, err
}

func Head(db Reader, stage string) (domain.Project, error) {
	rows, err := ReadCatalog(db, stage)
	if err != nil {
		return domain.Project{}, err
	}
	return domain.ActiveWorkspace(rows), nil
}
func SaveProject(tx *storage.Tx, stage string, p domain.Project, author string, version bool) error {
	tx, err := tx.In(stage)
	if err != nil {
		return err
	}
	info, err := json.Marshal(p.Summary)
	if err != nil {
		return err
	}
	_, err = tx.Exec(tx.SQL(
		`INSERT INTO pda.src_opr_pdg_workspace_f(stage_code,workspace_id,summary_body,workspace_body,operation_body,query_body)
 VALUES(?,?,?,?,?,?) AS incoming ON DUPLICATE KEY UPDATE summary_body=incoming.summary_body,workspace_body=incoming.workspace_body,
 operation_body=incoming.operation_body,query_body=incoming.query_body`,
		`INSERT INTO main.catalog VALUES(?,?,?,?,?,?)
 ON CONFLICT(stage,id) DO UPDATE SET summary=excluded.summary,workspace=excluded.workspace,ops=excluded.ops,queries=excluded.queries`,
	),
		stage, p.ID, info, []byte(p.Workspace), []byte(p.Ops), []byte(p.Queries))
	if err != nil || !version {
		return err
	}
	if _, err = tx.Exec(tx.SQL(
		"INSERT INTO pda.src_opr_pdg_version_f(stage_code,workspace_id,revision_no,author_id,created_time,workspace_body) VALUES(?,?,?,?,?,?)",
		"INSERT INTO main.versions VALUES(?,?,?,?,?,?)",
	), stage, p.ID, p.Revision, author, time.Now().UnixMilli(), []byte(p.Workspace)); err != nil {
		return err
	}
	if _, err = tx.Exec(tx.SQL(
		"DELETE FROM pda.src_opr_pdg_object_f WHERE stage_code=? AND workspace_id=?",
		"DELETE FROM main.objects WHERE stage=? AND space=?",
	), stage, p.ID); err != nil {
		return err
	}
	var d domain.Document
	if err = json.Unmarshal(p.Workspace, &d); err != nil {
		return err
	}
	stmt, err := tx.Prepare(tx.SQL(
		"INSERT INTO pda.src_opr_pdg_object_f(stage_code,workspace_id,object_id,object_type,object_name,folder_id,object_body) VALUES(?,?,?,?,?,?,?)",
		"INSERT INTO main.objects VALUES(?,?,?,?,?,?,?)",
	))
	if err != nil {
		return err
	}
	defer stmt.Close()
	for kind, rows := range map[string][]json.RawMessage{"folder": d.Folders, "task": d.Tasks, "flow": d.Flows} {
		for _, raw := range rows {
			x := domain.Describe(raw)
			if kind == "folder" {
				x.FolderID = x.ParentID
			}
			if _, err = stmt.Exec(stage, p.ID, x.ID, kind, x.Name, x.FolderID, []byte(raw)); err != nil {
				return err
			}
		}
	}
	return nil
}

func Audit(tx *storage.Tx, user, stage, subject, action, detail string) error {
	_, err := tx.Exec(tx.SQL(
		"INSERT INTO pda.src_opr_pdg_audit_f(action_time,actor_id,stage_code,subject_id,action_code,action_detail) VALUES(?,?,?,?,?,?)",
		"INSERT INTO main.audit(at,actor,stage,subject,action,detail) VALUES(?,?,?,?,?,?)",
	), time.Now().UnixMilli(), user, stage, subject, action, detail)
	return err
}

func DeleteProject(tx *storage.Tx, stage, key string) error {
	d, err := tx.In(stage)
	if err != nil {
		return err
	}
	_, err = d.Exec(d.SQL(
		"DELETE FROM pda.src_opr_pdg_workspace_f WHERE stage_code=? AND workspace_id=?",
		"DELETE FROM main.catalog WHERE stage=? AND id=?",
	), stage, key)
	return err
}
