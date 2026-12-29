/**
 * [INPUT]: 经过认证的 MySQL 连接池和配置库名，或本机离线连接。
 * [OUTPUT]: Open 初始化业务库。SQL 选择方言。Name 标识业务库。Begin 返回同方言事务。
 * [POS]: 不接收外部表名。多个模块复用 MySQL 连接池，各自持有离线文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Dialect struct {
	database string
}

func (d Dialect) IsMySQL() bool { return d.database != "" }

func (d Dialect) Name() string { return d.database }

// SQL 只替换脚本中固定的库名。表名由源码给定，业务数据仍用参数绑定。
func (d Dialect) SQL(mysql, local string) string {
	if !d.IsMySQL() {
		return local
	}
	return strings.ReplaceAll(mysql, "pda.src_opr_", "`"+d.database+"`.src_opr_")
}

type Database struct {
	*sql.DB
	Dialect
}

type Tx struct {
	*sql.Tx
	Dialect
}

var databaseName = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)

func Open(ctx context.Context, pool *sql.DB, name string) (*Database, error) {
	if pool == nil || !databaseName.MatchString(name) {
		return nil, errors.New("data.mysql.database 仅允许 1 至 64 位字母、数字和下划线")
	}
	db := &Database{pool, Dialect{database: name}}
	if err := db.migrate(ctx, scripts); err != nil {
		return nil, fmt.Errorf("MySQL 业务库 %s 初始化失败: %w", name, err)
	}
	return db, nil
}

func Local(db *sql.DB) *Database { return &Database{DB: db} }

// MySQL 连接池由 data.Clients 统一释放。本地演示库由打开该文件的模块释放。
func (db *Database) Close() error {
	if db.IsMySQL() {
		return nil
	}
	return db.DB.Close()
}

func (db *Database) Begin(ctx context.Context, write bool) (*Tx, error) {
	opt := &sql.TxOptions{}
	if db.IsMySQL() {
		opt.Isolation = sql.LevelRepeatableRead
		if write {
			opt.Isolation = sql.LevelReadCommitted
		}
	} else if write {
		opt.Isolation = sql.LevelSerializable
	}
	tx, err := db.BeginTx(ctx, opt)
	if err != nil {
		return nil, err
	}
	return &Tx{tx, db.Dialect}, nil
}
