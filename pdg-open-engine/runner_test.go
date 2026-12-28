/**
 * [INPUT]: 临时目录、零售演示、两个共享存储的服务实例及可控的逻辑时间。
 * [OUTPUT]: 验证 DAG、取消、版本、持久化、参数、定时去重、队列边界和基线摘要。
 * [POS]: PDG 运行回归。所有运行使用本地校验，不访问云端或上传目录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

const runsPath = "/workspace/retail-mini/runs"

func openTestRunner(t *testing.T, dir string) (*runner, *http.ServeMux) {
	t.Helper()
	s := new(store)
	if err := s.open(dir); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := s.start(ctx, execution.Config{}); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); s.wait() })
	m := http.NewServeMux()
	s.register(m, nil)
	s.runner.previewDelay = time.Millisecond
	return s.runner, m
}

func manual(t *testing.T, r *runner, m *http.ServeMux, in runRequest) instance {
	t.Helper()
	var key struct{ ID string }
	call(t, m, "POST", runsPath, in, 202, &key)
	r.wg.Wait()
	var v instance
	call(t, m, "GET", runsPath+"/"+key.ID, nil, 200, &v)
	return v
}

func TestManualAndHistory(t *testing.T) {
	dir := t.TempDir()
	r, m := openTestRunner(t, dir)
	before, err := r.current()
	if err != nil {
		t.Fatal(err)
	}
	in := runRequest{Revision: 1, Target: "flow_day"}
	v := manual(t, r, m, in)
	if v.Status != "success" || len(v.Nodes) != 5 || v.Partial || v.Draft || v.Mode != "preview" {
		t.Fatalf("%+v", v)
	}
	if v.Nodes["dwd_paid_order"].Start < v.Nodes["dim_retail_store"].End {
		t.Fatal("提前执行了下游")
	}
	after, _ := r.current()
	if before.OpsRevision != after.OpsRevision || string(before.Ops) != string(after.Ops) {
		t.Fatal("运行改写运维配置")
	}
	_, other := openTestRunner(t, dir)
	var saved instance
	call(t, other, "GET", runsPath+"/"+v.ID, nil, 200, &saved)
	if saved.Status != "success" || saved.ID != v.ID {
		t.Fatal("其他服务看不到运行记录")
	}
	in.Selection = []string{"ods_store_orders"}
	v = manual(t, r, m, in)
	if v.Status != "success" || !v.Partial || len(v.Nodes) != 1 {
		t.Fatal(v)
	}
	in.Selection = []string{"dws_pos_realtime"}
	call(t, m, "POST", runsPath, in, 422, nil)
	in.Selection = nil
	in.Revision = 0
	call(t, m, "POST", runsPath, in, 409, nil)
	call(t, m, "POST", "/workspace/other/runs", in, 409, nil)
}

func TestDraftFailureAndStop(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	p, _ := r.current()
	var doc struct {
		Folders []folder
		Tasks   []task
		Flows   []graph
	}
	json.Unmarshal(p.Workspace, &doc)
	doc.Tasks[1].Code = "# 只有文件头\n-- no SQL"
	doc.Tasks[2].Code = "SELECT 'secret_value'"
	data, _ := json.Marshal(doc)
	v := manual(t, r, m, runRequest{Revision: 1, Target: "flow_day", Draft: data})
	if !v.Draft || v.Status != "failed" || v.Nodes["ods_store_orders"].Status != "failed" || v.Nodes["dim_retail_store"].Status != "success" || v.Nodes["dwd_paid_order"].Status != "skipped" || v.Nodes["check_amount"].Status != "skipped" {
		t.Fatalf("%+v", v)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "secret_value") {
		t.Fatal("代码进入日志")
	}
	r.previewDelay = time.Second
	var res struct{ ID string }
	call(t, m, "POST", runsPath, runRequest{Revision: 1, Target: "flow_day"}, 202, &res)
	call(t, m, "POST", runsPath+"/"+res.ID+"/cancel", map[string]string{}, 200, nil)
	r.wg.Wait()
	var stopped instance
	call(t, m, "GET", runsPath+"/"+res.ID, nil, 200, &stopped)
	if stopped.Status != "stopped" || stopped.Nodes["check_amount"].Status != "stopped" {
		t.Fatal(stopped)
	}
}

func TestTickClaimsAndClock(t *testing.T) {
	dir := t.TempDir()
	a, _ := openTestRunner(t, dir)
	b, _ := openTestRunner(t, dir)
	// 上海 7 点对应前一天 UTC 23 点。
	at := time.Date(2026, 12, 28, 23, 0, 4, 0, time.UTC)
	if err := a.fire(at.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for _, r := range []*runner{a, b} {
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
	if err != nil || len(list) != 1 || list[0].Status != "success" || list[0].Planned != "2026-12-29T07:00:00+08:00" || list[0].Trigger != "schedule" {
		t.Fatal(list, err)
	}
}

func TestScheduleLimits(t *testing.T) {
	s := schedule{Cron: "*/5 7 * * 1-5", Timezone: "Asia/Shanghai", Start: "2026-12-28T07:00", End: "2026-12-28T07:05"}
	rule, err := s.parse()
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 27, 23, 0, 0, 0, time.UTC)
	if !rule.matches(at) || rule.matches(at.Add(5*time.Minute)) {
		t.Fatal("时间范围错误")
	}
	for _, bad := range []schedule{{Cron: "70 1 * * *"}, {Cron: "* * * * 7"}, {Cron: "* * * * */8"}, {Cron: "* * * * *", Timezone: "xx"}, {Cron: "* * * * *", Concurrency: "force"}, {Cron: "* * * * *", Timeout: -10}, {Cron: "* * * * *", Start: s.End, End: s.Start}, {Cron: "* * * * *", Retries: 3}} {
		if _, err := bad.parse(); err == nil {
			t.Error(bad)
		}
	}
}

