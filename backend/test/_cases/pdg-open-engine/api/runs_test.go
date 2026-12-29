/**
 * [INPUT]: 真实工作区路由、临时目录和本地预览模式。
 * [OUTPUT]: 核对手动运行、取消、版本、草稿和执行模式隔离。
 * [POS]: 通过 HTTP 验证 API 与调度器的交接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/scheduler"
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
