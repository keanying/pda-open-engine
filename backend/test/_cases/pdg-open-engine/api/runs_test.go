/**
 * [INPUT]: testdb 显式准备工作流。真实工作区路由、临时目录和本地预览模式。
 * [OUTPUT]: 核对手动发起人、防伪造、跨账号读取、历史任务日志、列表裁剪、选区、完整运行、空节点、草稿隔离、取消、重跑来源、补数预检、角色与版本边界。
 * [POS]: 通过 HTTP 验证 API 与调度器的交接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
	"pda-open-engine/backend/test/testdb"
)

const runsPath = "/workspace/retail-mini/runs"

func openTestRunner(t *testing.T, dir string) (*scheduler.Runner, *http.ServeMux) {
	t.Helper()
	s := new(Workspace)
	if err := s.OpenWithStore(testdb.WorkspaceFixture(t, dir), nil, true); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := s.Start(ctx, execution.Config{}); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); s.Wait() })
	m := http.NewServeMux()
	s.Register(m, nil)
	return s.runner, m
}

func manual(t *testing.T, r *scheduler.Runner, m *http.ServeMux, in scheduler.Request) scheduler.Instance {
	t.Helper()
	var key struct{ ID string }
	call(t, m, "POST", runsPath, in, 202, &key)
	r.Wait()
	var v scheduler.Instance
	call(t, m, "GET", runsPath+"/"+key.ID, nil, 200, &v)
	return v
}

func TestManualAndHistory(t *testing.T) {
	dir := t.TempDir()
	r, m := openTestRunner(t, dir)
	before, err := r.Current()
	if err != nil {
		t.Fatal(err)
	}
	in := scheduler.Request{Revision: 1, Target: "flow_day"}
	v := manual(t, r, m, in)
	if v.Status != "success" || len(v.Nodes) != 5 || v.Partial || v.Draft || v.Mode != "preview" {
		t.Fatalf("%+v", v)
	}
	if v.Nodes["dwd_paid_order"].Start < v.Nodes["dim_retail_store"].End {
		t.Fatal("提前执行了下游")
	}
	after, _ := r.Current()
	if before.OpsRevision != after.OpsRevision || string(before.Ops) != string(after.Ops) {
		t.Fatal("运行改写运维配置")
	}
	_, other := openTestRunner(t, dir)
	var saved scheduler.Instance
	call(t, other, "GET", runsPath+"/"+v.ID, nil, 200, &saved)
	if saved.Status != "success" || saved.ID != v.ID {
		t.Fatal("其他服务看不到运行记录")
	}
	if saved.Initiator == nil || saved.Initiator.ID != "dev" || saved.Initiator.Name != "测试" {
		t.Fatal("已完成的工作流应保留运行人")
	}
	if saved.Kind != "workflow" || saved.Nodes["ready"].Type != "shell" {
		t.Fatalf("缺少实例快照标识: %+v", saved)
	}
	for key, n := range saved.Nodes {
		if len(n.Log) < 2 || !strings.HasPrefix(n.Log[0].Text, "开始") || n.Log[len(n.Log)-1].Text != "成功" {
			t.Fatalf("节点 %s 日志未按运行快照保留: %+v", key, n.Log)
		}
	}
	var summaries struct{ Runs []scheduler.Instance }
	call(t, other, "GET", runsPath, nil, 200, &summaries)
	if len(summaries.Runs) != 1 || len(summaries.Runs[0].Nodes["ready"].Log) > 0 || len(summaries.Runs[0].Log) == 0 {
		t.Fatal("已结束实例列表应保留总日志并省略逐节点明细")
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

func TestRunInitiator(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre")
	lin := signed(h, "dev", "lin", "developer")
	wang := signed(h, "dev", "wang", "developer")
	call(t, lin, "POST", runsPath, map[string]any{
		"target": "flow_day", "revision": 1, "initiator": map[string]string{"id": "wang", "name": "王"},
	}, 400, nil)

	// 从周期任务页点击立即运行，仍应记下发起人。另一账号查看或停止不改变归属。
	var key struct{ ID string }
	call(t, lin, "POST", runsPath, scheduler.Request{Revision: 1, Target: "flow_day", ScheduleID: "sch_day"}, 202, &key)
	want := scheduler.Initiator{ID: "lin", Name: "用户lin"}
	check := func(v scheduler.Instance) {
		t.Helper()
		if v.ID != key.ID || v.Trigger != "manual" || v.Schedule != "sch_day" || v.Initiator == nil || *v.Initiator != want {
			t.Fatalf("实例 %s 运行人不符：%+v", v.ID, v.Initiator)
		}
	}
	var page struct{ Runs []scheduler.Instance }
	call(t, wang, "GET", runsPath, nil, 200, &page)
	if len(page.Runs) != 1 {
		t.Fatal("伪造请求不应生成实例")
	}
	check(page.Runs[0])
	var stopped scheduler.Instance
	call(t, wang, "POST", runsPath+"/"+key.ID+"/cancel", map[string]string{}, 200, &stopped)
	check(stopped)
	s.runner.Wait()
	_, other := sharedService(t, dir, "dev", "pre")
	var archived scheduler.Instance
	call(t, signed(other, "dev", "wang", "developer"), "GET", runsPath+"/"+key.ID, nil, 200, &archived)
	check(archived)
	if archived.Status != "stopped" {
		t.Fatal(archived.Status)
	}
}

func TestSelectedWorkflowThenFullRun(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	in := scheduler.Request{
		Revision:  1,
		Target:    "flow_day",
		Selection: []string{"dwd_paid_order", "dim_retail_store", "ods_store_orders"},
	}
	part := manual(t, r, m, in)
	if part.Status != "success" || !part.Partial || len(part.Nodes) != 3 || len(part.Order) != 3 {
		t.Fatalf("选中三个任务后运行范围不正确: %+v", part)
	}
	for _, id := range in.Selection {
		if n := part.Nodes[id]; n == nil || n.Status != "success" {
			t.Fatalf("选中的任务 %s 未执行成功: %+v", id, n)
		}
	}
	paid := part.Nodes["dwd_paid_order"]
	if len(paid.Parents) != 2 {
		t.Fatalf("支付明细未保留两条选区内依赖: %v", paid.Parents)
	}
	for _, id := range []string{"ods_store_orders", "dim_retail_store"} {
		n := part.Nodes[id]
		if len(n.Parents) != 0 || !slices.Contains(paid.Parents, id) || paid.Start < n.End {
			t.Fatalf("选区内依赖顺序错误: %s %+v, 支付明细 %+v", id, n, paid)
		}
	}

	in.Selection = nil
	full := manual(t, r, m, in)
	if full.ID == part.ID || full.Status != "success" || full.Partial || len(full.Nodes) != 5 {
		t.Fatalf("清空选区后未创建完整的新实例: %+v", full)
	}
	first, last := full.Nodes["ready"], full.Nodes["check_amount"]
	if first == nil || last == nil || first.Status != "success" || last.Status != "success" {
		t.Fatalf("完整实例缺少首尾任务: %+v", full)
	}
	for _, id := range part.Order {
		n := full.Nodes[id]
		if n == nil || n.Status != "success" || n.Start < first.End || last.Start < n.End {
			t.Fatalf("完整实例未从头按依赖运行: %s %+v", id, n)
		}
	}
}

func TestDraftFailureAndStop(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	p, _ := r.Current()
	var doc struct {
		Folders []domain.Folder
		Tasks   []domain.Task
		Flows   []domain.Graph
	}
	json.Unmarshal(p.Workspace, &doc)
	doc.Tasks[1].Code = "# 文件头\nSELECT 1 /* 未闭合"
	doc.Tasks[2].Code = "SELECT 'secret_value'"
	data, _ := json.Marshal(doc)
	v := manual(t, r, m, scheduler.Request{Revision: 1, Target: "flow_day", Draft: data})
	if !v.Draft || v.Status != "failed" || v.Nodes["ods_store_orders"].Status != "failed" || v.Nodes["dim_retail_store"].Status != "success" || v.Nodes["dwd_paid_order"].Status != "skipped" || v.Nodes["check_amount"].Status != "skipped" {
		t.Fatalf("%+v", v)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "secret_value") {
		t.Fatal("代码进入日志")
	}
	var res struct{ ID string }
	call(t, m, "POST", runsPath, scheduler.Request{Revision: 1, Target: "flow_day"}, 202, &res)
	call(t, m, "POST", runsPath+"/"+res.ID+"/cancel", map[string]string{}, 200, nil)
	r.Wait()
	var stopped scheduler.Instance
	call(t, m, "GET", runsPath+"/"+res.ID, nil, 200, &stopped)
	if stopped.Status != "stopped" || stopped.Nodes["check_amount"].Status != "stopped" {
		t.Fatal(stopped)
	}
}
func TestPreviewAndCloudAreSeparate(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	call(t, m, "POST", runsPath, scheduler.Request{Revision: 1, Target: "flow_day", Mode: "dlc"}, 409, nil)
	p, _ := r.Current()
	var data map[string]any
	if err := json.Unmarshal(p.Ops, &data); err != nil {
		t.Fatal(err)
	}
	data["schedules"].([]any)[0].(map[string]any)["execution"] = "dlc"
	call(t, m, "PUT", "/workspace/retail-mini/ops", map[string]any{"revision": p.OpsRevision, "data": data}, 422, nil)
	r.Cloud = &execution.DLC{}
	r.Mode = "dlc"
	call(t, m, "POST", runsPath, scheduler.Request{Revision: 1, Target: "flow_day"}, 409, nil)
}

func TestSelfCheckStoreDaily(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	p, err := r.Current()
	if err != nil {
		t.Fatal(err)
	}
	var draft struct {
		Folders []domain.Folder
		Tasks   []domain.Task
		Flows   []domain.Graph
	}
	if err := json.Unmarshal(p.Workspace, &draft); err != nil {
		t.Fatal(err)
	}
	f := &draft.Flows[0]
	original := slices.Clone(f.Nodes)
	for _, tc := range []struct {
		bad   domain.FlowNode
		match string
	}{{original[1], "重复引用「ods_store_orders」"}, {domain.FlowNode{TaskID: "missing"}, "任务「missing」不存在"}, {domain.FlowNode{FlowID: "ghost"}, "子工作流「ghost」不存在"}} {
		f.Nodes = append(slices.Clone(original), tc.bad)
		data, err := json.Marshal(draft)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := domain.RunNetwork(data, "flow_day"); err == nil || !strings.Contains(err.Error(), tc.match) ||
			!strings.Contains(err.Error(), "门店日报") || !strings.Contains(err.Error(), "6") {
			t.Fatalf("未标明具体工作流、节点和原因 %v", err)
		}
		// 无关草稿有坏节点。运行单独任务不应连带校验整个工作区，提交仍需拦截。
		if _, err := domain.RunNetwork(data, "ready"); err != nil {
			t.Fatal(err)
		}
		if _, err := domain.Validate(data); err == nil {
			t.Fatal("不应允许提交损坏的画布")
		}
	}
	f.Nodes = original
	draft.Flows = append(draft.Flows, domain.Graph{ID: "unused", Name: "待修复", FolderID: "root", Nodes: []domain.FlowNode{{TaskID: "missing"}}, Edges: [][]string{}, Groups: f.Groups})
	draft.Tasks[1].Code = "# 文件头\n-- 只有注释\n/* 订单 */"
	data, err := json.Marshal(draft)
	if err != nil {
		t.Fatal(err)
	}
	req := scheduler.Request{Revision: p.Revision, Target: "flow_day", Draft: data}
	run := manual(t, r, m, req)
	n := run.Nodes["dwd_paid_order"]
	if run.Status != "success" || run.Partial || len(run.Order) != 4 || run.Ignored["ods_store_orders"] == "" || n == nil || !slices.Contains(n.Parents, "ready") || !slices.Contains(n.Parents, "dim_retail_store") {
		t.Fatalf("无关坏草稿或空 SQL 阻断了日报 %+v", run)
	}
	req.Selection = []string{"ods_store_orders"}
	skip := manual(t, r, m, req)
	if skip.Status != "skipped" || !skip.Partial || len(skip.Order) != 0 || len(skip.Nodes) != 0 || len(skip.Ignored) != 1 || skip.End == 0 {
		t.Fatalf("空选中任务不应扩展为全量运行 %+v", skip)
	}
}

