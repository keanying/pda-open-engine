/**
 * [INPUT]: MySQL 公共库连接、启用顺序和服务端库名映射。
 * [OUTPUT]: CheckPlatform 只读核对库名、可见性和双向绑定。OpenPlatform 迁移各库并绑定。
 * [POS]: 只在启动阶段绑定。HTTP 和调度器都不能提交库名或修改连接的默认库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func ValidateNames(platform string, names map[string]string) error {
	if len(names) == 0 {
		return errors.New("至少需要一个环境库")
	}
	used := map[string]bool{"sys": true, "information_schema": true, "mysql": true, "performance_schema": true}
	check := func(name string) error {
		if !databaseName.MatchString(name) {
			return errors.New("MySQL 库名仅允许 1 至 64 位字母、数字和下划线")
		}
		key := strings.ToLower(name)
		if used[key] {
			return fmt.Errorf("MySQL 库 %s 重复或属于系统库，公共库和各环境必须分库", name)
		}
		used[key] = true
		return nil
	}
	if err := check(platform); err != nil {
		return err
	}
	for stage, name := range names {
		if !slices.Contains([]string{"dev", "pre", "prod"}, stage) {
			return fmt.Errorf("未知环境 %q", stage)
		}
		if err := check(name); err != nil {
			return fmt.Errorf("environments.databases.%s: %w", stage, err)
		}
	}
	return nil
}

// CheckPlatform 也供 -check-data 调用。先验证全部库，再允许执行第一个 DDL。
func CheckPlatform(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string) error {
	if err := ValidateNames(platform, names); err != nil {
		return err
	}
	if len(enabled) != len(names) || pool == nil {
		return errors.New("环境映射或 MySQL 连接无效")
	}
	tx, err := pool.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var active string
	if err = tx.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&active); err != nil {
		return err
	}
	if active != platform {
		return errors.New("当前连接的默认库与平台公共库不一致")
	}
	// 版本表和环境表在首次部署时还不存在。已登记的双向绑定必须同时存在。
	const table = "SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema=? AND table_name=?)"
	var registry, binding bool
	if err = tx.QueryRowContext(ctx, table, platform, "src_opr_pda_binding_f").Scan(&binding); err != nil {
		return err
	}
	if binding {
		return fmt.Errorf("环境库 %s 不能用作平台公共库", platform)
	}
	if err = tx.QueryRowContext(ctx, table, platform, "src_opr_pda_environment_f").Scan(&registry); err != nil {
		return err
	}
	for i, stage := range enabled {
		name := names[stage]
		if name == "" || slices.Contains(enabled[:i], stage) {
			return errors.New("环境库缺失或重复")
		}
		var visible string
		err = tx.QueryRowContext(ctx, "SELECT schema_name FROM information_schema.schemata WHERE schema_name=?", name).Scan(&visible)
		if errors.Is(err, sql.ErrNoRows) || err == nil && visible != name {
			return fmt.Errorf("%s 环境库 %s 不存在、大小写不一致或不可访问，请先建库并授权", stage, name)
		}
		if err != nil {
			return fmt.Errorf("检查环境库 %s: %w", name, err)
		}
		var otherPlatform bool
		if err = tx.QueryRowContext(ctx, table, name, "src_opr_pda_environment_f").Scan(&otherPlatform); err != nil {
			return err
		}
		if otherPlatform {
			return fmt.Errorf("公共库 %s 不能用作 %s 环境库", name, stage)
		}
		if err = tx.QueryRowContext(ctx, table, name, "src_opr_pda_binding_f").Scan(&binding); err != nil {
			return err
		}
		var prior, registered, owner, bound string
		if registry {
			q := Dialect{database: platform}.SQL("SELECT stage_code,database_name FROM pda.src_opr_pda_environment_f WHERE stage_code=? OR database_name=?", "")
			err = tx.QueryRowContext(ctx, q, stage, name).Scan(&registered, &prior)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if binding {
			q := Dialect{database: name}.SQL("SELECT platform_name,stage_code FROM pda.src_opr_pda_binding_f WHERE binding_no=1", "")
			err = tx.QueryRowContext(ctx, q).Scan(&owner, &bound)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if (prior != "" || owner != "") && (prior != name || registered != stage || owner != platform || bound != stage) {
			return fmt.Errorf("%s 环境库 %s 的双向绑定不一致，请核对公共库、库名与备份", stage, name)
		}
	}
	return nil
}

// 使用同一池的完整限定名。迁移后在业务事务内再次校验，防止并发绑定。
func OpenPlatform(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string) (*Database, error) {
	if err := CheckPlatform(ctx, pool, platform, enabled, names); err != nil {
		return nil, err
	}
	db, err := Open(ctx, pool, platform)
	if err != nil {
		return nil, err
	}
	db.routes = &routing{platform: platform, names: maps.Clone(names)}
	for _, stage := range enabled {
		dst, err := db.In(stage)
		if err != nil {
			return nil, err
		}
		if err = dst.migrateSequence(ctx, scripts, "ddl/environment"); err != nil {
			return nil, fmt.Errorf("初始化 %s 环境库 %s: %w", stage, dst.Name(), err)
		}
	}
	if err = db.bind(ctx, enabled); err != nil {
		return nil, fmt.Errorf("绑定环境库失败: %w", err)
	}
	return db, nil
}

func (db *Database) bind(ctx context.Context, enabled []string) error {
	tx, err := db.Begin(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 用平台版本行串行化首次复制。单个进程失败时回滚全部数据和双向绑定。
	var revision int
	if err = tx.QueryRow(tx.SQL("SELECT version_no FROM pda.src_opr_pda_schema_version_f WHERE version_no=9 FOR UPDATE", "")).Scan(&revision); err != nil {
		return err
	}
	for _, stage := range enabled {
		env, err := tx.In(stage)
		if err != nil {
			return err
		}
		var platform, owner, name string
		left := tx.QueryRow(tx.SQL("SELECT database_name FROM pda.src_opr_pda_environment_f WHERE stage_code=?", ""), stage).Scan(&name)
		right := tx.QueryRow(env.SQL("SELECT platform_name,stage_code FROM pda.src_opr_pda_binding_f WHERE binding_no=1 FOR UPDATE", "")).Scan(&platform, &owner)
		if left != nil && !errors.Is(left, sql.ErrNoRows) {
			return left
		}
		if right != nil && !errors.Is(right, sql.ErrNoRows) {
			return right
		}
		if left == nil || right == nil {
			if name != env.Name() || platform != db.Name() || owner != stage {
				return fmt.Errorf("%s 库 %s 的双向绑定不一致，请核对库名与备份", stage, env.Name())
			}
			continue
		}
		if _, err = tx.Exec(env.SQL("INSERT INTO pda.src_opr_pda_binding_f(binding_no,platform_name,stage_code) VALUES(1,?,?)", ""), db.Name(), stage); err != nil {
			return err
		}
		if err = ImportDevelopment(tx, stage); err != nil {
			return fmt.Errorf("导入 %s 开发数据: %w", stage, err)
		}
		if err = importAccess(env, stage); err != nil {
			return fmt.Errorf("导入 %s 授权: %w", stage, err)
		}
		if _, err = tx.Exec(tx.SQL("INSERT INTO pda.src_opr_pda_environment_f(stage_code,database_name) VALUES(?,?)", ""), stage, env.Name()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
