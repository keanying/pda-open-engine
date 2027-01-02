/**
 * [INPUT]: testdb 显式准备工作流。临时目录、零售案例、两个共享存储的调度器和可控逻辑时间。
 * [OUTPUT]: 验证系统调度归属、重试回执、同名节点日志隔离、总日志裁剪、停止、周期去重、时区、队列、失联、节点基线归档、调度时区、跨日告警、恢复版本与个人已读隔离、跨时区补数、批次互斥、历史与当日隔离、写入风险确认、提交时的完整运行依据和云端隔离。
 * [POS]: 直接测试调度器和实例库。HTTP 行为由 api/runs_test.go 验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/test/testdb"
)

func openTestRunner(t *testing.T, dir string) *Runner {
	t.Helper()
	catalog := new(repository.Catalog)
	if err := catalog.OpenWithStore(testdb.WorkspaceFixture(t, dir), nil, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { catalog.DB.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	r, err := Start(ctx, execution.Config{}, catalog)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	r.previewDelay = time.Millisecond
	return r
}

func TestTickClaimsAndClock(t *testing.T) {
	dir := t.TempDir()
	a := openTestRunner(t, dir)
	b := openTestRunner(t, dir)
	// 上海 7 点对应前一天 UTC 23 点。
	at := time.Date(2026, 12, 28, 23, 0, 4, 0, time.UTC)
	if err := a.fire(at.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for _, r := range []*Runner{a, b} {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := r.fire(at); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	a.wg.Wait()
	b.wg.Wait()
	if err := b.fire(at); err != nil {
		t.Fatal(err)
	}
	list, err := a.journal.list("retail-mini", "")
	if err != nil || len(list) != 1 || list[0].Status != "success" || list[0].Planned != "2026-12-29T07:00:00+08:00" || list[0].Trigger != "schedule" || list[0].Initiator != nil {
		t.Fatal(list, err)
	}
}

func TestRetryDoesNotReuseCloudReceipt(t *testing.T) {
	n := &node{ID: "sql", Name: "汇总", Status: "running", Attempt: 1}
	v := Instance{Nodes: map[string]*node{n.ID: n}}
	v.update(change{id: n.ID, event: execution.Event{Message: "已接收", TaskID: "old-task", BatchID: "old-batch", RequestID: "old-request"}})
	v.update(change{id: n.ID, attempt: 2, event: execution.Event{Message: "第 2 次尝试"}})
	v.update(change{id: n.ID, event: execution.Event{Message: "回执不完整", RequestID: "new-request"}})
	v.update(change{id: n.ID, done: true, err: execution.ErrUncertain})
	if n.Status != "unknown" || n.Attempt != 2 || n.TaskID != "" || n.BatchID != "" || n.RequestID != "new-request" {
		t.Fatalf("回执混入了历史任务：%+v", n)
	}
	if len(n.Log) < 2 || !strings.Contains(n.Log[1].Text, "old-task") {
		t.Fatal("上一次尝试的任务编号未留在节点日志中")
	}
}

func TestInstanceLogsAreIsolatedByNode(t *testing.T) {
	a := &node{ID: "first", Name: "同名任务", Status: "running"}
	b := &node{ID: "second", Name: "同名任务", Status: "running"}
	c := &node{ID: "waiting", Name: "未派发", Status: "waiting"}
	v := Instance{Nodes: map[string]*node{a.ID: a, b.ID: b, c.ID: c}}
	v.nodeNote(a, "INFO", "先执行")
	v.update(change{id: a.ID, done: true})
	for i := 0; i < 260; i++ {
		v.update(change{id: b.ID, event: execution.Event{Message: "云端进度"}})
	}
	v.update(change{id: b.ID, attempt: 2, event: execution.Event{Message: "第 2 次尝试"}})
	v.update(change{id: b.ID, done: true, err: context.DeadlineExceeded})
	v.finishWaiting("stopped", "终止派发")
	if len(v.Log) != 240 || len(a.Log) != 2 || a.Log[0].Text != "先执行" || a.Log[1].Text != "成功" {
		t.Fatal("并行任务挤掉已完成任务的日志")
	}
	if len(b.Log) != 120 || b.Log[118].Text != "第 2 次尝试" || b.Log[119].Level != "ERROR" || b.Log[119].Text != "运行超时" {
		t.Fatal("重试与错误日志不完整")
	}
	if len(c.Log) != 1 || c.Log[0].Level != "WARN" || c.Log[0].Text != "终止派发" {
		t.Fatal("未派发节点没有保留终止原因")
	}
}

func TestScheduleLimits(t *testing.T) {
	s := domain.Schedule{Cron: "*/5 7 * * 1-5", Timezone: "Asia/Shanghai", Start: "2026-12-28T07:00", End: "2026-12-28T07:05"}
	rule, err := s.Parse()
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 27, 23, 0, 0, 0, time.UTC)
	if !rule.Matches(at) || rule.Matches(at.Add(5*time.Minute)) {
		t.Fatal("时间范围错误")
	}
	for _, bad := range []domain.Schedule{{Cron: "70 1 * * *"}, {Cron: "* * * * 7"}, {Cron: "* * * * */8"}, {Cron: "* * * * *", Timezone: "xx"}, {Cron: "* * * * *", Concurrency: "force"}, {Cron: "* * * * *", Timeout: -10}, {Cron: "* * * * *", Start: s.End, End: s.Start}, {Cron: "* * * * *", Retries: 3}} {
		if _, err := bad.Parse(); err == nil {
			t.Error(bad)
		}
	}
}

