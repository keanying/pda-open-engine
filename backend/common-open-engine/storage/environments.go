/**
 * [INPUT]: 公共池、环境池、启用顺序和库名映射。
 * [OUTPUT]: CheckInstances 只读核对实例、可见性和双向绑定。OpenInstances 恢复事务并迁移。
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
	return ValidateTargets(platform, names, nil)
}

// 配置阶段以地址判重，启动阶段再以实际 MySQL 实例标识判重。
func ValidateTargets(platform string, names, instances map[string]string) error {
	if len(names) == 0 {
		return errors.New("至少需要一个环境库")
	}
	used := map[string]bool{}
	check := func(stage, name string) error {
		if !databaseName.MatchString(name) {
			return errors.New("MySQL 库名仅允许 1 至 64 位字母、数字和下划线")
		}
		instance := instances[stage]
		if instance == "" {
			instance = instances[""]
		}
		key := strings.ToLower(instance + "/" + name)
		if used[key] || slices.Contains([]string{"sys", "information_schema", "mysql", "performance_schema"}, strings.ToLower(name)) {
			return fmt.Errorf("MySQL 库 %s 在同一实例重复或属于系统库", name)
		}
		used[key] = true
		return nil
	}
	if err := check("", platform); err != nil {
		return err
	}
	for stage, name := range names {
		if !slices.Contains([]string{"dev", "pre", "prod"}, stage) {
			return fmt.Errorf("未知环境 %q", stage)
		}
		if err := check(stage, name); err != nil {
			return fmt.Errorf("environments.databases.%s: %w", stage, err)
		}
	}
	return nil
}

func CheckPlatform(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string) error {
	return CheckInstances(ctx, pool, platform, enabled, names, nil)
}

func OpenPlatform(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string) (*Database, error) {
	return OpenInstances(ctx, pool, platform, enabled, names, nil)
}

// -check-data 不执行恢复、DDL 或数据复制。
func CheckInstances(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string, pools map[string]*sql.DB) error {
	db, err := inspect(ctx, pool, platform, enabled, names, pools, false)
	if err != nil {
		return err
	}
	return db.checkBindings(ctx, enabled)
}

func OpenInstances(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string, pools map[string]*sql.DB) (*Database, error) {
	db, err := inspect(ctx, pool, platform, enabled, names, pools, true)
	if err != nil {
		return nil, err
	}
	if err = db.checkBindings(ctx, enabled); err != nil {
		return nil, err
	}
	if err = db.migrate(ctx, scripts); err != nil {
		return nil, fmt.Errorf("MySQL 公共库 %s 初始化失败: %w", platform, err)
	}
	for _, stage := range enabled {
		dst, _ := db.In(stage)
		if err = dst.migrateSequence(ctx, scripts, "ddl/environment"); err != nil {
			return nil, fmt.Errorf("初始化 %s 环境库 %s: %w", stage, dst.Name(), err)
		}
	}
	if err = db.bind(ctx, enabled); err != nil {
		return nil, fmt.Errorf("绑定环境库失败: %w", err)
	}
	return db, nil
}

func inspect(ctx context.Context, pool *sql.DB, platform string, enabled []string, names map[string]string, pools map[string]*sql.DB, recoverWrites bool) (*Database, error) {
	if pool == nil || len(enabled) != len(names) || len(names) == 0 {
		return nil, errors.New("环境映射或 MySQL 连接无效")
	}
	r := &routing{platform: platform, public: pool, pools: maps.Clone(pools), names: maps.Clone(names), instances: map[string]string{}, bindings: map[string]string{}}
	db := &Database{pool, Dialect{database: platform, routes: r}}
	for k, p := range pools {
		if p == nil || p == pool || !slices.Contains(enabled, k) {
			return nil, fmt.Errorf("环境 %s 的独立连接无效", k)
		}
	}
	for i, stage := range append([]string{""}, enabled...) {
		dst := db
		if i > 0 {
			if names[stage] == "" || slices.Contains(enabled[:i-1], stage) {
				return nil, errors.New("环境库缺失或重复")
			}
			dst, _ = db.In(stage)
		}
		var active, uuid string
		if err := dst.QueryRowContext(ctx, "SELECT DATABASE(),@@server_uuid").Scan(&active, &uuid); err != nil {
			return nil, fmt.Errorf("检查 MySQL %s 库 %s: %w", stage, dst.Name(), err)
		}
		expected := platform
		if dst.Remote() {
			expected = dst.Name()
			var detached bool
			if err := dst.QueryRowContext(ctx, "SELECT @@xa_detach_on_prepare").Scan(&detached); err != nil || !detached {
				return nil, fmt.Errorf("%s 独立连接需要 MySQL 8.0.29+ 并开启 xa_detach_on_prepare", stage)
			}
		}
		if uuid == "" || active != expected {
			return nil, fmt.Errorf("MySQL %s 实例标识或默认库与配置不一致", stage)
		}
		r.instances[stage] = uuid
		var visible string
		if err := dst.QueryRowContext(ctx, "SELECT schema_name FROM information_schema.schemata WHERE schema_name=?", dst.Name()).Scan(&visible); err != nil || visible != dst.Name() {
			return nil, fmt.Errorf("%s 库 %s 不存在、大小写不一致或不可访问，请先建库并授权", stage, dst.Name())
		}
	}
	if err := ValidateTargets(platform, names, r.instances); err != nil {
		return nil, err
	}
	exists, err := db.hasTable(ctx, "src_opr_pda_decision_f")
	if err != nil {
		return nil, err
	}
	if exists {
		if err = db.resolveDecision(ctx, "", recoverWrites); err != nil {
			return nil, err
		}
	}
	return db, nil
}

func (db *Database) hasTable(ctx context.Context, table string) (bool, error) {
	var ok bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema=? AND table_name=?)", db.Name(), table).Scan(&ok)
	return ok, err
}

func (db *Database) checkBindings(ctx context.Context, enabled []string) error {
	if other, err := db.hasTable(ctx, "src_opr_pda_binding_f"); err != nil {
		return err
	} else if other {
		return errors.New("环境库不能用作公共库")
	}
	registry, err := db.hasTable(ctx, "src_opr_pda_environment_f")
	if err != nil {
		return err
	}
	for _, stage := range enabled {
		dst, _ := db.In(stage)
		if other, err := dst.hasTable(ctx, "src_opr_pda_environment_f"); err != nil {
			return err
		} else if other {
			return fmt.Errorf("公共库不能用作 %s 环境库", stage)
		}
		binding, err := dst.hasTable(ctx, "src_opr_pda_binding_f")
		if err != nil {
			return err
		}
		var name, owner, bound, left, right string
		if registry {
			col, err := db.bindingColumn(ctx, "src_opr_pda_environment_f")
			if err != nil {
				return err
			}
			err = db.QueryRowContext(ctx, db.SQL("SELECT database_name,"+col+" FROM pda.src_opr_pda_environment_f WHERE stage_code=?", ""), stage).Scan(&name, &left)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if binding {
			col, err := dst.bindingColumn(ctx, "src_opr_pda_binding_f")
			if err != nil {
				return err
			}
			err = dst.QueryRowContext(ctx, dst.SQL("SELECT platform_name,stage_code,"+col+" FROM pda.src_opr_pda_binding_f WHERE binding_no=1", "")).Scan(&owner, &bound, &right)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if (name != "" || owner != "") && (name != dst.Name() || owner != db.Name() || bound != stage || left != right) {
			return fmt.Errorf("%s 环境库 %s 的双向绑定不一致，请核对公共库、实例与备份", stage, dst.Name())
		}
	}
	return nil
}

// 升级前的绑定表没有随机标识。只读预检必须能识别旧版。
func (db *Database) bindingColumn(ctx context.Context, table string) (string, error) {
	var exists bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=? AND table_name=? AND column_name='binding_id')", db.Name(), table).Scan(&exists)
	if !exists {
		return "''", err
	}
	return "COALESCE(binding_id,'')", err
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
		var platform, owner, name, leftID, rightID string
		left := tx.QueryRow(tx.SQL("SELECT database_name,COALESCE(binding_id,'') FROM pda.src_opr_pda_environment_f WHERE stage_code=?", ""), stage).Scan(&name, &leftID)
		right := env.QueryRow(env.SQL("SELECT platform_name,stage_code,COALESCE(binding_id,'') FROM pda.src_opr_pda_binding_f WHERE binding_no=1 FOR UPDATE", "")).Scan(&platform, &owner, &rightID)
		if left != nil && !errors.Is(left, sql.ErrNoRows) {
			return left
		}
		if right != nil && !errors.Is(right, sql.ErrNoRows) {
			return right
		}
		if left == nil || right == nil {
			if name != env.Name() || platform != db.Name() || owner != stage || leftID != rightID {
				return fmt.Errorf("%s 库 %s 的双向绑定不一致，请核对库名与备份", stage, env.Name())
			}
			db.routes.bindings[stage] = leftID
			if leftID == "" {
				id, err := newID()
				if err != nil {
					return err
				}
				db.routes.bindings[stage] = id
				if _, err = tx.Exec(tx.SQL("UPDATE pda.src_opr_pda_environment_f SET binding_id=? WHERE stage_code=?", ""), id, stage); err != nil {
					return err
				}
				if _, err = env.Exec(env.SQL("UPDATE pda.src_opr_pda_binding_f SET binding_id=? WHERE binding_no=1", ""), id); err != nil {
					return err
				}
			}
			continue
		}
		id, err := newID()
		if err != nil {
			return err
		}
		db.routes.bindings[stage] = id
		if _, err = env.Exec(env.SQL("INSERT INTO pda.src_opr_pda_binding_f(binding_no,platform_name,stage_code,binding_id) VALUES(1,?,?,?)", ""), db.Name(), stage, id); err != nil {
			return err
		}
		if err = ImportDevelopment(tx, stage); err != nil {
			return fmt.Errorf("导入 %s 开发数据: %w", stage, err)
		}
		if err = importAccess(tx, env, stage); err != nil {
			return fmt.Errorf("导入 %s 授权: %w", stage, err)
		}
		if _, err = tx.Exec(tx.SQL("INSERT INTO pda.src_opr_pda_environment_f(stage_code,database_name,binding_id) VALUES(?,?,?)", ""), stage, env.Name(), id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