func TestQueueSkipParallelAndRecovery(t *testing.T) {
	dir := t.TempDir()
	r, _ := openTestRunner(t, dir)
	other, _ := openTestRunner(t, dir)
	p, err := r.current()
	if err != nil {
		t.Fatal(err)
	}
	policy := schedule{ID: "same", Target: "flow_day", Concurrency: "queue"}
	claim := func(j *journal, at int, rule string) *instance {
		t.Helper()
		plan, err := r.build(p, runRequest{Target: "flow_day"}, policy, time.Unix(60*int64(at), 0).UTC(), true)
		if err != nil {
			t.Fatal(err)
		}
		accepted, err := j.claim(context.Background(), &plan.instance, rule)
		if err != nil || !accepted {
			t.Fatal(accepted, err)
		}
		return &plan.instance
	}
	first := claim(r.journal, 1, "queue")
	next := claim(other.journal, 2, "queue")
	probe := func(j *journal, v *instance, queue, stop, ready bool) {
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

func TestPreviewAndCloudAreSeparate(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	call(t, m, "POST", runsPath, runRequest{Revision: 1, Target: "flow_day", Mode: "dlc"}, 409, nil)
	p, _ := r.current()
	var data map[string]any
	if err := json.Unmarshal(p.Ops, &data); err != nil {
		t.Fatal(err)
	}
	data["schedules"].([]any)[0].(map[string]any)["execution"] = "dlc"
	call(t, m, "PUT", "/workspace/retail-mini/ops", map[string]any{"revision": p.OpsRevision, "data": data}, 422, nil)
	at := time.Date(2026, 12, 28, 23, 0, 0, 0, time.UTC)
	v, err := r.build(p, runRequest{Target: "flow_day"}, schedule{}, at.In(r.zone), false)
	if err != nil || !strings.Contains(v.steps["ods_store_orders"].dates, "bizdate=20261228") {
		t.Fatal(err, v.steps)
	}
	// 不提供任何 SDK 客户端。混合工作流必须在下发前整批拒绝。
	r.cloud = &execution.DLC{}
	r.mode = "dlc"
	call(t, m, "POST", runsPath, runRequest{Revision: 1, Target: "flow_day"}, 409, nil)
	if _, err := r.build(p, runRequest{Target: "flow_day"}, schedule{}, at, false); err == nil {
		t.Fatal("混合作业不应部分执行")
	}
	if _, err := r.build(p, runRequest{Target: "flow_day", Draft: p.Workspace}, schedule{}, at, false); err == nil {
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
	r, m := openTestRunner(t, t.TempDir())
	now := time.Now()
	insert := func(v instance) {
		v.Workspace, v.Mode = "retail-mini", "preview"
		if v.Target == "" {
			v.Target = "flow_day"
		}
		ok, err := r.journal.claim(context.Background(), &v, "parallel")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	insert(instance{ID: "active", Schedule: "other", Status: "running"})
	insert(instance{ID: "complete", Status: "success", End: now.UnixMilli()})
	insert(instance{ID: "older", Status: "failed", End: now.Add(-time.Minute).UnixMilli()})
	insert(instance{ID: "partial", Status: "failed", Partial: true, End: now.Add(time.Second).UnixMilli()})
	insert(instance{ID: "skip", Status: "skipped", End: now.Add(time.Second).UnixMilli()})
	for i := 0; i < 65; i++ {
		insert(instance{ID: id(), Status: "failed", Draft: true, End: now.Add(time.Second).UnixMilli()})
	}
	var res struct {
		Runs    []instance
		Earlier []outcome
	}
	call(t, m, "GET", runsPath, nil, 200, &res)
	if len(res.Runs) != 60 || res.Runs[0].ID != "active" || len(res.Earlier) != 1 || res.Earlier[0].ID != "complete" || res.Earlier[0].Status != "success" {
		t.Fatal("活动实例或当天基线丢失", len(res.Runs), res.Earlier)
	}
	for _, tc := range []struct {
		mode string
		at   time.Time
	}{{"dlc", now}, {"preview", now.In(r.zone).AddDate(0, 0, 1)}} {
		out, err := r.journal.earlier("retail-mini", tc.mode, tc.at)
		if err != nil || len(out) != 0 {
			t.Fatal("基线不应跨模式或跨天", out, err)
		}
	}
}