func TestReleaseRunsAfterTrim(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	ctx := context.Background()
	insert := func(v Instance) {
		v.Workspace, v.Mode = "retail-mini", "preview"
		v.End = time.Now().UnixMilli()
		if ok, err := r.journal.claim(ctx, &v, "parallel"); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	insert(Instance{ID: "first", Revision: 2, Target: "parent", Status: "failed"})
	insert(Instance{ID: "full", Revision: 2, Target: "parent", Status: "success", Nodes: map[string]*node{"a": {ID: "a", Status: "success"}}})
	insert(Instance{ID: "invalid", Revision: 2, Target: "other", Status: "success", Nodes: map[string]*node{"b": {ID: "b", Status: "skipped"}}})
	for i := 0; i < 64; i++ {
		insert(Instance{ID: domain.NewID(), Revision: 2, Target: "parent", Status: "failed", Draft: i%2 == 0, Partial: i%2 == 1})
	}
	get := func(space string, rev int) map[string]FullRun {
		t.Helper()
		records, err := r.ReleaseRuns(ctx, nil, space, rev)
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	v := get("retail-mini", 2)
	if a := v["parent"]; a.ID != "full" || a.Status != "success" || len(a.Tasks) != 1 || a.Tasks[0] != "a" || v["other"].Status != "incomplete" {
		t.Fatalf("裁剪后应保留有效凭据并拒绝不完整实例 %+v", v)
	}
	for _, delta := range []int64{-1, 0} {
		at, err := r.ReleaseRunsAt(ctx, nil, "retail-mini", 2, v["parent"].End+delta)
		if err != nil || (at["parent"].ID == "full") != (delta == 0) {
			t.Fatalf("裁剪摘要必须在提交时已经完成，偏移 %d：%v %v", delta, at, err)
		}
	}
	if len(get("retail-mini~pre", 2)) != 0 || len(get("retail-mini", 3)) != 0 {
		t.Fatal("跨版本或跨环境误用凭据")
	}
	r.Mode = "dlc"
	if len(get("retail-mini", 2)) != 0 {
		t.Fatal("本地校验不能当作云端运行")
	}
	r.Mode = "preview"
	insert(Instance{ID: "retry", Revision: 2, Target: "parent", Status: "failed"})
	if got := get("retail-mini", 2)["parent"]; got.ID != "retry" || got.Status != "failed" {
		t.Fatalf("不能回退到旧成功记录 %+v", got)
	}
}

func TestReleaseRunsAtSubmission(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	ctx := context.Background()
	insert := func(id, status string, start, end int64, partial, draft bool) {
		t.Helper()
		v := Instance{Workspace: "retail-mini", Mode: "preview", Revision: 2, Target: "main",
			ID: id, Start: start, End: end, Status: status, Partial: partial, Draft: draft,
			Nodes: map[string]*node{"a": {ID: "a", Status: "success"}}}
		if ok, err := r.journal.claim(ctx, &v, "parallel"); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	insert("before", "success", 10, 20, false, false)
	insert("draft", "success", 21, 29, false, true)
	insert("part", "success", 30, 39, true, false)
	insert("failed", "failed", 41, 49, false, false)
	insert("after", "success", 51, 60, false, false)
	for _, tc := range []struct {
		at         int64
		id, status string
	}{
		{9, "", ""}, {18, "before", "incomplete"}, {20, "before", "success"},
		{40, "before", "success"}, {50, "failed", "failed"},
		{55, "after", "incomplete"}, {60, "after", "success"},
	} {
		rows, err := r.ReleaseRunsAt(ctx, nil, "retail-mini", 2, tc.at)
		if v := rows["main"]; err != nil || v.ID != tc.id || v.Status != tc.status {
			t.Errorf("提交时点 %d 错用实例 %+v %v", tc.at, v, err)
		}
	}
}

func TestQueueSkipParallelAndRecovery(t *testing.T) {
	dir := t.TempDir()
	r := openTestRunner(t, dir)
	other := openTestRunner(t, dir)
	p, err := r.Current()
	if err != nil {
		t.Fatal(err)
	}
	policy := domain.Schedule{ID: "same", Target: "flow_day", Concurrency: "queue"}
	claim := func(j *journal, at int, rule string) *Instance {
		t.Helper()
		plan, err := r.Build(p, Request{Target: "flow_day"}, policy, time.Unix(60*int64(at), 0).UTC(), true)
		if err != nil {
			t.Fatal(err)
		}
		accepted, err := j.claim(context.Background(), &plan.Instance, rule)
		if err != nil || !accepted {
			t.Fatal(accepted, err)
		}
		return &plan.Instance
	}
	first := claim(r.journal, 1, "queue")
	next := claim(other.journal, 2, "queue")
	if first.Queued || !next.Queued {
		t.Fatal("排队状态不符")
	}
	probe := func(j *journal, v *Instance, queue, stop, ready bool) {
		t.Helper()
		got, can, err := j.pulse(v, queue)
		if err != nil || got != stop || can != ready {
			t.Fatal(got, can, err)
		}
	}
	probe(other.journal, next, true, false, false)
	skipped := claim(r.journal, 3, "skip")
	if skipped.Status != "skipped" || skipped.End == 0 || skipped.Nodes["check_amount"].Status != "skipped" {
		t.Fatal(skipped)
	}
	independent := claim(r.journal, 4, "parallel")
	probe(other.journal, independent, false, false, true)
	if err := other.journal.cancel(p.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	probe(r.journal, first, true, true, true)
	first.finishWaiting("stopped", "已停止")
	if err := r.journal.write(first); err != nil {
		t.Fatal(err)
	}
	probe(other.journal, next, true, false, true)
	// 进程失联后不能再覆盖待核对状态，也不能自动重放。
	_, err = r.journal.db.Exec("UPDATE runs SET beat=0 WHERE id=?", next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := other.journal.pulse(next, false); err == nil {
		t.Fatal("不应恢复过期执行权")
	}
	if err := other.journal.write(next); err == nil {
		t.Fatal("过期实例不能重新写入")
	}
	list, err := r.journal.list(p.ID, next.ID)
	if err != nil || len(list) != 1 || list[0].Status != "unknown" {
		t.Fatal(list, err)
	}
	if ok, err := r.journal.claim(context.Background(), next, "queue"); err != nil || ok {
		t.Fatal("重复领取旧批次", err)
	}
}
func TestCloudPlanIsolation(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	p, _ := r.Current()
	at := time.Date(2026, 12, 28, 23, 0, 0, 0, time.UTC)
	v, err := r.Build(p, Request{Target: "flow_day"}, domain.Schedule{}, at.In(r.Zone), false)
	if err != nil || !strings.Contains(v.steps["ods_store_orders"].dates, "bizdate=20261228") {
		t.Fatal(err, v.steps)
	}
	// 不提供任何 SDK 客户端。混合工作流必须在下发前整批拒绝。
	r.Cloud = &execution.DLC{}
	r.Mode = "dlc"
	if _, err := r.Build(p, Request{Target: "flow_day"}, domain.Schedule{}, at, false); err == nil {
		t.Fatal("混合作业不应部分执行")
	}
	if _, err := r.Build(p, Request{Target: "flow_day", Draft: p.Workspace}, domain.Schedule{}, at, false); err == nil {
		t.Fatal("未提交版本禁止云运行")
	}
	if err := r.fire(at); err != nil {
		t.Fatal(err)
	}
	runs, err := r.journal.list(p.ID, "")
	if err != nil || len(runs) != 0 {
		t.Fatal("预置调度不得升级为云端执行", runs, err)
	}
}

func TestLiveAndBaselineOutliveHistory(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	now := time.Now()
	insert := func(v Instance) {
		v.Workspace, v.Mode = "retail-mini", "preview"
		if v.Target == "" {
			v.Target = "flow_day"
		}
		ok, err := r.journal.claim(context.Background(), &v, "parallel")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	insert(Instance{ID: "active", Schedule: "other", Status: "running"})
	insert(Instance{ID: "complete", Status: "success", End: now.UnixMilli()})
	insert(Instance{ID: "older", Status: "failed", End: now.Add(-time.Minute).UnixMilli()})
	insert(Instance{ID: "partial", Status: "failed", Partial: true, End: now.Add(time.Second).UnixMilli()})
	insert(Instance{ID: "skip", Status: "skipped", End: now.Add(time.Second).UnixMilli()})
	for i := 0; i < 65; i++ {
		insert(Instance{ID: domain.NewID(), Status: "failed", Draft: true, End: now.Add(time.Second).UnixMilli()})
	}
	var res struct {
		Runs    []Instance
		Earlier []Outcome
	}
	var err error
	res.Runs, err = r.List("retail-mini", "")
	if err != nil {
		t.Fatal(err)
	}
	res.Earlier, err = r.Earlier("retail-mini", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Runs) != 60 || res.Runs[0].ID != "active" || len(res.Earlier) != 1 || res.Earlier[0].ID != "complete" || res.Earlier[0].Status != "success" {
		t.Fatal("活动实例或当天基线丢失", len(res.Runs), res.Earlier)
	}
	for _, tc := range []struct {
		mode string
		at   time.Time
	}{{"dlc", now}, {"preview", now.In(r.Zone).AddDate(0, 0, 1)}} {
		out, err := r.journal.earlier("retail-mini", tc.mode, tc.at)
		if err != nil || len(out) != 0 {
			t.Fatal("基线不应跨模式或跨天", out, err)
		}
	}
}

func TestBackfillTimeWindow(t *testing.T) {
	schedule := domain.Schedule{Cron: "*/5 * * * *", Timezone: "Asia/Shanghai", Start: "2024-02-29T23:55", End: "2024-03-01T00:05"}
	rule, err := schedule.Parse()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2024, 3, 1, 0, 30, 35, 0, rule.Zone)
	points, err := rule.History("2024-02-29T22:30", "2024-03-01T00:10", now, queueLimit)
	if err != nil || len(points) != 2 || points[0].Format(time.RFC3339) != "2024-02-29T23:55:00+08:00" || points[1].Format(time.RFC3339) != "2024-03-01T00:00:00+08:00" {
		t.Fatal(points, err)
	}
	for _, span := range []Window{
		{From: "2024-02-29T23:56"}, {From: "2024-03-01T00:05"}, {From: "2024-02-30T07:00"},
		{From: "2024-03-01T00:00", To: "2024-03-01T00:30"}, {From: "2024-03-01T00:00", To: "2024-02-29T23:55"},
	} {
		if _, err := rule.History(span.From, span.To, now, queueLimit); err == nil {
			t.Error("接受了无效补数区间", span)
		}
	}
	ny, err := (domain.Schedule{Cron: "* * * * *", Timezone: "America/New_York"}).Parse()
	if err != nil {
		t.Fatal(err)
	}
	later := now.AddDate(1, 0, 0)
	for _, at := range []string{"2024-03-10T02:30", "2024-11-03T01:15"} {
		if _, err := ny.History(at, "", later, queueLimit); err == nil {
			t.Fatal("不应接受丢失或重复的本地分钟", at)
		}
	}
	if got, err := ny.History("2024-03-10T01:59", "2024-03-10T03:00", later, queueLimit); err != nil || len(got) != 2 || got[1].Sub(got[0]) != time.Minute {
		t.Fatal("跳时前后应是相邻分钟", got, err)
	}
	if got, err := ny.History("2024-03-01T00:00", "2024-03-01T00:15", later, queueLimit); err != nil || len(got) != queueLimit {
		t.Fatal(err, got)
	}
	if _, err := ny.History("2024-03-01T00:00", "2024-03-01T00:16", later, queueLimit); err == nil {
		t.Fatal("超量不能截取部分时点提交")
	}
}

func TestRecoveryClaimsAndReleaseIsolation(t *testing.T) {
	dir := t.TempDir()
	a, b := openTestRunner(t, dir), openTestRunner(t, dir)
	p, err := a.Current()
	if err != nil {
		t.Fatal(err)
	}
	plans, err := domain.ReadSchedules(p.Ops)
	if err != nil || len(plans) == 0 {
		t.Fatal(err)
	}
	s := plans[0]
	in := Request{Target: s.Target, Mode: a.Mode, Revision: p.Revision, OpsRevision: &p.OpsRevision, ScheduleID: s.ID, Backfill: &Window{From: "2024-02-29T07:00", To: "2024-03-01T07:00"}}
	preview, err := a.Recover(p, in, s, true)
	if err != nil || len(preview.Planned) != 2 || len(preview.IDs) != 0 {
		t.Fatal(preview, err)
	}
	if list, err := a.List(p.ID, ""); err != nil || len(list) != 0 {
		t.Fatal("预检写入实例", err)
	}
	results := make(chan error, 2)
	for _, r := range []*Runner{a, b} {
		go func() { _, err := r.Recover(p, in, s, false); results <- err }()
	}
	one, two := <-results, <-results
	if (one == nil) == (two == nil) {
		t.Fatal("同一批只能领取一次", one, two)
	}
	a.Wait()
	b.Wait()
	items, err := a.List(p.ID, "")
	if err != nil || len(items) != 2 {
		t.Fatal(err, len(items))
	}
	for i, run := range items {
		if run.Status != "success" || run.Queued || !run.Historical || run.Trigger != "backfill" || run.Planned != preview.Planned[1-i] {
			t.Fatal(run.Status, run.Planned)
		}
	}
	if len(a.MemberOutcomes(items, time.Now())) > 0 {
		t.Fatal("补数不能改变当日基线")
	}
	check := func() {
		checks, err := a.ReleaseRuns(context.Background(), nil, p.ID, p.Revision)
		if err != nil || len(checks) > 0 {
			t.Fatal("补数不能作为上线依据", err, checks)
		}
	}
	check()
	if _, err := a.Recover(p, in, s, false); err == nil {
		t.Fatal("已执行的补数不能重复提交")
	}
	for i := 0; i < 61; i++ {
		row := Instance{Workspace: p.ID, ID: domain.NewID(), Target: s.Target, Mode: a.Mode, Draft: true, Status: "success", End: time.Now().UnixMilli()}
		if ok, err := a.journal.claim(context.Background(), &row, "parallel"); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	check()
	if got, err := a.Earlier(p.ID, time.Now()); err != nil || len(got) > 0 {
		t.Fatal("移出明细后补数进入基线", err, got)
	}
}

func TestTaskBaselinesAcrossArchive(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	now := time.Now()
	end := now.UnixMilli()
	run := Instance{ID: "root", Mode: r.Mode, Target: "parent", Workspace: "retail-mini", Status: "failed", End: end,
		Nodes: map[string]*node{
			"good":  {Status: "success", End: end},
			"bad":   {Status: "failed", End: end},
			"next":  {Status: "skipped", Parents: []string{"bad"}, End: end},
			"empty": {Status: "skipped", End: end},
		},
		Subflows: map[string][]string{"first": {"good", "empty"}, "second": {"bad", "next"}, "outer": {"first", "second"}},
	}
	want := map[string]string{"good": "success", "bad": "failed", "next": "blocked", "first": "success", "second": "failed", "outer": "failed"}
	check := func(got []Outcome) {
		if len(got) != len(want) {
			t.Fatal(got)
		}
		for _, v := range got {
			if v.Status != want[v.Target] || v.End != end || v.ID != "root" {
				t.Fatal(v)
			}
		}
	}
	check(r.MemberOutcomes([]Instance{run}, now))
	for _, key := range []string{"draft", "partial", "historical", "other", "running"} {
		other := run
		switch key {
		case "draft":
			other.Draft = true
		case "partial":
			other.Partial = true
		case "historical":
			other.Historical = true
		case "other":
			other.Mode = "dlc"
		case "running":
			other.End = 0
		}
		if got := r.MemberOutcomes([]Instance{other}, now); len(got) > 0 {
			t.Fatal(key, got)
		}
	}
	for i := 0; i <= 60; i++ {
		row := run
		if i > 0 {
			row.ID = domain.NewID()
			row.Draft = true
		}
		if ok, err := r.journal.claim(context.Background(), &row, "parallel"); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	got, err := r.Earlier(run.Workspace, now)
	if err != nil {
		t.Fatal(err)
	}
	want["parent"] = "failed"
	check(got)
}

func TestRecoveryWriteConfirmation(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	r.Mode, r.Cloud = "dlc", &execution.DLC{}
	p, err := r.Current()
	if err != nil {
		t.Fatal(err)
	}
	p.Workspace = []byte(strings.Replace(emptyChain, "SELECT 2", "INSERT INTO report SELECT 2", 1))
	s := domain.Schedule{ID: "period", Target: "main", Execution: "dlc", Cron: "0 7 * * *"}
	in := Request{Target: s.Target, Mode: "dlc", Revision: p.Revision, OpsRevision: &p.OpsRevision, ScheduleID: s.ID, Backfill: &Window{From: "2024-03-01T07:00"}}
	preview, err := r.Recover(p, in, s, true)
	if err != nil || !preview.Writes || preview.Nodes != 2 {
		t.Fatal(err, preview)
	}
	if _, err := r.Recover(p, in, s, false); err == nil || !strings.Contains(err.Error(), "确认") {
		t.Fatal("没有确认不得重复写入", err)
	}
	if list, err := r.List(p.ID, ""); err != nil || len(list) != 0 {
		t.Fatal("确认前不应派发", err)
	}
}

func TestBaselineInbox(t *testing.T) {
	dir := t.TempDir()
	r := openTestRunner(t, dir)
	p, err := r.Current()
	if err != nil {
		t.Fatal(err)
	}
	p.Ops = []byte(`{"baselines":[
		{"id":"first","enabled":true,"name":"早报","time":"08:00","target":"main","events":["warning","late","failed"],"lead":15,"ownerId":"dev"},
		{"id":"sub","enabled":true,"name":"出表","time":"08:00","target":"sum","events":["failed"],"ownerId":"ops"},
		{"id":"paused","enabled":false,"time":"08:00","target":"main","events":["late"],"ownerId":"dev"},
		{"id":"name","enabled":true,"time":"08:00","target":"main","events":["late"],"owner":"dev"},
		{"id":"none","enabled":true,"time":"08:00","target":"main","events":[],"ownerId":"dev"}
	]}`)
	start := time.Date(2027, 1, 2, 8, 0, 0, 0, r.Zone)
	check := func(d time.Duration) {
		t.Helper()
		// 从 UTC 调用，按服务所在时区判断。
		if err := r.syncNotices(p, start.Add(d).UTC()); err != nil {
			t.Fatal(err)
		}
	}
	list := func(owner string, n int) []Notice {
		t.Helper()
		res, err := r.Notices(p.ID, owner)
		if err != nil || len(res) != n {
			t.Fatalf("负责人 %s 收到 %d 条，期望 %d 条，错误 %v", owner, len(res), n, err)
		}
		return res
	}
	mark := func(v Notice) {
		t.Helper()
		if err := r.MarkNotices(p.ID, "dev", []NoticeVersion{v.NoticeVersion}); err != nil {
			t.Fatal(err)
		}
	}
	check(-15*time.Minute - time.Second)
	list("dev", 0)
	check(-15 * time.Minute)
	early := list("dev", 1)[0]
	if early.Alert != "临近保障时间" || early.Day != "2027-01-02" || early.Timezone != r.Zone.String() {
		t.Fatal(early)
	}
	mark(early)
	check(-time.Millisecond)
	if list("dev", 1)[0].ReadAt == 0 {
		t.Fatal("重复轮询使已读预警重新提醒")
	}
	check(0)
	mark(early)
	late := list("dev", 1)[0]
	if late.ID != early.ID || late.Alert != "超时未就绪" || late.ReadAt != 0 || late.RunID != "" {
		t.Fatal(late)
	}
	list("ops", 0)
	put := func(v Instance, d time.Duration) {
		t.Helper()
		v.Workspace, v.Target, v.End = p.ID, "main", start.Add(d).UnixMilli()
		if v.Mode == "" {
			v.Mode = r.Mode
		}
		if ok, err := r.journal.claim(r.ctx, &v, "parallel"); err != nil || !ok {
			t.Fatal(ok, err)
		}
		check(d)
	}
	at := start.Add(time.Minute).UnixMilli()
	put(Instance{ID: "failure", Status: "failed", Nodes: map[string]*node{
		"load": {ID: "load", Status: "failed", End: at},
		"sum":  {ID: "sum", Status: "skipped", Parents: []string{"load"}, End: at},
	}}, time.Minute)
	failure := list("dev", 1)[0]
	if failure.Alert != "运行失败、超时未就绪" || failure.ID != early.ID || failure.RunID != "failure" {
		t.Fatal(failure)
	}
	blocked := list("ops", 1)[0]
	if blocked.Alert != "上游阻塞" || blocked.RunID != "failure" {
		t.Fatal(blocked)
	}
	mark(failure)
	// 历史补数、草稿、局部、其他执行模式和跳过均不得恢复当天告警。
	for i, v := range []Instance{{Historical: true}, {Draft: true}, {Partial: true}, {Mode: "dlc"}, {Status: "skipped"}} {
		v.ID = domain.NewID()
		if v.Status == "" {
			v.Status = "success"
		}
		put(v, time.Duration(i+2)*time.Minute)
	}
	if got := list("dev", 1)[0]; got.ReadAt == 0 || got.RecoveredAt != 0 || got.ChangedAt != failure.ChangedAt {
		t.Fatal(got)
	}
	put(Instance{ID: "restored", Status: "success", Nodes: map[string]*node{
		"sum": {ID: "sum", Status: "success", End: start.Add(7 * time.Minute).UnixMilli()},
	}}, 7*time.Minute)
	recovered := list("dev", 1)[0]
	if recovered.RecoveryRun != "restored" || recovered.RunID != failure.RunID || recovered.ReadAt != 0 || recovered.RecoveredAt == 0 || recovered.Timezone != r.Zone.String() {
		t.Fatal(recovered)
	}
	if list("ops", 1)[0].RecoveryRun != "restored" {
		t.Fatal("子任务未恢复")
	}
	mark(recovered)
	put(Instance{ID: "success2", Status: "success"}, 8*time.Minute)
	if got := list("dev", 1)[0]; got.ReadAt == 0 || got.RecoveryRun != "restored" {
		t.Fatal("正常调度重复发送恢复", got)
	}
	// 第二个进程读到相同的状态。相同工作区的其他环境看不到收件箱。
	other := openTestRunner(t, dir)
	if got, err := other.Notices(p.ID, "dev"); err != nil || len(got) != 1 || got[0].ReadAt == 0 {
		t.Fatal(got, err)
	}
	wrong := &Runner{journal: r.journal, stage: "other", ctx: r.ctx}
	if got, err := wrong.Notices(p.ID, "dev"); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	put(Instance{ID: "failure2", Status: "failed"}, 9*time.Minute)
	if got := list("dev", 1)[0]; got.RunID != "failure2" || got.ReadAt != 0 || got.RecoveryRun != "" {
		t.Fatal(got)
	}
	check(24 * time.Hour)
	if got := list("dev", 2)[0]; got.ID == early.ID || got.RunID != "" || got.Alert != "超时未就绪" {
		t.Fatal(got)
	}
}
