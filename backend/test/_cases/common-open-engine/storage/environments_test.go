/**
 * [INPUT]: 四个测试空库、原单库版本和模拟的旧业务记录。
 * [OUTPUT]: 验证只读预检、库名约束、双向绑定、旧数据一次分配、重启、隔离及事务回滚。
 * [POS]: 仅操作 testdb 限定的回环测试实例。网页请求无法传入真实库名。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"pda-open-engine/backend/test/testdb"
)

func TestStageRouting(t *testing.T) {
	d := Dialect{database: "platform_core", routes: &routing{platform: "platform_core", names: map[string]string{"pre": "shop_pre", "prod": "shop_prod"}}}
	if _, err := d.ForStage("dev"); err == nil {
		t.Fatal("不可回落到公共库")
	}
	pre, err := d.ForStage("pre")
	if err != nil {
		t.Fatal(err)
	}
	const query = "SELECT * FROM platform.src_opr_pds_account_f JOIN pda.src_opr_pds_access_f"
	if pre.SQL(query, "") != "SELECT * FROM `platform_core`.src_opr_pds_account_f JOIN `shop_pre`.src_opr_pds_access_f" || d.Name() != "platform_core" || pre.Platform().Name() != d.Name() {
		t.Fatal("环境路由改变原连接")
	}
	for _, bad := range []map[string]string{nil, {"prod": "MYSQL"}, {"dev": "PLATFORM_CORE"}, {"pre": "p1", "prod": "P1"}, {"qa": "qa"}, {"dev": "a-b"}} {
		if ValidateNames(d.Name(), bad) == nil {
			t.Fatal("允许错误的环境映射", bad)
		}
	}
}

func TestMySQLUpgradeAndRollback(t *testing.T) {
	ctx := context.Background()
	pool, public, names := testdb.Schemas(t, "legacy")
	stages := []string{"dev", "pre", "prod"}
	if err := CheckPlatform(ctx, pool, public, stages, names); err != nil {
		t.Fatal("空库预检失败", err)
	}
	var tables int
	if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema IN (?,?,?,?)", public, names["dev"], names["pre"], names["prod"]).Scan(&tables); err != nil || tables != 0 {
		t.Fatal("只读预检不应写表", tables, err)
	}
	missing := maps.Clone(names)
	missing["prod"] += "_absent"
	if err := CheckPlatform(ctx, pool, public, stages, missing); err == nil || !strings.Contains(err.Error(), "prod") {
		t.Fatal("预检应指出缺失的环境库", err)
	}
	old := &Database{pool, Dialect{database: public}}
	files := fstest.MapFS{}
	versions, err := readFiles(scripts)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range versions[:9] {
		files["ddl/"+v.file] = &fstest.MapFile{Data: []byte(v.sql)}
	}
	if err = old.migrate(ctx, files); err != nil {
		t.Fatal(err)
	}
	mustExec := func(db *Database, query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, db.SQL(query, ""), args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(db *Database, from string, want int) {
		t.Helper()
		var got int
		if err := db.QueryRowContext(ctx, db.SQL("SELECT COUNT(*) FROM pda.src_opr_"+from, "")).Scan(&got); err != nil || got != want {
			t.Fatalf("%s %s 记录数 %d,期望 %d %v", db.Name(), from, got, want, err)
		}
	}
	mustExec(old, "INSERT INTO pda.src_opr_pds_account_f VALUES('demo','old','旧成员',NULL)")
	mustExec(old, `INSERT INTO pda.src_opr_pds_access_f VALUES('demo','old',2,'{"roles":["analyst"]}','admin',10),('demo','old',3,'{"roles":["developer"]}','admin',20)`)
	mustExec(old, `INSERT INTO pda.src_opr_pds_request_f VALUES
 ('demo','a','old',3,'model',NULL,'pending','{"asset":"dim_store"}',1,0,NULL),
 ('demo','b','old',3,'ops',NULL,'pending','{"asset":"pre"}',1,0,NULL)`)
	for _, stage := range stages {
		mustExec(old, "INSERT INTO pda.src_opr_pdg_workspace_f(stage_code,workspace_id,summary_body,workspace_body,operation_body,query_body) VALUES(?,?,'{}','{}','{}','{}')", stage, "w_"+stage)
		mustExec(old, "INSERT INTO pda.src_opr_pdg_run_f(run_id,workspace_id,plan_id,live_status,heartbeat_time,run_body) VALUES(?,?,'',?,1,'{}')", "r_"+stage, "w_"+stage, stage == "prod")
	}
	if _, err := OpenPlatform(ctx, pool, public, stages, names); err == nil || !strings.Contains(err.Error(), "活动实例") {
		t.Fatal("活动实例应停止旧库导入", err)
	}
	count(old, "pda_environment_f", 0)
	count(&Database{pool, Dialect{database: names["dev"]}}, "pdg_workspace_f", 0)
	mustExec(old, "UPDATE pda.src_opr_pdg_run_f SET live_status=0 WHERE run_id='r_prod'")
	// 两个应用同时启动时，旧数据和绑定只能落一次。
	ready := make(chan error, 2)
	for range 2 {
		go func() { _, err := OpenPlatform(ctx, pool, public, stages, names); ready <- err }()
	}
	for range 2 {
		if err := <-ready; err != nil {
			t.Fatal(err)
		}
	}
	db, err := OpenPlatform(ctx, pool, public, stages, names)
	if err != nil {
		t.Fatal(err)
	}
	count(db, "pda_environment_f", 3)
	count(db, "pds_role_f WHERE role_code='developer' AND role_revision=3", 1)
	for _, stage := range stages {
		env, err := db.In(stage)
		if err != nil {
			t.Fatal(err)
		}
		count(env, "pdg_workspace_f", 1)
		count(env, "pdg_run_f WHERE workspace_id='w_"+stage+"'", 1)
		count(env, "pds_access_f", map[string]int{"dev": 2}[stage])
		count(env, "pds_request_f", map[string]int{"dev": 1, "pre": 1}[stage])
	}
	swap := maps.Clone(names)
	swap["dev"], swap["pre"] = swap["pre"], swap["dev"]
	if _, err = OpenPlatform(ctx, pool, public, stages, swap); err == nil {
		t.Fatal("不能交换已绑定的开发和预发库")
	}
	if err = CheckPlatform(ctx, pool, public, []string{"dev"}, map[string]string{"dev": names["pre"]}); err == nil {
		t.Fatal("预检不能用已停用的库替换现有环境")
	}
	pre, _ := db.In("pre")
	mustExec(pre, "UPDATE pda.src_opr_pda_binding_f SET platform_name='other' WHERE binding_no=1")
	if err = CheckPlatform(ctx, pool, public, stages, names); err == nil {
		t.Fatal("预检未拒绝其他平台的库")
	}
	mustExec(pre, "UPDATE pda.src_opr_pda_binding_f SET platform_name=? WHERE binding_no=1", public)
	tx, err := db.Begin(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	src, _ := tx.In("dev")
	dst, _ := tx.In("pre")
	for _, view := range []*Tx{src, dst} {
		if _, err = view.Exec(view.SQL("INSERT INTO pda.src_opr_pdg_tick_f VALUES('verify','plan',10)", "")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = tx.Exec(tx.SQL("INSERT INTO pda.src_opr_pda_environment_f(stage_code,database_name) VALUES('dev','duplicate')", "")); err == nil {
		t.Fatal("应产生唯一键冲突")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"dev", "pre"} {
		env, _ := db.In(stage)
		count(env, "pdg_tick_f", 0)
	}
}
