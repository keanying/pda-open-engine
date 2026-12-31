/**
 * [INPUT]: 经过认证的 MySQL 连接池和配置库名，或本机离线连接。
 * [OUTPUT]: Open 初始化公共库。SQL 固定库名。In 选择方言和连接池。CacheScope 标识实例与绑定。
 * [POS]: 不接收外部表名。多个模块复用 MySQL 连接池，各自持有离线文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Dialect struct {
	database string
	stage    string
	routes   *routing
}

type routing struct {
	platform  string
	names     map[string]string
	public    *sql.DB
	pools     map[string]*sql.DB
	instances map[string]string
	bindings  map[string]string
}

// ForStage 只从启动时验证的映射选库。离线库沿用数据行中的环境条件。
func (d Dialect) ForStage(stage string) (Dialect, error) {
	if d.routes == nil {
		return d, nil
	}
	name, ok := d.routes.names[stage]
	if !ok {
		return Dialect{}, errors.New("环境未启用")
	}
	d.database, d.stage = name, stage
	return d, nil
}

func (d Dialect) Platform() Dialect {
	if d.routes != nil {
		d.database, d.stage = d.routes.platform, ""
	}
	return d
}

// 比较缓存会再对整个键做摘要。这里不包含地址、用户名或密码。
func (d Dialect) CacheScope() string {
	if d.routes == nil {
		return d.Name()
	}
	key, _ := json.Marshal([]any{d.routes.platform, d.routes.instances, d.routes.bindings})
	return string(key)
}

func (d Dialect) Partitioned() bool { return d.routes != nil }

func (db *Database) In(stage string) (*Database, error) {
	d, err := db.ForStage(stage)
	if err != nil {
		return nil, err
	}
	if d.routes == nil {
		return db, nil
	}
	return &Database{d.pool(), d}, nil
}

func (d Dialect) pool() *sql.DB {
	if pool := d.routes.pools[d.stage]; pool != nil {
		return pool
	}
	return d.routes.public
}

func (db *Database) Stage() string { return db.stage }

func (db *Database) Root() *Database {
	if db.routes == nil || db.stage == "" {
		return db
	}
	return &Database{db.routes.public, db.Platform()}
}

func (d Dialect) Remote() bool { return d.routes != nil && d.routes.pools[d.stage] != nil }

func (d Dialect) IsMySQL() bool { return d.database != "" }

func (d Dialect) Name() string { return d.database }

// SQL 只替换脚本中固定的库名。表名由源码给定，业务数据仍用参数绑定。
func (d Dialect) SQL(mysql, local string) string {
	if !d.IsMySQL() {
		return local
	}
	mysql = strings.ReplaceAll(mysql, "platform.src_opr_", "`"+d.Platform().database+"`.src_opr_")
	return strings.ReplaceAll(mysql, "pda.src_opr_", "`"+d.database+"`.src_opr_")
}

type Database struct {
	*sql.DB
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
	if db.routes != nil && db.stage == "" && len(db.routes.pools) > 0 {
		return db.beginGroup(ctx, write)
	}
	return db.BeginLocal(ctx, write)
}

// BeginLocal 限于当前连接。会话、个人记录和实例心跳不参与跨实例协调。
func (db *Database) BeginLocal(ctx context.Context, write bool) (*Tx, error) {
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
	return &Tx{executor: tx, Dialect: db.Dialect, ctx: ctx, root: tx}, nil
}
