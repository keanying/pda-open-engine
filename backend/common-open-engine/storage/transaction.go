/**
 * [INPUT]: 经过预检的实例路由、事务上下文和读写模式。
 * [OUTPUT]: In 在本地事务、远端只读快照或 XA 分支上执行。所有视图共享提交结果。
 * [POS]: 方言和执行连接一起切换。禁止单库事务隐式跨连接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"database/sql"
	"errors"
)

type executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
}

type Tx struct {
	executor
	Dialect
	ctx   context.Context
	root  *sql.Tx
	group *transactionGroup
}

func (tx *Tx) Exec(q string, args ...any) (sql.Result, error) {
	return tx.ExecContext(tx.ctx, q, args...)
}
func (tx *Tx) Query(q string, args ...any) (*sql.Rows, error) {
	return tx.QueryContext(tx.ctx, q, args...)
}
func (tx *Tx) QueryRow(q string, args ...any) *sql.Row { return tx.QueryRowContext(tx.ctx, q, args...) }
func (tx *Tx) Prepare(q string) (*sql.Stmt, error)     { return tx.PrepareContext(tx.ctx, q) }

func (tx *Tx) In(stage string) (*Tx, error) {
	d, err := tx.ForStage(stage)
	if err != nil {
		return nil, err
	}
	view := *tx
	view.Dialect = d
	if tx.group != nil {
		view.executor, err = tx.group.branch(tx.ctx, d)
		if err != nil {
			return nil, err
		}
	} else if d.routes != nil && d.pool() != tx.pool() {
		return nil, errors.New("单库事务不能切换实例")
	}
	return &view, nil
}

func (tx *Tx) Commit() error {
	if tx.group != nil {
		return tx.group.finish(tx.ctx, true)
	}
	return tx.root.Commit()
}
func (tx *Tx) Rollback() error {
	if tx.group != nil {
		return tx.group.finish(tx.ctx, false)
	}
	return tx.root.Rollback()
}

// Reader 让目录查询在普通连接和事务中使用相同的环境路由。
type Reader interface {
	SQL(string, string) string
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
	ReadIn(string) (Reader, error)
}

func (db *Database) ReadIn(stage string) (Reader, error) { return db.In(stage) }
func (tx *Tx) ReadIn(stage string) (Reader, error)       { return tx.In(stage) }

type transactionGroup struct {
	root   *sql.Tx
	reads  map[string]*sql.Tx
	writer *coordinator
	done   bool
}

func (db *Database) beginGroup(ctx context.Context, write bool) (*Tx, error) {
	g := &transactionGroup{}
	var err error
	if write {
		g.writer, err = db.startCoordinator(ctx)
		if err != nil {
			return nil, err
		}
		g.root, err = g.writer.conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if err != nil {
			g.writer.close()
			return nil, err
		}
	} else {
		g.reads = make(map[string]*sql.Tx)
		g.root, err = db.BeginTx(ctx, readOptions())
		if err != nil {
			return nil, err
		}
	}
	return &Tx{executor: g.root, root: g.root, ctx: ctx, Dialect: db.Dialect, group: g}, nil
}
func readOptions() *sql.TxOptions {
	return &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
}

func (g *transactionGroup) branch(ctx context.Context, d Dialect) (executor, error) {
	if g.done {
		return nil, sql.ErrTxDone
	}
	if !d.Remote() {
		return g.root, nil
	}
	if g.writer != nil {
		return g.writer.enlist(ctx, d)
	}
	if t := g.reads[d.stage]; t != nil {
		return t, nil
	}
	t, err := d.pool().BeginTx(ctx, readOptions())
	if err != nil {
		return nil, err
	}
	g.reads[d.stage] = t
	return t, nil
}
func (g *transactionGroup) finish(ctx context.Context, commit bool) error {
	if g.done {
		return sql.ErrTxDone
	}
	g.done = true
	if g.writer != nil {
		defer g.writer.close()
		return g.writer.finish(ctx, g.root, commit)
	}
	for _, t := range g.reads {
		_ = t.Rollback()
	}
	if commit {
		return g.root.Commit()
	}
	return g.root.Rollback()
}
