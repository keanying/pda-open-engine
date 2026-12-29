/**
 * [INPUT]: domain 工作区、环境顺序、旧 projects.json 和初始数据源目录。
 * [OUTPUT]: 把工作区分区、对象索引、开发版本、编辑租约和上线单写入 metadata.db。
 * [POS]: 主入口与独立 PDG 共用 SQLite 事务。只在新库导入旧文件，保留旧文件。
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
	"slices"
	"strings"
	"time"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/shared/samples"
	"github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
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
CREATE TABLE IF NOT EXISTS streams (
 stage TEXT,task TEXT,job TEXT,revision INTEGER,action TEXT,state TEXT,version INTEGER,request TEXT,updated INTEGER,
 PRIMARY KEY(stage,task));`

func (s *Catalog) Configure(c execution.Config) error {
	stages := c.PDG.Environments
	if len(stages) == 0 {
		stages = []string{"dev"}
	}
	last := -1
	for _, stage := range stages {
		n := slices.Index([]string{"dev", "pre", "prod"}, stage)
		if n <= last || (last == -1 && stage == "prod") {
			return errors.New("需按 dev、pre、prod 顺序启用环境，开发端只能为 dev 或 pre")
		}
		last = n
	}
	s.Stages = stages
	s.Runtime = c.PDG.Runtime
	if s.Runtime == "" {
		s.Runtime = stages[0]
	}
	if !slices.Contains(stages, s.Runtime) {
		return errors.New("运行环境未启用")
	}
	return nil
}
func (s *Catalog) Transaction(ctx context.Context, write bool) (*sql.Tx, error) {
	// 读取用默认延迟事务，避免在复用连接上切换 SQLite 的 query_only 开关。
	opt := &sql.TxOptions{}
	if write {
		opt.Isolation = sql.LevelSerializable
	}
	return s.DB.BeginTx(ctx, opt)
}

func (s *Catalog) connectCatalog(dir string) ([]byte, error) {
	if len(s.Stages) == 0 {
		s.Stages = []string{"dev"}
		s.Runtime = "dev"
	}
	path, err := filepath.Abs(filepath.Join(dir, "metadata.db"))
	if err != nil {
		return nil, err
	}
	db, err := driver.Open(path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s.DB = db
	if _, err = db.Exec(schema); err != nil {
		return nil, err
	}
	var data []byte
	err = db.QueryRow("SELECT seed FROM origin WHERE singleton=1").Scan(&data)
	if !errors.Is(err, sql.ErrNoRows) {
		return data, err
	}
	data, err = os.ReadFile(filepath.Join(dir, "seed.json"))
	if errors.Is(err, os.ErrNotExist) {
		return samples.PDG, nil
	}
	return data, err
}

// 导入与初始化标记在一个事务内。任一步失败，下次启动仍从原文件导入。
func (s *Catalog) openCatalog(seed []byte) error {
	tx, err := s.Transaction(context.Background(), true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT OR IGNORE INTO origin VALUES(1,?)", seed)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		if _, err := os.Stat(filepath.Join(s.Dir, ".writing")); !errors.Is(err, os.ErrNotExist) {
			return errors.New("旧目录处于写入状态，禁止迁移")
		}
		rows := []domain.Project{s.Initial}
		data, err := os.ReadFile(filepath.Join(s.Dir, "projects.json"))
		if err == nil {
			rows = nil
			if json.Unmarshal(data, &rows) != nil || rows == nil {
				return errors.New("原工作区格式无效，迁移已回滚")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		stage := s.Stages[0]
		if _, err = tx.Exec("INSERT INTO stages VALUES(?)", stage); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, p := range rows {
			if !filepath.IsLocal(p.ID) || p.ID == "." || strings.ContainsAny(p.ID, "/\\") || seen[p.ID] {
				return errors.New("旧工作区标识无效或重复")
			}
			seen[p.ID] = true
			p.HasMetadata = p.ID == s.Initial.ID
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
	for _, stage := range s.Stages {
		result, err := tx.Exec("INSERT OR IGNORE INTO stages VALUES(?)", stage)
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

type Reader interface {
	Query(string, ...any) (*sql.Rows, error)
}

func ReadCatalog(db Reader, stage string) ([]domain.Project, error) {
	rows, err := db.Query("SELECT summary,workspace,ops,queries FROM catalog WHERE stage=? ORDER BY rowid", stage)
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

func Head(db Reader, stage string) (domain.Project, error) {
	rows, err := ReadCatalog(db, stage)
	if err != nil {
		return domain.Project{}, err
	}
	return domain.ActiveWorkspace(rows), nil
}
func SaveProject(tx *sql.Tx, stage string, p domain.Project, author string, version bool) error {
	info, err := json.Marshal(p.Summary)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO catalog VALUES(?,?,?,?,?,?)
 ON CONFLICT(stage,id) DO UPDATE SET summary=excluded.summary,workspace=excluded.workspace,ops=excluded.ops,queries=excluded.queries`,
		stage, p.ID, info, []byte(p.Workspace), []byte(p.Ops), []byte(p.Queries))
	if err != nil || !version {
		return err
	}
	if _, err = tx.Exec("INSERT INTO versions VALUES(?,?,?,?,?,?)", stage, p.ID, p.Revision, author, time.Now().UnixMilli(), []byte(p.Workspace)); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM objects WHERE stage=? AND space=?", stage, p.ID); err != nil {
		return err
	}
	var d domain.Document
	if err = json.Unmarshal(p.Workspace, &d); err != nil {
		return err
	}
	stmt, err := tx.Prepare("INSERT INTO objects VALUES(?,?,?,?,?,?,?)")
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

func Audit(tx *sql.Tx, user, stage, subject, action, detail string) error {
	_, err := tx.Exec("INSERT INTO audit(at,actor,stage,subject,action,detail) VALUES(?,?,?,?,?,?)", time.Now().UnixMilli(), user, stage, subject, action, detail)
	return err
}

func DeleteProject(tx *sql.Tx, stage, key string) error {
	_, err := tx.Exec("DELETE FROM catalog WHERE stage=? AND id=?", stage, key)
	return err
}
