/**
 * [INPUT]: 内嵌公共库和环境库的独立 SQL 序列、已校验的库名和按环境选择的 MySQL 连接。
 * [OUTPUT]: 按编号执行新脚本，校验历史摘要，阻止带着未完成的 DDL 启动。
 * [POS]: 主程序与独立服务共享同一把库级启动锁，在线请求不经过迁移。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

//go:embed ddl/*.sql ddl/environment/*.sql
var scripts embed.FS

type revision struct {
	number            int
	file, digest, sql string
}

func readFiles(files fs.FS) ([]revision, error) {
	return readSequence(files, "ddl")
}

func readSequence(files fs.FS, dir string) ([]revision, error) {
	names, err := fs.Glob(files, dir+"/*.sql")
	if dir != "ddl" {
		names = append([]string{"ddl/0000_history.sql"}, names...)
	}
	if err != nil || len(names) < 2 {
		return nil, errors.New("缺少业务库结构脚本")
	}
	versions := make([]revision, 0, len(names))
	for i, path := range names {
		file := path[strings.LastIndexByte(path, '/')+1:]
		if !strings.HasPrefix(file, fmt.Sprintf("%04d_", i)) {
			return nil, fmt.Errorf("结构版本不连续: %s", file)
		}
		raw, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		// 保证 Windows 和 Linux 对同一 Git 文本计算相同的版本摘要。
		content := strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r\n", "\n")
		versions = append(versions, revision{i, file, fmt.Sprintf("%x", sha256.Sum256([]byte(content))), content})
	}
	return versions, nil
}

// DDL 在 MySQL 中会隐式提交。锁、版本写入与 DDL 必须固定在同一连接。
func (db *Database) migrate(ctx context.Context, files fs.FS) error {
	return db.migrateSequence(ctx, files, "ddl")
}

func (db *Database) migrateSequence(ctx context.Context, files fs.FS, dir string) error {
	versions, err := readSequence(files, dir)
	if err != nil {
		return err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var active string
	if err = conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&active); err != nil {
		return err
	}
	expected := db.Platform().Name()
	if db.Remote() {
		expected = db.Name()
	}
	if active != expected {
		return errors.New("当前连接的业务库与配置不一致")
	}
	key := sha256.Sum256([]byte(strings.ToLower(db.database)))
	lockName := fmt.Sprintf("pda:ddl:%x", key[:24])
	var got int
	if err = conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 30)", lockName).Scan(&got); err != nil {
		return err
	}
	if got != 1 {
		return errors.New("等待其他进程初始化业务库超时")
	}
	defer func() {
		release, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var released int
		if err := conn.QueryRowContext(release, "SELECT RELEASE_LOCK(?)", lockName).Scan(&released); err != nil || released != 1 {
			// 不能将仍可能持有命名锁的连接放回池中。
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	if _, err = conn.ExecContext(ctx, db.SQL(versions[0].sql, "")); err != nil {
		return err
	}
	done, err := db.history(ctx, conn, versions)
	if err != nil {
		return err
	}
	for _, v := range versions[done+1:] {
		if err = db.apply(ctx, conn, v); err != nil {
			return fmt.Errorf("执行 %s 失败: %w", v.file, err)
		}
		log.Info().Str("script", v.file).Int("version", v.number).Msg("MySQL 结构变更完成")
	}
	log.Info().Str("database", db.database).Int("version", len(versions)-1).Int("applied", len(versions)-1-done).Msg("MySQL 业务表已就绪")
	return nil
}

func (db *Database) history(ctx context.Context, conn *sql.Conn, versions []revision) (int, error) {
	rows, err := conn.QueryContext(ctx, db.SQL("SELECT version_no,script_name,script_digest,migration_status FROM pda.src_opr_pda_schema_version_f ORDER BY version_no", ""))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	done := 0
	for rows.Next() {
		var v revision
		var status string
		if err = rows.Scan(&v.number, &v.file, &v.digest, &status); err != nil {
			return 0, err
		}
		if v.number != done+1 || v.number >= len(versions) {
			return 0, fmt.Errorf("数据库版本 %d 与程序不匹配，禁止跳过版本或降级", v.number)
		}
		expected := versions[v.number]
		if v.file != expected.file || v.digest != expected.digest {
			return 0, fmt.Errorf("%s 内容与已执行版本不符，请恢复原文件并追加新版本", v.file)
		}
		if status != "applied" {
			return 0, fmt.Errorf("%s 未完整执行，请先核对业务库结构和迁移记录", v.file)
		}
		done = v.number
	}
	return done, rows.Err()
}

func (db *Database) apply(ctx context.Context, conn *sql.Conn, v revision) error {
	_, err := conn.ExecContext(ctx, db.SQL("INSERT INTO pda.src_opr_pda_schema_version_f(version_no,script_name,script_digest,migration_status) VALUES(?,?,?,'applying')", ""), v.number, v.file, v.digest)
	if err != nil {
		return err
	}
	// 用独立的分隔行划分语句，不拆分注释或字符串中的分号，也不打开驱动的多语句选项。
	for _, stmt := range strings.Split(v.sql, "\n-- +statement\n") {
		if _, err = conn.ExecContext(ctx, db.SQL(stmt, "")); err != nil {
			return err
		}
	}
	_, err = conn.ExecContext(ctx, db.SQL("UPDATE pda.src_opr_pda_schema_version_f SET migration_status='applied',applied_time=CURRENT_TIMESTAMP(3) WHERE version_no=?", ""), v.number)
	return err
}
