/**
 * [INPUT]: 含并行入口、出口和多层工作流的开发文档。
 * [OUTPUT]: 核对运行选区、空节点、跨层依赖与冲突来源、参数、共享工作流内的任务锁、调度和上线清单。
 * [POS]: 用隔离的预览实例和发布包贯通画布文档、编排与上线。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

const warehouse = `{
 "folders":[{"id":"root","name":"目录"}],
 "tasks":[
  {"id":"X","name":"准备","folderId":"root","type":"shell","code":"echo start"},
  {"id":"A","name":"订单","folderId":"root","type":"shell","code":"echo orders"},
  {"id":"B","name":"退款","folderId":"root","type":"shell","code":"echo refunds"},
  {"id":"C","name":"商品","folderId":"root","type":"shell","code":"echo products"},
  {"id":"D","name":"门店","folderId":"root","type":"shell","code":"echo stores"},
  {"id":"E","name":"明细","folderId":"root","type":"shell","code":"echo details"},
  {"id":"Z","name":"核对","folderId":"root","type":"shell","code":"echo check"}],
 "flows":[
  {"id":"main","name":"总流程","folderId":"root","nodes":[{"taskId":"X"},{"flowId":"ods"},{"flowId":"dwd"},{"taskId":"Z"}],
   "edges":[["X","ods"],["ods","dwd"],["dwd","Z"]],"groups":[{"id":"layers","name":"仓库","ids":["ods","dwd"]}]},
  {"id":"ods","name":"ODS","folderId":"root","nodes":[{"taskId":"A"},{"taskId":"B"}],"edges":[],"groups":[]},
  {"id":"dwd","name":"DWD","folderId":"root","nodes":[{"flowId":"dim"},{"taskId":"E"}],"edges":[["dim","E"]],"groups":[]},
  {"id":"dim","name":"DIM","folderId":"root","nodes":[{"taskId":"C"},{"taskId":"D"}],"edges":[],"groups":[]}]
}`

func TestNestedRun(t *testing.T) {
	r, m := openTestRunner(t, t.TempDir())
	req := scheduler.Request{Revision: 1, Target: "main", Draft: json.RawMessage(warehouse)}
	full := manual(t, r, m, req)
	if full.Status != "success" || full.Partial || len(full.Nodes) != 7 || len(full.Subflows) != 3 ||
		!slices.Equal(full.Subflows["dwd"], []string{"dim", "E"}) {
		t.Fatalf("总流程展开异常 %+v", full)
	}
	for child, parents := range map[string][]string{
		"X": {}, "A": {"X"}, "B": {"X"}, "C": {"A", "B"}, "D": {"A", "B"}, "E": {"C", "D"}, "Z": {"E"},
	} {
		n := full.Nodes[child]
		if n == nil || n.Status != "success" || len(n.Parents) != len(parents) {
			t.Fatalf("错误的节点 %s %+v", child, n)
		}
		for _, id := range parents {
			if !slices.Contains(n.Parents, id) || n.Start < full.Nodes[id].End {
				t.Fatalf("未等待 %s → %s", id, child)
			}
		}
	}
	req.Selection = []string{"dwd"}
	part := manual(t, r, m, req)
	if !part.Partial || part.Status != "success" || len(part.Nodes) != 3 || len(part.Subflows) != 2 ||
		part.Nodes["C"] == nil || len(part.Nodes["C"].Parents) != 0 || part.Nodes["E"] == nil || len(part.Nodes["E"].Parents) != 2 {
		t.Fatalf("选中 DWD 应只运行 DIM 和明细 %+v", part)
	}
	req.Selection = []string{"ods", "dwd"}
	both := manual(t, r, m, req)
	if len(both.Nodes) != 5 || len(both.Nodes["C"].Parents) != 2 || len(both.Nodes["A"].Parents) != 0 {
		t.Fatalf("子工作流之间未保留依赖 %+v", both)
	}
	for _, ids := range [][]string{{"C"}, {"dim"}, {"dwd", "dwd"}} {
		req.Selection = ids
		call(t, m, "POST", runsPath, req, 422, nil)
	}
	req.Selection = nil
	req.Draft = rewrite(t, req.Draft, "A", "type", "sql")
	req.Draft = rewrite(t, req.Draft, "A", "code", "SELECT '")
	failed := manual(t, r, m, req)
	if failed.Status != "failed" || failed.Nodes["B"].Status != "success" || failed.Nodes["C"].Status != "skipped" || failed.Nodes["Z"].Status != "skipped" {
		t.Fatalf("失败后下游未跳过 %+v", failed)
	}
}

func TestNestedValidationAndRelease(t *testing.T) {
	doc := json.RawMessage(warehouse)
	if _, err := domain.Validate(doc); err != nil {
		t.Fatal(err)
	}
	pack := func(raw json.RawMessage) (release.Bundle, error) {
		return release.Pack(domain.Project{Workspace: raw}, domain.WorkspaceRows(nil)[0], release.Selection{Flows: []string{"main"}})
	}
	b, err := pack(doc)
	if err != nil || len(b.Manifest.Items) != 11 || len(domain.Assets(b.Workspace)) != 11 {
		t.Fatalf("总流程应包含 4 个工作流和 7 个任务 %v %+v", err, b.Manifest.Items)
	}
	for _, id := range []string{"main", "ods", "dwd", "dim"} {
		if !domain.SameJSON(domain.Assets(b.Workspace)[id], domain.Assets(doc)[id]) {
			t.Fatalf("上线改变了 %s 的画布", id)
		}
	}
	for name, nodes := range map[string][]domain.FlowNode{
		"直接引用自己": {{FlowID: "dim"}}, "间接引用自己": {{FlowID: "main"}},
		"缺失引用": {{FlowID: "ghost"}}, "混用标识": {{FlowID: "ods", TaskID: "A"}},
		"多次引用同一任务": {{TaskID: "B"}}, "多次引用同一流程": {{FlowID: "ods"}},
		"误用任务标识": {{FlowID: "C"}}, "未指定节点": {{}},
	} {
		_, err := domain.Validate(rewrite(t, doc, "dim", "nodes", nodes))
		if err == nil {
			t.Errorf("未拦截%s", name)
		} else if name == "多次引用同一任务" {
			for _, text := range []string{"ODS", "DIM", "退款"} {
				if !strings.Contains(err.Error(), text) {
					t.Errorf("未定位跨层重复引用 %v", err)
				}
			}
		}
	}
	for id, up := range map[string]string{"dim": "main", "X": "Z"} {
		if _, err := domain.Validate(rewrite(t, doc, id, "dependsOn", []string{up})); err == nil {
			t.Errorf("未拦截跨层循环 %s → %s", up, id)
		}
	}
	empty := rewrite(t, doc, "dim", "nodes", []domain.FlowNode{})
	if _, err := domain.Validate(empty); err != nil {
		t.Fatalf("允许先保存空子流程 %v", err)
	}
	withEmpty, err := pack(empty)
	if err != nil || !domain.SameJSON(domain.Assets(withEmpty.Workspace)["dim"], domain.Assets(empty)["dim"]) {
		t.Fatalf("空子流程应保留结构并正常打包 %v", err)
	}
	r, m := openTestRunner(t, t.TempDir())
	run := manual(t, r, m, scheduler.Request{Revision: 1, Target: "main", Draft: empty})
	if run.Status != "success" || len(run.Nodes) != 5 || run.Ignored["dim"] == "" || run.Partial {
		t.Fatalf("预演应跳过空 DIM %+v", run)
	}
	if e := run.Nodes["E"]; len(e.Parents) != 2 || e.Start < run.Nodes["A"].End || e.Start < run.Nodes["B"].End {
		t.Fatalf("空 DIM 未保留 ODS 的两个出口 %+v", e)
	}
}

func TestNestedParameterInheritance(t *testing.T) {
	doc := rewrite(t, json.RawMessage(warehouse), "main", "parameters", []map[string]string{{"name": "zone", "value": "all"}, {"name": "day", "value": "today"}})
	doc = rewrite(t, doc, "dwd", "parameters", []map[string]string{{"name": "zone", "value": "east"}})
	var data struct {
		Tasks []domain.Task
		Flows []domain.Graph
	}
	if err := json.Unmarshal(doc, &data); err != nil {
		t.Fatal(err)
	}
	n := domain.NewNetwork(data.Tasks, data.Flows)
	chain, err := n.Expand("main")
	if err != nil {
		t.Fatal(err)
	}
	for id, zone := range map[string]string{"X": "all", "B": "all", "C": "east", "E": "east", "Z": "all"} {
		params := map[string]any{}
		for _, p := range chain.Params[id] {
			params[p.Name] = p.Value
		}
		if len(chain.Params[id]) != 2 || params["zone"] != zone || params["day"] != "today" {
			t.Fatalf("%s 继承参数错误 %+v", id, chain.Params[id])
		}
	}
	alone, err := n.Expand("dim")
	if err != nil || len(alone.Params["C"]) != 0 {
		t.Fatal("独立运行不应继承总流程参数", err)
	}
}

func TestNestedScheduleAndLocks(t *testing.T) {
	ops := json.RawMessage(`{"instances":[],"baselines":[],"schedules":[{"id":"daily","name":"每日运行","cron":"0 7 * * *","target":"main"}]}`)
	raw := json.RawMessage(warehouse)
	if err := domain.ValidateOperations(ops, raw); err != nil {
		t.Fatal(err)
	}
	live := rewrite(t, raw, "D", "mode", "streaming")
	if err := domain.ValidateOperations(ops, live); err == nil {
		t.Fatal("不允许离线调度嵌套的实时任务")
	}
	_, h := sharedService(t, t.TempDir(), "dev", "prod")
	a := signed(h, "dev", "林", "developer")
	b := signed(h, "dev", "王", "developer")
	var p domain.Project
	call(t, b, "GET", "/workspace", nil, 200, &p)
	var doc domain.Document
	if err := json.Unmarshal(p.Workspace, &doc); err != nil {
		t.Fatal(err)
	}
	doc.Flows = append(doc.Flows, json.RawMessage(`{"id":"all","folderId":"root","name":"总调度","nodes":[{"flowId":"flow_day"}],"edges":[],"groups":[]}`))
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	call(t, b, "PUT", writePath, request{Revision: p.Revision, Data: data}, 200, nil)
	call(t, b, "GET", "/workspace", nil, 200, &p)
	if _, err := domain.Validate(p.Workspace); err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(p.Ops, &saved); err != nil {
		t.Fatal(err)
	}
	saved["schedules"].([]any)[0].(map[string]any)["target"] = "all"
	next, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	schedule := request{Revision: p.OpsRevision, Data: next}
	const opsPath = "/workspace/retail-mini/ops"
	for _, id := range []string{"all", "flow_day"} {
		if got := lock(t, a, id, "acquire", "other-editor", "", 200); got.ID != "" {
			t.Fatal("父子工作流都不应取得编辑锁")
		}
	}
	got := lock(t, a, "ready", "acquire", "other-editor", "", 200)
	call(t, b, "POST", runsPath, scheduler.Request{Target: "all", Revision: p.Revision}, 423, nil)
	call(t, b, "PUT", opsPath, schedule, 423, nil)
	lock(t, a, "ready", "release", "other-editor", got.Token, 200)
	call(t, b, "PUT", opsPath, schedule, 200, nil)
}

func TestNestedLayersWithUpstream(t *testing.T) {
	// DIM 同时是画布成员与 DWD 的显式上游。先访问 DWD 不应使 DIM 重复执行。
	raw := json.RawMessage(warehouse)
	raw = rewrite(t, raw, "dwd", "nodes", []domain.FlowNode{{TaskID: "E"}})
	raw = rewrite(t, raw, "dwd", "edges", [][]string{})
	raw = rewrite(t, raw, "dwd", "dependsOn", []string{"dim"})
	raw = rewrite(t, raw, "main", "nodes", []domain.FlowNode{{TaskID: "X"}, {FlowID: "dwd"}, {FlowID: "dim"}, {FlowID: "ods"}, {TaskID: "Z"}})
	raw = rewrite(t, raw, "main", "edges", [][]string{{"X", "ods"}, {"ods", "dim"}, {"dim", "dwd"}, {"dwd", "Z"}})
	if _, err := domain.Validate(raw); err != nil {
		t.Fatal(err)
	}
	r, m := openTestRunner(t, t.TempDir())
	req := scheduler.Request{Revision: 1, Target: "main", Draft: raw}
	full := manual(t, r, m, req)
	if full.Status != "success" || len(full.Nodes) != 7 || len(full.Nodes["E"].Parents) != 2 {
		t.Fatalf("上游与嵌套合并异常 %+v", full)
	}
	req.Selection = []string{"dwd"}
	call(t, m, "POST", runsPath, req, 422, nil)
	raw = rewrite(t, raw, "main", "edges", [][]string{{"dwd", "dim"}})
	if _, err := domain.Validate(raw); err == nil {
		t.Fatal("跨层连线与显式上游组合成环")
	}
}
