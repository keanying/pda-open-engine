/**
 * [INPUT]: 内嵌业务库 DDL、模拟文件系统和 testdb 提供的空库。
 * [OUTPUT]: 验证脚本注释、库名、公共库与环境库版本顺序、单库与环境库审计表及基线消息表一致性、审批与调度索引列序、并发升级与故障保护。
 * [POS]: 默认离线。显式启用时运行 MySQL 升级测试。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"pda-open-engine/backend/test/testdb"
)

func TestScriptContract(t *testing.T) {
	versions, err := readFiles(scripts)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) < 14 {
		t.Fatal("缺少基础业务库版本")
	}
	env, err := readSequence(scripts, "ddl/environment")
	if err != nil || len(env) != 11 {
		t.Fatal("请核对环境库版本与测试范围", err)
	}
	_, single, _ := strings.Cut(versions[12].sql, "CREATE TABLE ")
	_, partitioned, _ := strings.Cut(env[9].sql, "CREATE TABLE ")
	if single == "" || single != partitioned {
		t.Fatal("单库和环境库的 PDS 审计表定义不一致")
	}
	_, single, _ = strings.Cut(versions[13].sql, "CREATE TABLE ")
	_, partitioned, _ = strings.Cut(env[10].sql, "CREATE TABLE ")
	if single == "" || single != partitioned {
		t.Fatal("单库和环境库的 PDG 基线消息表定义不一致")
	}
	versions = append(versions, env...)
	create := regexp.MustCompile(`(?m)^CREATE TABLE (?:IF NOT EXISTS )?pda\.src_opr_[a-z][a-z0-9_]*_f \($`)
	column := regexp.MustCompile(`^  [a-z][a-z0-9]*(_[a-z0-9]+)+ `)
	for _, v := range versions {
		if !strings.Contains(v.sql, "# 文件   : "+v.file) {
			t.Fatalf("%s 缺少文件头", v.file)
		}
		for _, stmt := range strings.Split(v.sql, "\n-- +statement\n") {
			if !strings.Contains(stmt, "CREATE TABLE") {
				continue
			}
			if !create.MatchString(stmt) || !strings.Contains(stmt, "COMMENT='") {
				t.Fatalf("%s 缺少表注释或库名", v.file)
			}
			for _, line := range strings.Split(stmt, "\n") {
				if strings.HasPrefix(line, "  ") && !strings.Contains(line, "KEY") && (!column.MatchString(line) || !strings.Contains(line, "COMMENT '")) {
					t.Fatalf("%s 列名或注释不符合规范: %s", v.file, line)
				}
			}
		}
	}
	d := Dialect{database: "pda_dev"}
	if d.SQL("FROM pda.src_opr_pdg_stage_f", "") != "FROM `pda_dev`.src_opr_pdg_stage_f" || (Dialect{}).SQL("remote", "main.local") != "main.local" {
		t.Fatal("未按业务库限定表名")
	}
	for _, name := range []string{"", "a.b", "a`", "../../a", strings.Repeat("x", 65)} {
		if databaseName.MatchString(name) {
			t.Fatal("库名校验失败", name)
		}
	}
}

func TestScriptOrderAndLineEndings(t *testing.T) {
	files := fstest.MapFS{"ddl/0000_history.sql": {Data: []byte("header")}, "ddl/0002_gap.sql": {Data: []byte("a\nb")}}
	if _, err := readFiles(files); err == nil {
		t.Fatal("跳过版本")
	}
	files["ddl/0001_test.sql"] = files["ddl/0002_gap.sql"]
	delete(files, "ddl/0002_gap.sql")
	a, err := readFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	files["ddl/0001_test.sql"].Data = []byte("\ufeffa\r\nb")
	b, err := readFiles(files)
	if err != nil || a[1].digest != b[1].digest {
		t.Fatal("跨平台版本不一致", err)
	}
}

// 只接受回环地址和空的临时库。用外部配置显式开启，不复用应用账号和配置。
func TestMySQLMigrations(t *testing.T) {
	pool, name := testdb.Open(t, "PDA_TEST_MYSQL_DATABASE")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var count int
	db := &Database{pool, Dialect{database: name}}
	initial := fstest.MapFS{}
	versions, err := readFiles(scripts)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range versions[:4] {
		initial["ddl/"+v.file] = &fstest.MapFile{Data: []byte(v.sql)}
	}
	if err = db.migrate(ctx, initial); err != nil {
		t.Fatal(err)
	}
	errs := make(chan error, 4)
	for i := 0; i < cap(errs); i++ {
		go func() { _, err := Open(ctx, pool, name); errs <- err }()
	}
	for i := 0; i < cap(errs); i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if err = pool.QueryRowContext(ctx, db.SQL("SELECT COUNT(*) FROM pda.src_opr_pda_schema_version_f WHERE migration_status='applied'", "")).Scan(&count); err != nil || count != len(versions)-1 {
		t.Fatal("重复执行或版本遗漏", count, err)
	}
	if err = pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema=? AND table_name='src_opr_pdg_release_f' AND index_name='idx_target_created'", name).Scan(&count); err != nil || count != 2 {
		t.Fatal("增量索引未创建", err)
	}
	if err = pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema=? AND table_name='src_opr_pdg_audit_f' AND index_name='idx_actor_audit'", name).Scan(&count); err != nil || count != 2 {
		t.Fatal("账号审计索引未创建", err)
	}
	assertIndex(t, db, "pdg_notice", "idx_inbox", "stage_code:A,workspace_id:A,account_id:A,changed_time:A")
	assertIndex(t, db, "pdg_notice", "idx_day", "stage_code:A,workspace_id:A,business_day:A")
	assertIndex(t, db, "pdg_release", "idx_applicant_history", "applicant_id:A,source_code:A,created_time:D,ticket_id:A")
	if err = pool.QueryRowContext(ctx, db.SQL("SELECT COUNT(*) FROM pda.src_opr_pds_task_policy_f", "")).Scan(&count); err != nil || count != 0 {
		t.Fatal("新建任务配置表初始化错误", err)
	}
	if err = pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=? AND table_comment<>''", name).Scan(&count); err != nil || count < 15 {
		t.Fatal("业务表缺失或表注释不全", count, err)
	}
	if err = pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=? AND column_comment=''", name).Scan(&count); err != nil || count != 0 {
		t.Fatal("有字段缺少注释", count, err)
	}
	if err = db.migrate(ctx, initial); err == nil || !strings.Contains(err.Error(), "禁止") {
		t.Fatal("未拒绝降级", err)
	}
	initial["ddl/"+versions[1].file].Data = []byte("changed")
	if err = db.migrate(ctx, initial); err == nil || !strings.Contains(err.Error(), "内容") {
		t.Fatal("未拒绝历史脚本改写", err)
	}
	for _, v := range versions {
		initial["ddl/"+v.file] = &fstest.MapFile{Data: []byte(v.sql)}
	}
	initial[fmt.Sprintf("ddl/%04d_failed.sql", len(versions))] = &fstest.MapFile{Data: []byte("INVALID STATEMENT")}
	if err = db.migrate(ctx, initial); err == nil {
		t.Fatal("错误 DDL 被标记为成功")
	}
	if err = db.migrate(ctx, initial); err == nil || !strings.Contains(err.Error(), "未完整") {
		t.Fatal("未拒绝未完成迁移", err)
	}
}

func assertIndex(t *testing.T, db *Database, table, index, want string) {
	t.Helper()
	const columns = `SELECT GROUP_CONCAT(CONCAT(column_name,':',collation) ORDER BY seq_in_index)
 FROM information_schema.statistics WHERE table_schema=? AND table_name=? AND index_name=?`
	var got string
	err := db.QueryRow(columns, db.Name(), "src_opr_"+table+"_f", index).Scan(&got)
	if err != nil || got != want {
		t.Fatalf("%s.%s.%s 索引列或方向错误，实际 %s，预期 %s，%v", db.Name(), table, index, got, want, err)
	}
}