func TestRecoveryHTTP(t *testing.T) {
	service, h := sharedService(t, t.TempDir(), "dev", "pre")
	dev := signed(h, "dev", "lin", "developer")
	manager := signed(h, "dev", "wang", "admin")
	ops := signed(h, "dev", "ops", "ops")
	p, err := service.runner.Current()
	if err != nil {
		t.Fatal(err)
	}
	preview := runsPath + "/preview"
	in := scheduler.Request{Target: "flow_day", Mode: "preview", ScheduleID: "sch_day", Revision: p.Revision, OpsRevision: &p.OpsRevision}
	call(t, dev, "POST", preview, in, 422, nil)
	var res struct{ ID string }
	call(t, dev, "POST", runsPath, in, 202, &res)
	call(t, dev, "POST", runsPath+"/"+res.ID+"/cancel", map[string]string{}, 200, nil)
	service.runner.Wait()
	var stopped scheduler.Instance
	call(t, dev, "GET", runsPath+"/"+res.ID, nil, 200, &stopped)
	if stopped.Status != "stopped" {
		t.Fatal(stopped.Status)
	}

	in.RerunOf = stopped.ID
	for _, path := range []string{preview, runsPath} {
		call(t, ops, "POST", path, in, 403, nil)
		stale := p.OpsRevision + 1
		change := in
		change.OpsRevision = &stale
		call(t, dev, "POST", path, change, 409, nil)
		change.OpsRevision = nil
		call(t, dev, "POST", path, change, 409, nil)
		change = in
		change.Selection = []string{}
		call(t, dev, "POST", path, change, 422, nil)
		change = in
		change.Draft = p.Workspace
		call(t, dev, "POST", path, change, 422, nil)
		change = in
		change.ScheduleID = ""
		call(t, dev, "POST", path, change, 422, nil)
		change = in
		change.RerunOf = "missing"
		call(t, dev, "POST", path, change, 422, nil)
	}
	var plan scheduler.Recovery
	call(t, manager, "POST", preview, in, 200, &plan)
	if len(plan.Planned) != 1 || plan.Planned[0] != stopped.Planned || plan.Nodes != len(stopped.Nodes) || plan.ID != "" {
		t.Fatal(plan)
	}
	var page struct {
		Runs        []scheduler.Instance
		Members     []scheduler.Outcome
		OpsRevision int
	}
	call(t, dev, "GET", runsPath, nil, 200, &page)
	if len(page.Runs) != 1 || page.OpsRevision != p.OpsRevision {
		t.Fatal("预检不应产生运行记录或修改运维配置")
	}
	call(t, manager, "POST", runsPath, in, 202, &plan)
	service.runner.Wait()
	var rerun scheduler.Instance
	call(t, dev, "GET", runsPath+"/"+plan.ID, nil, 200, &rerun)
	if rerun.Status != "success" || rerun.Trigger != "rerun" || rerun.RerunOf != stopped.ID || rerun.Planned != stopped.Planned ||
		rerun.Initiator == nil || rerun.Initiator.ID != "wang" || len(rerun.Order) != 5 {
		t.Fatal("重跑快照与原时间或发起身份不符", rerun)
	}
	call(t, manager, "POST", runsPath, in, 422, nil)
	in.RerunOf = plan.ID
	call(t, dev, "POST", preview, in, 422, nil)
	in.RerunOf = ""
	in.Backfill = &scheduler.Window{From: "2024-02-29T07:00"}
	call(t, manager, "POST", preview, in, 200, &plan)
	if plan.Timezone != "Asia/Shanghai" || len(plan.Planned) != 1 || plan.Planned[0] != "2024-02-29T07:00:00+08:00" {
		t.Fatal(plan)
	}
	call(t, dev, "POST", runsPath, in, 202, &plan)
	service.runner.Wait()
	var history scheduler.Instance
	call(t, dev, "GET", runsPath+"/"+plan.ID, nil, 200, &history)
	if !history.Historical || history.Trigger != "backfill" || history.Status != "success" || history.Queued {
		t.Fatal(history)
	}
	logs, _ := json.Marshal(history.Log)
	if !strings.Contains(string(logs), "bizdate=20240228") {
		t.Fatal("历史重算取错业务日期", string(logs))
	}
	call(t, dev, "GET", runsPath, nil, 200, &page)
	if len(page.Runs) != 3 || len(page.Members) == 0 {
		t.Fatal(len(page.Runs), len(page.Members))
	}
	for _, member := range page.Members {
		if member.ID == history.ID {
			t.Fatal("历史补数替换了今日状态")
		}
	}
	call(t, dev, "POST", preview, in, 422, nil)
}
