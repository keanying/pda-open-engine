/**
 * [INPUT]: 真实工作区路由、临时目录和本地预览模式。
 * [OUTPUT]: 核对选区内依赖、清空选区后的完整运行、取消、版本、草稿和执行模式隔离。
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
)

const runsPath = "/workspace/retail-mini/runs"

func openTestRunner(t *testing.T, dir string) (*scheduler.Runner, *http.ServeMux) {
	t.Helper()
	s := new(Workspace)
	if err := s.Open(dir); err != nil {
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
	doc.Tasks[1].Code = "# 只有文件头\n-- no SQL"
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
