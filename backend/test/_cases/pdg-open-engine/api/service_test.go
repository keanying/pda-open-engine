/**
 * [INPUT]: testdb 显式准备工作流。内嵌项目、临时目录和 HTTP 测试请求。
 * [OUTPUT]: 验证空库忽略旧文件、显式导入后重启保留已入库内容、目录深度、旧存储兼容、读写冲突、基线告警、旧基线补绑和程序包往返。
 * [POS]: 只操作临时数据，使用隔离的 SQLite 元数据，不接外部作业引擎。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/test/testdb"
	"pda-open-engine/shared/samples"
)

func call(t *testing.T, h http.Handler, method, path string, in any, status int, out any) {
	t.Helper()
	var body io.Reader
	mime := "application/json"
	if raw, ok := in.([]byte); ok {
		body = bytes.NewReader(raw)
		mime = "application/octet-stream"
	} else if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	r := httptest.NewRequest(method, path, body)
	r = auth.WithPrincipal(r, auth.Principal{Account: auth.Account{ID: "dev", Name: "测试", Roles: []string{"developer"}}, Session: "test"})
	r.Header.Set("Content-Type", mime)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: %d, %.200s", method, path, w.Code, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}
func testStore(t *testing.T, dir string) *http.ServeMux {
	t.Helper()
	service := new(Workspace)
	if err := service.OpenWithStore(testdb.WorkspaceFixture(t, dir), nil, true); err != nil {
		t.Fatal(err)
	}
	h := http.NewServeMux()
	service.Register(h, nil)
	t.Cleanup(service.Wait)
	return h
}
func TestFreshCatalogIsEmpty(t *testing.T) {
	dir := t.TempDir()
	empty := domain.WorkspaceRows(nil)[0]
	for restart := 0; restart < 2; restart++ {
		service := &Workspace{}
		service.Stages = []string{"dev", "pre", "prod"}
		if err := service.Open(dir); err != nil {
			t.Fatal(err)
		}
		h := http.NewServeMux()
		service.Register(h, nil)
		call(t, h, "GET", "/metadata", nil, 404, nil)
		for _, stage := range service.Stages {
			var p domain.Project
			call(t, signed(h, stage, "dev", "developer"), "GET", "/workspace", nil, 200, &p)
			if p.ID == "" || p.HasMetadata || p.TaskCount != 0 || p.FlowCount != 0 ||
				!domain.SameJSON(p.Workspace, empty.Workspace) || !domain.SameJSON(p.Ops, empty.Ops) || !domain.SameJSON(p.Queries, empty.Queries) {
				t.Fatalf("环境 %s 意外载入业务数据: %+v", stage, p.Summary)
			}
		}
		service.Wait()
	}
}

func TestBootstrapFilesAreOptIn(t *testing.T) {
	dir := testdb.WorkspaceFixture(t, t.TempDir())
	if err := os.WriteFile(filepath.Join(dir, "projects.json"), []byte("非工作区文件"), 0600); err != nil {
		t.Fatal(err)
	}
	var fresh Workspace
	if err := fresh.Open(dir); err != nil {
		t.Fatal(err)
	}
	fresh.Wait()
	if fresh.Initial.HasMetadata || fresh.Initial.TaskCount != 0 || fresh.Initial.FlowCount != 0 {
		t.Fatal("未显式启用导入时不应读取历史文件")
	}
}

func TestExistingCatalogPreserved(t *testing.T) {
	dir := testdb.WorkspaceFixture(t, t.TempDir())
	read := func(importLegacy bool) domain.Project {
		t.Helper()
		var s Workspace
		if err := s.OpenWithStore(dir, nil, importLegacy); err != nil {
			t.Fatal(err)
		}
		defer s.Wait()
		h := http.NewServeMux()
		s.Register(h, nil)
		var p domain.Project
		call(t, h, "GET", "/workspace", nil, 200, &p)
		return p
	}
	before := read(true)
	if before.TaskCount == 0 || !before.HasMetadata || before.FlowCount == 0 {
		t.Fatal("旧工作区未导入")
	}
	if err := os.WriteFile(filepath.Join(dir, "seed.json"), []byte("已变更"), 0600); err != nil {
		t.Fatal(err)
	}
	after := read(false)
	if before.ID != after.ID || before.Revision != after.Revision || !after.HasMetadata ||
		!domain.SameJSON(before.Workspace, after.Workspace) || !domain.SameJSON(before.Ops, after.Ops) ||
		!domain.SameJSON(before.Queries, after.Queries) {
		t.Fatal("重启改写了已入库的工作区、调度或查询")
	}
}

func TestSample(t *testing.T) {
	dir := t.TempDir()
	h := testStore(t, dir)
	var p domain.Project
	call(t, h, "GET", "/projects/retail-mini", nil, 200, &p)
	n, err := domain.Validate(p.Workspace)
	if err != nil || !p.HasMetadata || n != [2]int{6, 1} {
		t.Fatalf("工作区 %v: %v", n, err)
	}
	var meta struct {
		Tables map[string]json.RawMessage
		Nodes  map[string]json.RawMessage
		Rules  []json.RawMessage
	}
	call(t, h, "GET", "/metadata", nil, 200, &meta)
	if len(meta.Tables) != 6 || len(meta.Nodes) != 5 || len(meta.Rules) != 1 {
		t.Error("元数据缺失")
	}
	in := request{Revision: p.Revision, Data: p.Workspace}
	call(t, h, "PUT", "/projects/retail-mini/workspace", in, 200, nil)
	call(t, h, "PUT", "/projects/retail-mini/workspace", in, 409, nil)
	call(t, h, "PUT", "/projects/retail-mini/ops", request{Data: p.Ops}, 200, nil)
	var copy domain.Project
	call(t, testStore(t, dir), "GET", "/projects/retail-mini", nil, 200, &copy)
	if copy.TaskCount != 6 || copy.Revision != 2 || copy.OpsRevision != 1 {
		t.Fatal("重启后版本不一致")
	}
}
func TestLifecycle(t *testing.T) {
	dir := t.TempDir()
	h := testStore(t, dir)
	in := request{Name: "开发测试"}
	var s domain.Summary
	call(t, h, "POST", "/projects", in, 200, &s)
	call(t, h, "POST", "/projects", in, 422, nil)
	base := "/projects/" + s.ID
	call(t, h, "PUT", base+"/workspace", request{Revision: s.Revision, Data: json.RawMessage(`{}`)}, 422, nil)
	call(t, h, "PATCH", base, request{Name: "改名", Revision: s.Revision}, 200, &s)
	var jar bytes.Buffer
	z := zip.NewWriter(&jar)
	_, _ = z.Create("META-INF/MANIFEST.MF")
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	var result struct{ ID string }
	call(t, h, "POST", base+"/jars?name=test.jar", []byte("invalid"), 422, nil)
	call(t, h, "POST", base+"/jars?name=test.jar", jar.Bytes(), 200, &result)
	call(t, h, "GET", base+"/jars/"+result.ID, nil, 200, nil)
	call(t, h, "GET", "/projects/retail-mini/jars/"+result.ID, nil, 404, nil)
	call(t, h, "DELETE", base, request{Revision: s.Revision}, 200, nil)
	call(t, testStore(t, dir), "GET", base, nil, 404, nil)
}
func TestInvalidEdges(t *testing.T) {
	var g domain.Graph
	if err := json.Unmarshal([]byte(`{"nodes":[{"taskId":"a"},{"taskId":"b"}],"edges":[["a","b"],["b","a"]]}`), &g); err != nil {
		t.Fatal(err)
	}
	if g.Check(map[string]bool{"a": true, "b": true}) == nil {
		t.Fatal("未拦截循环依赖")
	}
	if domain.ValidTree(map[string]string{"a": "b", "b": "a"}) {
		t.Fatal("未拦截循环分组")
	}
}

func TestSeedAndRestart(t *testing.T) {
	dir := t.TempDir()
	local := bytes.Replace(samples.PDG, []byte(`"retail-mini"`), []byte(`"local-warehouse"`), 1)
	if err := os.WriteFile(filepath.Join(dir, "seed.json"), local, 0600); err != nil {
		t.Fatal(err)
	}
	h := testStore(t, dir)
	var list []domain.Summary
	call(t, h, "GET", "/projects", nil, 200, &list)
	if len(list) != 1 || list[0].ID != "local-warehouse" || !list[0].HasMetadata {
		t.Fatal("未优先加载本机案例")
	}
	call(t, h, "DELETE", "/projects/local-warehouse", request{Revision: list[0].Revision}, 200, nil)
	call(t, testStore(t, dir), "GET", "/projects", nil, 200, &list)
	if len(list) != 0 {
		t.Fatal("项目已删除，重启不应重新导入案例")
	}
}
func TestSectionIntegrity(t *testing.T) {
	h := testStore(t, t.TempDir())
	path := "/projects/retail-mini"
	call(t, h, "PUT", path+"/workspace", request{Revision: 1, Data: domain.EmptyWorkspace("新内容")}, 422, nil)
	for _, part := range []string{"ops", "queries"} {
		call(t, h, "PUT", path+"/"+part, request{Data: json.RawMessage(`{}`)}, 422, nil)
	}
	badSchedule := json.RawMessage(`{"schedules":[{"id":"s","target":"dws_pos_realtime","name":"实时任务","cron":"* * * * *"}],"instances":[],"baselines":[]}`)
	call(t, h, "PUT", path+"/ops", request{Data: badSchedule}, 422, nil)
	q := request{Data: json.RawMessage(`{"folders":[{"id":"qroot","name":"查询"}],"tasks":[{"id":"1","folderId":"qroot","type":"sql","name":"门店","parameters":[{"name":"d"}]}],"history":[]}`)}
	call(t, h, "PUT", path+"/queries", q, 200, nil)
	call(t, h, "PUT", path+"/queries", q, 409, nil)
	q.Revision = 1
	q.Data = bytes.Replace(q.Data, []byte(`"d"`), []byte(`"d1!"`), 1)
	call(t, h, "PUT", path+"/queries", q, 422, nil)
	var p domain.Project
	call(t, h, "GET", path, nil, 200, &p)
	if p.Revision != 1 || p.OpsRevision != 0 || p.QueryRevision != 1 || p.TaskCount != 6 {
		t.Fatal("不应覆盖其它分区或保存无效内容")
	}
}
func TestInterleavedUpdates(t *testing.T) {
	dir := t.TempDir()
	serverA, serverB := testStore(t, dir), testStore(t, dir)
	var p domain.Summary
	call(t, serverA, "POST", "/projects", request{Name: "项目甲"}, 200, &p)
	path := "/projects/" + p.ID
	call(t, serverB, "PATCH", path, request{Revision: p.Revision, Name: "更新项目名称"}, 200, nil)
	call(t, serverA, "PUT", path+"/workspace", request{Revision: p.Revision, Data: domain.EmptyWorkspace(p.Name)}, 409, nil)
	if err := os.WriteFile(filepath.Join(dir, ".writing"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	call(t, serverA, "POST", "/projects", request{Name: "项目乙"}, 503, nil)
}

func TestWorkspaceBaseline(t *testing.T) {
	dir := t.TempDir()
	h := testStore(t, dir)
	var p domain.Project
	call(t, h, "GET", "/workspace", nil, 200, &p)
	if p.ID != "retail-mini" || p.TaskCount != 6 {
		t.Fatal("应直接加载内嵌工作区")
	}
	var doc struct{ Flows []struct{ ID string } }
	if err := json.Unmarshal(p.Workspace, &doc); err != nil || len(doc.Flows) == 0 {
		t.Fatal("未找到工作流")
	}
	b := map[string]any{"id": "b", "name": "日报", "time": "08:00", "target": doc.Flows[0].ID, "events": []string{"warning", "late", "failed"}, "lead": 15}
	save := func(revision, status int) {
		data, err := json.Marshal(map[string]any{"schedules": []any{}, "instances": []any{}, "baselines": []any{b}})
		if err != nil {
			t.Fatal(err)
		}
		call(t, h, "PUT", "/workspace/retail-mini/ops", request{Revision: revision, Data: data}, status, nil)
	}
	save(0, 200)
	save(0, 409)
	b["enabled"] = "true"
	save(1, 422)
	b["enabled"] = true
	b["lead"] = 0
	save(1, 422)
	b["lead"] = 5
	b["time"] = "25:00"
	save(1, 422)
	b["time"] = "08:00"
	b["target"] = "gone"
	save(1, 422)
	call(t, h, "PUT", "/workspace/retail-mini/workspace", request{Revision: p.Revision, Data: domain.EmptyWorkspace("根目录")}, 422, nil)
	var got domain.Project
	call(t, testStore(t, dir), "GET", "/workspace", nil, 200, &got)
	if got.OpsRevision != 1 || !bytes.Contains(got.Ops, []byte("warning")) {
		t.Fatal("基线设置未保存")
	}
	delete(b, "events")
	delete(b, "target")
	save(1, 200)
}

func TestLegacyBaselineOwner(t *testing.T) {
	old := json.RawMessage(`{"baselines":[{"id":"b","name":"日报","time":"08:00","enabled":true,"target":"main","events":["late"],"owner":"开发"}]}`)
	owners := map[string]string{"dev": "开发"}
	paused := bytes.Replace(old, []byte("true"), []byte("false"), 1)
	if _, err := domain.BindBaselines(old, paused, "dev", owners); err != nil {
		t.Fatal(err)
	}
	for _, next := range [][]byte{old, bytes.Replace(paused, []byte("late"), []byte("failed"), 1)} {
		if _, err := domain.BindBaselines(paused, next, "dev", owners); err == nil {
			t.Fatal("旧基线启用或变更告警时应补绑账号")
		}
	}
	bound := bytes.Replace(old, []byte(`"owner":"开发"`), []byte(`"ownerId":"dev","owner":"别名","ack":"old"`), 1)
	got, err := domain.BindBaselines(paused, bound, "dev", owners)
	if err != nil || !bytes.Contains(got, []byte(`"owner":"开发"`)) || bytes.Contains(got, []byte("ack")) {
		t.Fatal(string(got), err)
	}
}

func TestEmptyWorkspace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "projects.json"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	h := testStore(t, dir)
	var p domain.Project
	call(t, h, "GET", "/workspace", nil, 200, &p)
	if p.ID != "default" || p.TaskCount != 0 || p.HasMetadata {
		t.Fatal("空目录不应恢复已删除的案例")
	}
	call(t, h, "PUT", "/workspace/default/workspace", request{Data: p.Workspace}, 200, nil)
	call(t, h, "PUT", "/workspace/other/workspace", request{Data: p.Workspace}, 409, nil)
	call(t, testStore(t, dir), "GET", "/workspace", nil, 200, &p)
	if p.Revision != 1 {
		t.Fatal("空目录首次提交失败")
	}
}

func TestDevelopmentFolderDepth(t *testing.T) {
	// 挂载点对用户不可见。五层目录内仍可放文件。
	rows := []domain.Folder{
		{ID: "root", Name: "内部挂载点"},
		{ID: "a", Name: "一级", ParentID: "root"},
		{ID: "b", Name: "二级", ParentID: "a"},
		{ID: "c", Name: "三级", ParentID: "b"},
		{ID: "d", Name: "四级", ParentID: "c"},
		{ID: "e", Name: "五级", ParentID: "d"},
		{ID: "other", Name: "并列一级", ParentID: "root"},
	}
	doc := func() json.RawMessage {
		data, err := json.Marshal(map[string]any{
			"folders": rows,
			"flows":   []domain.Graph{},
			"tasks":   []domain.Task{{ID: "t", Name: "示例", FolderID: "e", Type: "sql"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if _, err := domain.Validate(doc()); err != nil {
		t.Fatal(err)
	}
	rows[1].ParentID = "other"
	if _, err := domain.Validate(doc()); err == nil {
		t.Fatal("移动后出现第六层")
	}
	rows[1].ParentID = "root"
	rows = append(rows, domain.Folder{ID: "f", Name: "六级", ParentID: "e"})
	if _, err := domain.Validate(doc()); err == nil {
		t.Fatal("允许了第六层")
	}
	rows[0].ID, rows[1].ParentID, rows[6].ParentID = "qroot", "qroot", "qroot"
	if _, err := domain.Directories(rows, "qroot"); err != nil {
		t.Fatal("错误限制了查询目录", err)
	}
}
