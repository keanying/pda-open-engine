/**
 * [INPUT]: testdb 显式准备工作流。testdb 本机空库、临时旧库和调度实例。
 * [OUTPUT]: 验证显式导入后关闭导入开关仍能保留任务配置与完整运行摘要、审计、调度去重、心跳、取消、结果裁剪、上线凭据与作业回执。
 * [POS]: 使用真实 MySQL 和本机临时 SQLite，不连接云执行器。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/test/testdb"
)

func TestMySQLJournal(t *testing.T) {
	pool, name := testdb.Open(t, "PDA_TEST_PDG_DATABASE")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := storage.Open(ctx, pool, name)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var legacy repository.Catalog
	if err := legacy.OpenWithStore(testdb.WorkspaceFixture(t, dir), nil, true); err != nil {
		t.Fatal(err)
	}
	defer legacy.DB.Close()
	old, err := openJournal(dir, time.UTC, legacy.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer old.db.Close()
	space := legacy.Initial.ID
	now := time.Now().UTC()
	job := Instance{ID: "old", Workspace: space, Target: "flow_day", Trigger: "schedule", Planned: now.Format(time.RFC3339), Schedule: "daily", Mode: "preview", Status: "running"}
	if ok, err := old.claim(ctx, &job, "parallel"); err != nil || !ok {
		t.Fatal("旧库领取失败", err)
	}
	write := func(c *repository.Catalog, f func(tx *storage.Tx) error) {
		t.Helper()
		tx, err := c.Transaction(ctx, true)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := f(tx); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	write(&legacy, func(tx *storage.Tx) error {
		return repository.SaveLease(tx, space, "dev", domain.Lease{ID: "ready", Owner: "test", Expires: now.Add(time.Hour).UnixMilli()})
	})
	write(&legacy, func(tx *storage.Tx) error {
		initial, err := repository.ReadTaskPolicy(tx)
		if err != nil {
			return err
		}
		_, err = repository.SaveTaskPolicy(tx, initial, domain.TaskPolicy{TaskTypes: []string{"flink_jar"}, SQLEngines: []string{}}, "old_admin")
		return err
	})
	// 旧服务不能在新库导入时继续写入。解除阻塞后允许原地重试。
	blocked := func(want string) {
		t.Helper()
		var other repository.Catalog
		err := other.OpenWithStore(dir, db, true)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("应拒绝带有%s的旧库，得到 %v", want, err)
		}
		var count int
		if err := pool.QueryRowContext(ctx, db.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_origin_f", "")).Scan(&count); err != nil || count != 0 {
			t.Fatal("失败后留下初始化数据", err)
		}
	}
	blocked("编辑锁")
	write(&legacy, func(tx *storage.Tx) error { return repository.ReleaseLease(tx, space, "dev", "ready") })
	blocked("活动实例")
	job.Status, job.End = "success", now.UnixMilli()
	if err := old.write(&job); err != nil {
		t.Fatal(err)
	}
	// 已移出最近 60 条的完整运行仍是有效凭据，迁移时不能遗失。
	archived := Instance{ID: "old-check", Workspace: space, Mode: "preview", Revision: 1, Target: "ready",
		Status: "success", End: now.UnixMilli(), Nodes: map[string]*node{"ready": {ID: "ready", Status: "success"}}}
	legacyTx, err := old.db.Begin(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	defer legacyTx.Rollback()
	if err = summarize(archived, 1).archive(legacyTx); err != nil {
		t.Fatal(err)
	}
	if err = legacyTx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := old.db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := legacy.DB.Close(); err != nil {
		t.Fatal(err)
	}
	var store, other repository.Catalog
	if err := store.OpenWithStore(dir, db, true); err != nil {
		t.Fatal(err)
	}
	if err := other.OpenWithStore(dir, db, false); err != nil {
		t.Fatal("重复启动失败", err)
	}
	// 导入后读取原开关，再通过另一实例写入，核对变更流水。
	write(&other, func(tx *storage.Tx) error {
		imported, err := repository.ReadTaskPolicy(tx)
		if err != nil {
			return err
		}
		if imported.Revision != 1 || imported.UpdatedBy != "old_admin" || len(imported.TaskTypes) != 1 || imported.TaskTypes[0] != "flink_jar" || len(imported.SQLEngines) != 0 {
			t.Fatal("任务配置迁移错误", imported)
		}
		_, err = repository.SaveTaskPolicy(tx, imported, domain.DefaultTaskPolicy(), "new_admin")
		return err
	})
	audit, err := repository.ReadAudit(store.DB, "", "taskPolicy.update", 0)
	if err != nil || len(audit.Entries) != 2 || audit.Entries[0].Actor != "new_admin" || audit.Entries[1].Actor != "old_admin" || !strings.Contains(audit.Entries[0].Detail, "启用引擎 flink") {
		t.Fatal("跨实例审计不一致", audit, err)
	}
	j, err := openJournal(dir, time.UTC, store.DB)
	if err != nil {
		t.Fatal(err)
	}
	if rows, err := j.list(space, ""); err != nil || len(rows) != 1 || rows[0].ID != "old" {
		t.Fatal("旧实例导入失败", err)
	}
	write(&store, func(tx *storage.Tx) error {
		r := Runner{Mode: "preview", journal: j}
		records, err := r.ReleaseRuns(ctx, tx, space, archived.Revision)
		if err != nil {
			return err
		}
		if v := records["ready"]; v.ID != archived.ID || len(v.Tasks) != 1 || v.Tasks[0] != "ready" {
			t.Fatal("旧库的完整运行摘要导入失败", v)
		}
		return nil
	})
	job.ID = "duplicate"
	if ok, err := j.claim(ctx, &job, "parallel"); err != nil || ok {
		t.Fatal("调度去重记录未导入", err)
	}
	job.ID, job.Status, job.End, job.Planned = "next", "running", 0, now.Add(time.Minute).Format(time.RFC3339)
	if ok, err := j.claim(ctx, &job, "parallel"); err != nil || !ok {
		t.Fatal("下一分钟未领取", err)
	}
	if err := j.cancel(space, job.ID); err != nil {
		t.Fatal(err)
	}
	if stop, ready, err := j.pulse(&job, true); err != nil || !stop || !ready {
		t.Fatal("取消与心跳未同步", stop, ready, err)
	}
	job.End, job.Status = now.UnixMilli()+1, "stopped"
	if err := j.write(&job); err != nil {
		t.Fatal(err)
	}
	verifyTrim(t, j, space, ctx)
	// 在同一个工作区事务中核对作业回执和后续状态变更。
	write(&store, func(tx *storage.Tx) error {
		record := repository.StreamRecord{Revision: 1, Action: "start", Updated: now.UnixMilli()}
		record.Job, record.State = "demo", "starting"
		if err := repository.WriteStream(tx, "dev", "stream", "test", record); err != nil {
			return err
		}
		record.Action, record.State = "status", "running"
		return repository.WriteStream(tx, "dev", "stream", "test", record)
	})
	tx, err := other.Transaction(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if record, err := repository.ReadStream(tx, "dev", "stream"); err != nil || record.Job != "demo" || record.State != "running" {
		t.Fatal("作业回执不一致", err)
	}
}

func verifyTrim(t *testing.T, j *journal, space string, ctx context.Context) {
	t.Helper()
	// 65 条手动实例应留下最近 60 条完整记录。其余按执行目标压缩到当日基线。
	now := time.Now().UTC()
	for i := 0; i < 65; i++ {
		v := Instance{ID: fmt.Sprintf("manual-%02d", i), Workspace: space, Target: "summary", Mode: "preview", Trigger: "manual", Status: "success", End: now.UnixMilli() + int64(i)}
		if i < 3 {
			v.Target, v.Revision = "archived", 3
			v.Nodes = map[string]*node{"a": {ID: "a", Status: "success"}}
		}
		if ok, err := j.claim(ctx, &v, "parallel"); err != nil || !ok {
			t.Fatal("运行记录写入失败", i, err)
		}
	}
	if rows, err := j.list(space, ""); err != nil || len(rows) != 60 || rows[59].ID != "manual-05" {
		t.Fatal("裁剪范围错误", len(rows), err)
	}
	tx, err := j.db.Begin(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	r := Runner{Mode: "preview", journal: j}
	records, err := r.ReleaseRuns(ctx, tx, space, 3)
	if v := records["archived"]; err != nil || v.ID != "manual-02" || v.Status != "success" || len(v.Tasks) != 1 || v.Tasks[0] != "a" {
		t.Fatalf("MySQL 裁剪后未保留完整运行结果 %+v %v", v, err)
	}
	tx.Rollback()
	history, err := j.earlier(space, "preview", now)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range history {
		if v.Target == "summary" && v.ID == "manual-04" {
			return
		}
	}
	t.Fatal("基线未保留被裁剪的最近一次运行", history)
}
