/**
 * [INPUT]: 隔离的多环境工作区与角色分离的审批请求。
 * [OUTPUT]: 检查打包差异、程序包、冻结版本、审批权限、并发与依赖约束。
 * [POS]: 用真实 SQLite 事务检查发布后目标版本与历史事件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/release"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/scheduler"
)

func TestReleasePath(t *testing.T) {
	dir := t.TempDir()
	_, h := sharedService(t, dir, "pre", "prod")
	dev := signed(h, "pre", "林", "developer", "reviewer", "publisher")
	prod := signed(h, "prod", "林", "developer", "reviewer", "publisher")
	review := signed(h, "prod", "周", "reviewer", "publisher")
	publish := signed(h, "prod", "陈", "publisher")
	var src, dst domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	call(t, prod, "GET", "/workspace", nil, 200, &dst)
	if dst.TaskCount != 0 || dst.Revision != 0 || src.TaskCount != 6 {
		t.Fatal("环境初始化异常")
	}
	call(t, prod, "PUT", "/workspace/"+dst.ID+"/workspace", request{Data: src.Workspace}, 403, nil)
	call(t, prod, "POST", "/workspace/"+dst.ID+"/runs", scheduler.Request{Target: "ready", Draft: src.Workspace}, 403, nil)
	in := release.Selection{Source: "pre", Target: "prod", Flows: []string{"flow_day"}, Revision: src.Revision, Reason: "首次上线"}
	var preview release.Manifest
	call(t, dev, "POST", "/releases/preview", in, 200, &preview)
	if n := preview.Changed; n != 7 {
		t.Fatalf("未自动展开 5 个任务、工作流和目录，实际 %d", n)
	}
	call(t, dev, "POST", "/releases", in, 409, nil)
	in.TargetRevision = &preview.TargetRevision
	in.Exclude = []string{"ready"}
	call(t, dev, "POST", "/releases/preview", in, 422, nil)
	in.Exclude = nil
	in.Tasks = []string{"dws_pos_realtime"}
	call(t, prod, "POST", "/releases", in, 403, nil)
	var order, other release.Ticket
	call(t, dev, "POST", "/releases", in, 200, &order)
	call(t, dev, "POST", "/releases", in, 200, &other)
	if order.Status != "pending" || order.Changed != 9 {
		t.Fatalf("%+v", order)
	}
	path := "/releases/" + order.ID
	note := map[string]string{"comment": "已核对"}
	call(t, dev, "POST", path+"/approve", note, 403, nil)
	call(t, prod, "POST", path+"/approve", note, 403, nil)
	call(t, publish, "POST", path+"/deploy", note, 409, nil)
	call(t, review, "POST", path+"/approve", note, 200, nil)
	call(t, review, "POST", path+"/deploy", note, 403, nil)
	call(t, prod, "POST", path+"/deploy", note, 403, nil)
	token := lock(t, dev, "ready", "acquire", "first-tab", "", 200).Token
	call(t, dev, "PUT", writePath, request{Revision: src.Revision, Data: rewrite(t, src.Workspace, "ready", "code", "echo not-reviewed"), Locks: map[string]string{"ready": token}}, 200, nil)
	// 重启后发布仍只使用审核过的版本。
	_, newServer := sharedService(t, dir, "pre", "prod")
	call(t, signed(newServer, "prod", "陈", "publisher"), "POST", path+"/deploy", note, 200, &order)
	if order.Status != "deployed" || len(order.Events) != 3 || order.Events[2].Stage != "prod" {
		t.Fatal("缺少审批事件")
	}
	call(t, publish, "POST", path+"/deploy", note, 409, nil)
	call(t, review, "POST", "/releases/"+other.ID+"/approve", note, 409, nil)
	call(t, dev, "POST", "/releases/"+other.ID+"/withdraw", note, 200, nil)
	call(t, prod, "GET", "/workspace", nil, 200, &dst)
	if dst.Revision != 1 || !domain.SameJSON(domain.Assets(src.Workspace)["ready"], domain.Assets(dst.Workspace)["ready"]) {
		t.Fatal("发布使用了新改动")
	}
	var list []release.Ticket
	call(t, prod, "GET", "/releases", nil, 200, &list)
	if len(list) != 2 {
		t.Fatal("上线单数量异常")
	}
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	in.Revision = src.Revision
	in.TargetRevision = &dst.Revision
	in.Exclude = []string{"ready"}
	call(t, dev, "POST", "/releases/preview", in, 200, &preview)
	if preview.Changed != 0 {
		t.Fatal("沿用目标版本时不应带入源环境变更")
	}
	in.Exclude = nil
	call(t, dev, "POST", "/releases", in, 200, &order)
	reject := "/releases/" + order.ID + "/reject"
	call(t, review, "POST", reject, map[string]string{}, 422, nil)
	call(t, review, "POST", reject, note, 200, &order)
	if order.Status != "rejected" {
		t.Fatal("未驳回")
	}
	call(t, publish, "POST", "/releases/"+order.ID+"/deploy", note, 409, nil)
}

func TestEnvironmentSequence(t *testing.T) {
	var c execution.Config
	s := new(Workspace)
	for _, list := range [][]string{{"prod"}, {"other"}, {"pre", "dev"}, {"dev", "dev"}} {
		c.PDG.Environments = list
		if s.Configure(c) == nil {
			t.Fatal("应拒绝", list)
		}
	}
	c.PDG.Environments = []string{"dev", "prod"}
	c.PDG.Runtime = "pre"
	if s.Configure(c) == nil {
		t.Fatal("运行环境未启用")
	}
	_, h := sharedService(t, t.TempDir(), "dev", "pre", "prod")
	call(t, h, "GET", "/workspace", nil, 200, nil)
	call(t, h, "POST", "/releases/preview", release.Selection{Source: "dev", Target: "prod", Revision: 1, Flows: []string{"flow_day"}}, 403, nil)
}

func TestMixedDependencies(t *testing.T) {
	doc := json.RawMessage(`{"folders":[{"id":"root","name":"目录"}],
 "tasks":[{"id":"A","type":"shell","name":"A","folderId":"root","code":"echo a"},
 {"id":"B","type":"shell","name":"B","folderId":"root","code":"echo b","dependsOn":["A"]},
 {"id":"C","type":"shell","name":"C","folderId":"root","code":"echo c"}],
 "flows":[{"id":"up","name":"采集","folderId":"root","nodes":[{"taskId":"B"}],"edges":[],"groups":[]},
 {"id":"down","name":"统计","folderId":"root","dependsOn":["up"],"nodes":[{"taskId":"C"}],"edges":[],"groups":[]}] }`)
	if _, err := domain.Validate(doc); err != nil {
		t.Fatal(err)
	}
	for id, dep := range map[string]string{"A": "C", "up": "down", "down": "missing", "C": "C", "B": "up"} {
		if _, err := domain.Validate(rewrite(t, doc, id, "dependsOn", []string{dep})); err == nil {
			t.Errorf("未拒绝 %s 依赖 %s", id, dep)
		}
	}
	r := &scheduler.Runner{Zone: time.UTC}
	plan, err := r.Build(domain.Project{Workspace: doc}, scheduler.Request{Target: "down"}, domain.Schedule{}, time.Now(), false)
	if err != nil || len(plan.Nodes) != 3 || !slices.Equal(plan.Nodes["B"].Parents, []string{"A"}) || !slices.Equal(plan.Nodes["C"].Parents, []string{"B"}) {
		t.Fatal("跨工作流依赖未生效", err)
	}
	b, err := release.Pack(domain.Project{Workspace: doc}, domain.WorkspaceRows(nil)[0], release.Selection{Flows: []string{"down"}})
	if err != nil || len(b.Manifest.Items) != 5 {
		t.Fatal("上下游未全部打包", err)
	}
	target := rewrite(t, doc, "A", "dependsOn", []string{"C"})
	if _, err = release.Pack(domain.Project{Workspace: doc}, domain.Project{Workspace: target, Ops: domain.WorkspaceRows(nil)[0].Ops}, release.Selection{Flows: []string{"down"}, Exclude: []string{"A"}}); err == nil {
		t.Fatal("沿用目标版本导致组合环时必须阻止上线")
	}
}

func TestJarReleaseBetweenEnvironments(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre", "prod")
	dev := signed(h, "dev", "林", "developer")
	review := signed(h, "pre", "周", "reviewer")
	pre := signed(h, "pre", "陈", "publisher")
	var src, dst domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	call(t, pre, "GET", "/workspace", nil, 200, &dst)
	var jar bytes.Buffer
	z := zip.NewWriter(&jar)
	if _, err := z.Create("META-INF/MANIFEST.MF"); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	var result struct{ ID string }
	call(t, dev, "POST", "/workspace/"+src.ID+"/jars?name=test.jar", jar.Bytes(), 200, &result)
	path := "/workspace/" + dst.ID + "/jars/" + result.ID
	call(t, pre, "GET", path, nil, 404, nil)
	call(t, pre, "GET", "/workspace/"+src.ID+"/jars/"+result.ID, nil, 404, nil)
	token := lock(t, dev, "jar", "acquire", "first-tab", "", 200)
	var doc domain.Document
	if err := json.Unmarshal(src.Workspace, &doc); err != nil {
		t.Fatal(err)
	}
	uri := "project://" + src.ID + "/" + result.ID
	code := map[string]any{"id": "jar", "folderId": "root", "type": "spark_jar", "name": "离线作业", "jar": map[string]any{"uri": uri, "mainClass": "com.demo.Main", "upload": result}}
	entry, _ := json.Marshal(code)
	doc.Tasks = append(doc.Tasks, entry)
	data, _ := json.Marshal(doc)
	in := request{Revision: src.Revision, Data: data, Locks: map[string]string{"jar": token.Token}}
	call(t, dev, "PUT", writePath, in, 200, nil)
	sel := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision + 1, TargetRevision: &dst.Revision, Tasks: []string{"jar"}, Reason: "发布作业"}
	var order release.Ticket
	call(t, dev, "POST", "/releases", sel, 200, &order)
	base := "/releases/" + order.ID
	note := map[string]string{"comment": "复核版本"}
	call(t, review, "POST", base+"/approve", note, 200, nil)
	file := s.projectJar(uri)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	call(t, pre, "POST", base+"/deploy", note, 422, nil)
	call(t, dev, "POST", "/releases/preview", sel, 422, nil)
	if err := os.WriteFile(file, []byte("同名文件已被替换"), 0600); err != nil {
		t.Fatal(err)
	}
	call(t, pre, "POST", base+"/deploy", note, 422, nil)
	if err := os.WriteFile(file, jar.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	call(t, pre, "POST", base+"/deploy", note, 200, nil)
	call(t, pre, "GET", path, nil, 200, nil)
	_, rolling := sharedService(t, dir, "pre", "prod")
	call(t, signed(rolling, "pre", "访客", "viewer"), "GET", path, nil, 200, nil)
	call(t, signed(rolling, "dev", "林", "developer"), "GET", "/workspace/"+src.ID+"/jars/"+result.ID, nil, 404, nil)
}
