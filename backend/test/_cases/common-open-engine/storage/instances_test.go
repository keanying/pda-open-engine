/**
 * [INPUT]: 单独预建的本机测试库、环境专属连接与公共库旧数据。
 * [OUTPUT]: 验证同名库隔离、各库调度与审计索引列序、连接误配、迁移原子性和 XA 准备后进程退出的恢复。
 * [POS]: 只针对 testdb 指定的空库。模拟应答丢失，验证重启和鉴权前两条恢复路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"maps"
	"testing"

	"pda-open-engine/backend/test/testdb"
)

func TestMySQLInstanceRecovery(t *testing.T) {
	ctx := context.Background()
	pool, public, names, pools := testdb.Topology(t, "xa")
	stages := []string{"dev", "pre", "prod"}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	base, err := Open(ctx, pool, public)
	must(err)
	_, err = base.Exec(base.SQL("INSERT INTO pda.src_opr_pds_request_f(provider_type,request_id,account_id,revision_no,request_type,claim_key,request_state,request_body,created_time,expire_time,export_body) VALUES('demo','req1','old',1,'model',NULL,'pending','{}',1,0,NULL)", ""))
	must(err)
	for _, stage := range stages {
		_, err = base.Exec(base.SQL("INSERT INTO pda.src_opr_pdg_workspace_f(stage_code,workspace_id,summary_body,workspace_body,operation_body,query_body) VALUES(?,?,'{}','{}','{}','{}')", ""), stage, "workspace_"+stage)
		must(err)
	}
	open := func() *Database {
		t.Helper()
		db, err := OpenInstances(ctx, pool, public, stages, names, pools)
		must(err)
		return db
	}
	db := open()
	scope := db.CacheScope()
	if scope == public || open().CacheScope() != scope {
		t.Fatal("数据库缓存标识未绑定或重启后不稳定")
	}
	for _, stage := range stages {
		env, err := db.In(stage)
		must(err)
		assertIndex(t, env, "pdg_run", "idx_workspace_history", "workspace_id:A,live_status:D,run_no:D,plan_id:A")
		assertIndex(t, env, "pdg_run", "idx_workspace_heartbeat", "workspace_id:A,live_status:A,heartbeat_time:A")
		assertIndex(t, env, "pdg_outcome", "idx_outcome_latest", "workspace_id:A,engine_type:A,finished_time:D,target_id:A")
		assertIndex(t, env, "pdg_outcome", "idx_outcome_expiry", "workspace_id:A,finished_time:A")
		assertIndex(t, env, "pds_request", "idx_grant_revision", "provider_type:A,account_id:A,request_state:A,revision_no:A,expire_time:A")
		assertIndex(t, env, "pds_audit", "idx_query", "provider_type:A,stage_code:A,query_id:A,audit_no:A")
		assertIndex(t, env, "pds_audit", "idx_request", "provider_type:A,stage_code:A,request_id:A,audit_no:A")
		var space string
		must(env.QueryRow(env.SQL("SELECT workspace_id FROM pda.src_opr_pdg_workspace_f", "")).Scan(&space))
		if space != "workspace_"+stage {
			t.Fatal("工作区串库", stage, space)
		}
		var requests int
		must(env.QueryRow(env.SQL("SELECT COUNT(*) FROM pda.src_opr_pds_request_f", "")).Scan(&requests))
		if requests != map[string]int{"dev": 1}[stage] {
			t.Fatal("历史申请串库")
		}
	}
	// 开启独立连接前的库没有绑定标识。升级只补标识，不能重复导入。
	_, err = db.Exec(db.SQL("UPDATE pda.src_opr_pda_environment_f SET binding_id=NULL WHERE stage_code='dev'", ""))
	must(err)
	prev, err := db.In("dev")
	must(err)
	if CheckInstances(ctx, pool, public, stages, names, pools) == nil {
		t.Fatal("绑定标识不匹配")
	}
	_, err = prev.Exec(prev.SQL("UPDATE pda.src_opr_pda_binding_f SET binding_id=NULL", ""))
	must(err)
	db = open()
	if scope == db.CacheScope() {
		t.Fatal("绑定变更没有隔离缓存")
	}
	if len(pools) == 0 {
		return
	}
	if pools["dev"] != nil && pools["pre"] != nil {
		wrong := maps.Clone(pools)
		wrong["dev"], wrong["pre"] = wrong["pre"], wrong["dev"]
		if CheckInstances(ctx, pool, public, stages, names, wrong) == nil {
			t.Fatal("同名库互换后预检未阻止")
		}
		wrong["dev"] = wrong["pre"]
		if CheckInstances(ctx, pool, public, stages, names, wrong) == nil {
			t.Fatal("同一实例同名库重复绑定")
		}
	}
	// 模拟写入后环境绑定发生变化。提交前必须回滚公共库与全部业务库。
	for stage := range pools {
		target, err := db.In(stage)
		must(err)
		id := db.routes.bindings[stage]
		_, err = target.Exec(target.SQL("UPDATE pda.src_opr_pda_binding_f SET binding_id=NULL", ""))
		must(err)
		tx, err := db.Begin(ctx, true)
		must(err)
		defer tx.Rollback()
		_, err = tx.Exec(tx.SQL("INSERT INTO pda.src_opr_pdg_stage_f(stage_code) VALUES('dev')", ""))
		must(err)
		for _, key := range stages {
			branch, err := tx.In(key)
			must(err)
			_, err = branch.Exec(branch.SQL("INSERT INTO pda.src_opr_pdg_tick_f VALUES('verify','plan',10)", ""))
			must(err)
		}
		if tx.Commit() == nil {
			t.Fatal("绑定失效时错误提交")
		}
		var count int
		must(db.QueryRow(db.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_stage_f", "")).Scan(&count))
		if count != 0 {
			t.Fatal("公共库没有回滚")
		}
		_, err = target.Exec(target.SQL("UPDATE pda.src_opr_pda_binding_f SET binding_id=?", ""), id)
		must(err)
		break
	}
	for round, commit := range []bool{false, true, true} {
		tx, err := db.Begin(ctx, true)
		must(err)
		defer tx.Rollback()
		for _, stage := range stages {
			target, err := tx.In(stage)
			must(err)
			_, err = target.Exec(target.SQL("INSERT INTO pda.src_opr_pdg_tick_f VALUES('verify','plan',10)", ""))
			must(err)
		}
		c := tx.group.writer
		must(c.prepare(ctx, tx.root))
		if commit {
			must(tx.root.Commit())
			// 首个分支已成功但客户端没收到回执。重放应核对 last_transaction。
			for _, b := range c.branches {
				_, err = b.conn.ExecContext(ctx, "XA COMMIT "+b.xid)
				must(err)
				break
			}
		} else {
			must(tx.root.Rollback())
		}
		tx.group.done = true
		c.close()
		if CheckInstances(ctx, pool, public, stages, names, pools) == nil {
			t.Fatal("只读检查应报告未完成的事务")
		}
		if round == 2 {
			must(db.EnsureCommitted(ctx))
		} else {
			db = open()
		}
		must(CheckInstances(ctx, pool, public, stages, names, pools))
		for _, stage := range stages {
			env, err := db.In(stage)
			must(err)
			var count int
			must(env.QueryRow(env.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_tick_f", "")).Scan(&count))
			if count != map[bool]int{false: 0, true: 1}[commit] {
				t.Fatalf("恢复错误 %s commit=%t count=%d", stage, commit, count)
			}
			if round == 1 {
				_, err = env.Exec(env.SQL("DELETE FROM pda.src_opr_pdg_tick_f WHERE workspace_id='verify'", ""))
				must(err)
			}
		}
	}
}
