/**
 * [INPUT]: testdb 显式准备工作流。三环境工作区、两个调度器、同一分钟和临时数据库。
 * [OUTPUT]: 验证环境并发、非预设时区、跨进程去重、派发前版本重验、停用开关和单库阻塞隔离。
 * [POS]: 共享调度场景同时覆盖 SQLite 和独立 MySQL 拓扑。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/test/testdb"
)

func TestIndependentSchedulers(t *testing.T) { exerciseStages(t, nil) }

func TestMySQLIndependentSchedulers(t *testing.T) {
	pool, platform, names, pools := testdb.Topology(t, "schedule")
	db, err := storage.OpenInstances(context.Background(), pool, platform, []string{"dev", "pre", "prod"}, names, pools)
	if err != nil {
		t.Fatal(err)
	}
	exerciseStages(t, db)
}

func exerciseStages(t *testing.T, db *storage.Database) {
	t.Helper()
	var cfg execution.Config
	cfg.PDG.Environments = []string{"dev", "pre", "prod"}
	cfg.PDG.Runtime = "pre"
	var prod execution.Stage
	prod.PDG.Timezone = "UTC"
	cfg.Stages = map[string]execution.Stage{"prod": prod}
	catalog := new(repository.Catalog)
	if err := catalog.Configure(cfg); err != nil {
		t.Fatal(err)
	}
	if err := catalog.OpenWithStore(testdb.WorkspaceFixture(t, t.TempDir()), db, true); err != nil {
		t.Fatal(err)
	}
	defer catalog.DB.Close()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	src, err := repository.Head(catalog.DB, "dev")
	if err != nil {
		t.Fatal(err)
	}
	spaces := map[string]string{"dev": src.ID}
	// 两端使用同一任务、调度标识与触发分钟，只改变所属工作区。
	for _, stage := range []string{"pre", "prod"} {
		dst, err := repository.Head(catalog.DB, stage)
		if err != nil {
			t.Fatal(err)
		}
		dst.Workspace, dst.Ops = src.Workspace, src.Ops
		spaces[stage] = dst.ID
		tx, err := catalog.Transaction(ctx, true)
		if err != nil {
			t.Fatal(err)
		}
		if err = repository.SaveProject(tx, stage, dst, "test", false); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	a, err := Start(ctx, cfg, catalog)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Start(ctx, cfg, catalog)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err = a.ForStage("missing"); err == nil {
		t.Fatal("未启用环境不能回退到默认库")
	}
	at := time.Date(2026, 12, 28, 23, 0, 0, 0, time.UTC)
	results := make(chan error, 6)
	slots := map[chan struct{}]bool{}
	for _, stage := range catalog.Stages {
		r, err := a.ForStage(stage)
		if err != nil || slots[r.slots] || (r.Zone.String() == "UTC") != (stage == "prod") {
			t.Fatal("时区或并发额度未隔离", stage, err)
		}
		slots[r.slots] = true
		p, err := r.Current()
		if err != nil || p.ID != spaces[stage] {
			t.Fatal("调度器读取了其他环境", stage, err)
		}
		for _, root := range []*Runner{a, b} {
			runner, _ := root.ForStage(stage)
			runner.previewDelay = time.Millisecond
			go func() { results <- runner.fire(at) }()
		}
	}
	for range 6 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	a.Wait()
	b.Wait()
	for stage, space := range spaces {
		r, _ := a.ForStage(stage)
		list, err := r.List(space, "")
		if err != nil || len(list) != 1 || list[0].Status != "success" || list[0].Environment != stage || list[0].Trigger != "schedule" {
			t.Fatalf("%s 应只有本环境的一个成功实例，实际 %d 个，%v", stage, len(list), err)
		}
	}
	if db == nil {
		return
	}
	// 模拟领取前出现新版。旧快照必须退出，并保留该分钟给当前版本。
	pre, _ := a.ForStage("pre")
	current, err := pre.Current()
	if err != nil {
		t.Fatal(err)
	}
	runs, err := pre.List(current.ID, "")
	if err != nil || len(runs) != 1 || runs[0].Schedule == "" {
		t.Fatal("缺少初次调度记录", err)
	}
	next := at.AddDate(0, 0, 1)
	for _, obsolete := range []Instance{
		{Revision: current.Revision + 1, OpsRevision: current.OpsRevision},
		{Revision: current.Revision, OpsRevision: current.OpsRevision + 1},
	} {
		obsolete.Workspace, obsolete.Trigger = current.ID, "schedule"
		obsolete.Schedule, obsolete.Planned = runs[0].Schedule, next.Format(time.RFC3339)
		if claimed, err := pre.journal.claim(ctx, &obsolete, "parallel"); claimed || !errors.Is(err, errPlanChanged) {
			t.Fatal("已变更的计划仍能领取", claimed, err)
		}
	}
	// 持有公共库写锁和开发环境的工作区行锁，预发与生产仍应及时领取。
	tx, err := catalog.Transaction(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	dev, err := tx.In("dev")
	if err != nil {
		t.Fatal(err)
	}
	var seq int
	if err := dev.QueryRow(dev.SQL("SELECT workspace_no FROM pda.src_opr_pdg_workspace_f WHERE stage_code='dev' AND workspace_id=? FOR UPDATE", ""), src.ID).Scan(&seq); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"pre", "prod"} {
		r, _ := a.ForStage(stage)
		go func() { results <- r.fire(at.AddDate(0, 0, 1)) }()
	}
	for range 2 {
		select {
		case err := <-results:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("其他环境的行锁阻塞了调度")
		}
	}
	a.Wait()
	for stage, space := range spaces {
		r, _ := a.ForStage(stage)
		list, err := r.List(space, "")
		expected := 2
		if stage == "dev" {
			expected = 1
		}
		if err != nil || len(list) != expected {
			t.Fatalf("%s 实例数 %d，预期 %d，%v", stage, len(list), expected, err)
		}
	}
}

func TestStageScheduleTimezone(t *testing.T) {
	s := domain.Schedule{Cron: "15 7 * * *", Timezone: "Asia/Kathmandu"}
	rule, err := s.Parse()
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 31, 1, 30, 0, 0, time.UTC)
	if !rule.Matches(at) || rule.Matches(at.Add(time.Minute)) {
		t.Fatal("调度未按计划的非整点时差触发")
	}
	for _, name := range []string{"Local", "Missing/Zone", "Asia/../UTC", "UTC 0", "/UTC", "UTC\n"} {
		s.Timezone = name
		if _, err := s.Parse(); err == nil {
			t.Errorf("不应接受时区 %q", name)
		}
	}
}

func TestSchedulingScopeAndShutdown(t *testing.T) {
	var c execution.Config
	c.PDG.Environments = []string{"pre", "prod"}
	c.PDG.Runtime = "prod"
	c.PDG.Scheduler = true
	cat := new(repository.Catalog)
	if err := cat.Configure(c); err != nil {
		t.Fatal(err)
	}
	if err := cat.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer cat.DB.Close()
	for _, scope := range []string{"all", "runtime"} {
		c.PDG.Scope = scope
		ctx, stop := context.WithCancel(context.Background())
		root, err := Start(ctx, c, cat)
		if err != nil {
			stop()
			t.Fatal(err)
		}
		pre, _ := root.ForStage("pre")
		if !root.Scheduled || pre.Scheduled != (scope == "all") {
			t.Error("调度范围不正确", scope)
		}
		stop()
		if err = root.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
