/**
 * [INPUT]: testdb 显式准备工作流。隔离的多环境工作区与角色授权的审批和发布请求。
 * [OUTPUT]: 核对源环境整体运行、上线锁、冻结版本、调度、程序包、本人可见范围、审批与发布权限。使用登录会话验证元数据、本人申请、同名账号和管理员隔离。
 * [POS]: 用 SQLite 与 MySQL 同实例或跨实例事务检查发布后目标版本与历史事件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
	"pda-open-engine/backend/test/testdb"
)

func runForRelease(t *testing.T, s *Workspace, h http.Handler, p domain.Project, target string) scheduler.Instance {
	t.Helper()
	return runForCheck(t, s, h, p.ID, scheduler.Request{Revision: p.Revision, Target: target})
}

func runForCheck(t *testing.T, s *Workspace, h http.Handler, workspace string, in scheduler.Request) scheduler.Instance {
	t.Helper()
	path := "/workspace/" + workspace + "/runs"
	var key struct{ ID string }
	call(t, h, "POST", path, in, 202, &key)
	s.runner.Wait()
	var v scheduler.Instance
	call(t, h, "GET", path+"/"+key.ID, nil, 200, &v)
	if v.Status != "success" {
		t.Fatalf("运行 %s 未成功，%+v", in.Target, v)
	}
	return v
}

// 贯穿统一登录、权限中间件、候选名单和真实发布事务。两个开发账号故意同名。
func TestApplicantDeployment(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre", "prod")
	verifyApplicantDeployment(t, s, h, nil)
}

func TestMySQLSplitRelease(t *testing.T) {
	pool, platform, names, pools := testdb.Topology(t, "release")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var cfg execution.Config
	cfg.PDG.Environments = []string{"dev", "pre", "prod"}
	// 执行端为生产。开发、预发的手动校验不能写入生产实例表。
	cfg.PDG.Runtime = "prod"
	db, err := storage.OpenInstances(ctx, pool, platform, cfg.PDG.Environments, names, pools)
	if err != nil {
		t.Fatal(err)
	}
	s := new(Workspace)
	if err = s.Configure(cfg); err != nil {
		t.Fatal(err)
	}
	if err = s.OpenWithStore(testdb.WorkspaceFixture(t, t.TempDir()), db, true); err != nil {
		t.Fatal(err)
	}
	if err = s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	defer func() { stop(); s.Wait() }()
	mux := http.NewServeMux()
	s.Register(mux, nil)
	verifyApplicantDeployment(t, s, mux, db)
	for stage, want := range map[string]int{"dev": 1, "pre": 1, "prod": 0} {
		d, err := db.In(stage)
		if err != nil {
			t.Fatal(err)
		}
		var total, wrong int
		if err = d.QueryRow(d.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_run_f", "")).Scan(&total); err != nil || total != want {
			t.Fatalf("%s 运行实例数 %d, 期望 %d: %v", stage, total, want, err)
		}
		if err = d.QueryRow(d.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_run_f WHERE target_id='flow_day' AND initiator_id IS NOT NULL AND run_status='success' AND finished_time>=started_time", "")).Scan(&total); err != nil || total != want {
			t.Fatal("运行检索列与实例不一致", stage, total, err)
		}
		if err = d.QueryRow(d.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_workspace_f WHERE stage_code<>? OR task_count<5 OR revision_no<0 OR flow_count<1 OR workspace_name IS NULL", ""), stage).Scan(&wrong); err != nil || wrong != 0 {
			t.Fatal("出现跨库工作区", stage, err)
		}
	}
	var count int
	if err = db.QueryRow(db.SQL("SELECT COUNT(*) FROM pda.src_opr_pdg_workspace_f", "")).Scan(&count); err != nil || count != 0 {
		t.Fatal("公共库不应再写入工作区", count, err)
	}
}

func verifyApplicantDeployment(t *testing.T, s *Workspace, h http.Handler, db *storage.Database) {
	t.Helper()
	identity, err := auth.OpenWithStore(t.TempDir(), auth.Config{Mode: "demo", Users: []auth.Account{
		{ID: "author", Name: "小林", Roles: []string{"developer"}},
		{ID: "other", Name: "小林", Roles: []string{"developer"}},
		{ID: "admin", Name: "管理员", Roles: []string{"admin"}},
		{ID: "root", Name: "超级管理员", Roles: []string{"superadmin"}},
		{ID: "ops", Name: "运维", Roles: []string{"ops"}},
	}}, false, db)
	if err != nil {
		t.Fatal(err)
	}
	defer identity.Close()
	api := identity.Wrap("/api", http.StripPrefix("/api/pdg", h))
	login := func(id, stage string) http.Handler {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/pdg/session", bytes.NewBufferString(`{"id":"`+id+`"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != 200 || len(w.Result().Cookies()) != 1 {
			t.Fatalf("%s 登录失败 %d", id, w.Code)
		}
		cookie := w.Result().Cookies()[0]
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.URL.Path = "/api/pdg" + r.URL.Path
			r.Header.Set("X-PDA-Environment", stage)
			r.AddCookie(cookie)
			api.ServeHTTP(w, r)
		})
	}
	source, target := login("author", "dev"), login("author", "pre")
	admin, root := login("admin", "pre"), login("root", "pre")
	var src, dst domain.Project
	call(t, source, "GET", "/workspace", nil, 200, &src)
	call(t, source, "GET", "/metadata", nil, 200, nil)
	call(t, target, "GET", "/metadata", nil, 404, nil)
	runForRelease(t, s, source, src, "flow_day")
	in := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision, TargetRevision: new(int), Flows: []string{"flow_day"}, Reason: "本人发布"}
	var row ticketView
	call(t, source, "POST", "/releases", in, 200, &row)
	path := "/releases/" + row.ID
	note := map[string]string{"comment": "已核对"}
	call(t, target, "POST", path+"/approve", note, 403, nil)
	call(t, target, "POST", path+"/deploy", note, 409, nil)
	call(t, admin, "POST", path+"/approve", note, 200, &row)
	want := []auth.Member{{ID: "author", Name: "小林"}, {ID: "admin", Name: "管理员"}, {ID: "root", Name: "超级管理员"}}
	if !row.DevelopmentLocked || !slices.Equal(row.Handlers, want) {
		t.Fatalf("待发布人或上线锁异常 %+v", row)
	}
	for _, denied := range []http.Handler{source, login("author", "prod"), login("other", "pre"), login("ops", "pre")} {
		call(t, denied, "POST", path+"/deploy", note, 403, nil)
	}
	call(t, target, "POST", path+"/deploy", note, 200, &row)
	if row.Status != "deployed" || row.DevelopmentLocked || len(row.Handlers) != 0 || len(row.Events) != 3 ||
		row.Events[1].User != "admin" || row.Events[2].User != "author" || row.Events[2].Stage != "pre" {
		t.Fatalf("本人发布后轨迹或锁状态异常 %+v", row)
	}
	for _, duplicate := range []http.Handler{target, admin, root} {
		call(t, duplicate, "POST", path+"/deploy", note, 409, nil)
	}
	call(t, target, "GET", "/workspace", nil, 200, &dst)
	call(t, target, "GET", "/metadata", nil, 404, nil)
	if dst.Revision != 1 || dst.TaskCount != 5 || len(releaseSnapshot(t, source)) != 0 {
		t.Fatal("发布应只写一个目标版本并解除本单的锁")
	}

	// 在预发重新运行并发起第二单。个人入口按来源环境和账号标识区分。
	runForRelease(t, s, admin, dst, "flow_day")
	in.Source, in.Target, in.Revision = "pre", "prod", dst.Revision
	var next ticketView
	call(t, target, "POST", "/releases", in, 200, &next)
	const mine = "/releases?scope=mine"
	var rows []ticketView
	call(t, source, "GET", mine, nil, 200, &rows)
	if len(rows) != 1 || rows[0].ID != row.ID || rows[0].EditScope != nil || rows[0].ReviewVerification != nil {
		t.Fatalf("开发环境仅可见本人从开发提交的单据 %+v", rows)
	}
	call(t, target, "GET", mine, nil, 200, &rows)
	if len(rows) != 1 || rows[0].ID != next.ID {
		t.Fatalf("预发环境仅可见本人从预发提交的单据 %+v", rows)
	}
	for _, viewer := range []http.Handler{login("other", "dev"), admin, root} {
		call(t, viewer, "GET", mine+"&applicant=author", nil, 200, &rows)
		if len(rows) != 0 {
			t.Fatal("本人申请不可读取同名账号、被审批人的单据")
		}
	}
	call(t, admin, "GET", "/releases", nil, 200, &rows)
	if len(rows) != 2 {
		t.Fatal("管理员上线单仍按操作环境展示")
	}
	call(t, login("ops", "pre"), "GET", mine, nil, 403, nil)
	call(t, admin, "GET", "/releases?scope=invalid", nil, 400, nil)
	prodAdmin := login("admin", "prod")
	last := "/releases/" + next.ID
	call(t, prodAdmin, "POST", last+"/approve", note, 200, nil)
	call(t, prodAdmin, "POST", last+"/deploy", note, 200, nil)
	var live domain.Project
	call(t, prodAdmin, "GET", "/workspace", nil, 200, &live)
	if live.Revision != 1 || live.TaskCount != 5 {
		t.Fatal("预发发布到生产后工作区不一致")
	}
}

func TestReleasePath(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "pre", "prod")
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
	call(t, dev, "POST", "/releases/preview", in, 422, nil)
	full := runForRelease(t, s, dev, src, "flow_day")
	call(t, dev, "POST", "/releases/preview", in, 200, &preview)
	if v := preview.Verification; v == nil || len(v.Runs) != 1 || v.Runs[0].RunID != full.ID || v.Runs[0].Count != 5 || v.Source != "pre" || v.Mode != "preview" {
		t.Fatalf("预检未关联完整运行 %+v", v)
	}
	if n := preview.Changed; n != 8 {
		t.Fatalf("未自动展开 5 个任务、工作流、调度和目录，实际 %d", n)
	}
	call(t, dev, "POST", "/releases", in, 409, nil)
	in.TargetRevision = &preview.TargetRevision
	in.Exclude = []string{"ready"}
	call(t, dev, "POST", "/releases/preview", in, 422, nil)
	in.Exclude = nil
	in.Tasks = []string{"dws_pos_realtime"}
	call(t, prod, "POST", "/releases", in, 403, nil)
	var order release.Ticket
	call(t, dev, "POST", "/releases", in, 422, nil)
	runForRelease(t, s, dev, src, "dws_pos_realtime")
	call(t, dev, "POST", "/releases", in, 200, &order)
	call(t, dev, "POST", "/releases", in, 423, nil)
	if order.Status != "pending" || order.Changed != 10 {
		t.Fatalf("%+v", order)
	}
	path := "/releases/" + order.ID
	note := map[string]string{"comment": "已核对"}
	for _, role := range []string{"developer", "ops"} {
		outsider := signed(h, "prod", "旁观", role)
		var foreign []release.Ticket
		call(t, outsider, "GET", "/releases", nil, 200, &foreign)
		if len(foreign) != 0 {
			t.Fatalf("%s 看到了他人上线单", role)
		}
		call(t, outsider, "GET", path, nil, 403, nil)
		call(t, outsider, "POST", path+"/approve", note, 403, nil)
		call(t, outsider, "POST", path+"/deploy", note, 403, nil)
	}
	call(t, signed(h, "pre", "林", "developer"), "GET", path, nil, 200, nil)
	call(t, signed(h, "prod", "陈", "admin"), "GET", path, nil, 200, nil)
	call(t, signed(h, "prod", "超", "superadmin"), "GET", path, nil, 200, nil)
	call(t, dev, "POST", path+"/approve", note, 403, nil)
	call(t, prod, "POST", path+"/approve", note, 403, nil)
	call(t, publish, "POST", path+"/deploy", note, 409, nil)
	call(t, review, "POST", path+"/approve", note, 200, nil)
	call(t, signed(h, "prod", "周", "reviewer"), "POST", path+"/deploy", note, 403, nil)
	call(t, dev, "POST", path+"/deploy", note, 403, nil)
	lock(t, dev, "ready", "acquire", "first-tab", "", 423)
	// 重启不解除上线锁，发布仍只使用审核过的版本。
	_, newServer := sharedService(t, dir, "pre", "prod")
	lock(t, signed(newServer, "pre", "林", "developer"), "flow_day", "acquire", "after-restart", "", 423)
	call(t, signed(newServer, "prod", "陈", "publisher"), "POST", path+"/deploy", note, 200, &order)
	if order.Status != "deployed" || len(order.Events) != 3 || order.Events[2].Stage != "prod" {
		t.Fatal("缺少审批事件")
	}
	call(t, publish, "POST", path+"/deploy", note, 409, nil)
	token := lock(t, dev, "ready", "acquire", "first-tab", "", 200).Token
	call(t, dev, "PUT", writePath, request{Revision: src.Revision, Data: rewrite(t, src.Workspace, "ready", "code", "echo not-reviewed"), Locks: map[string]string{"ready": token}}, 200, nil)
	call(t, prod, "GET", "/workspace", nil, 200, &dst)
	if dst.Revision != 1 || !domain.SameJSON(domain.Assets(src.Workspace)["ready"], domain.Assets(dst.Workspace)["ready"]) {
		t.Fatal("发布使用了新改动")
	}
	var list []release.Ticket
	call(t, prod, "GET", "/releases", nil, 200, &list)
	if len(list) != 1 {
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
	call(t, dev, "POST", "/releases", in, 422, nil)
	runForRelease(t, s, dev, src, "flow_day")
	runForRelease(t, s, dev, src, "dws_pos_realtime")
	call(t, dev, "POST", "/releases", in, 200, &order)
	reject := "/releases/" + order.ID + "/reject"
	call(t, review, "POST", reject, map[string]string{}, 422, nil)
	lock(t, dev, "flow_day", "acquire", "first-tab", "", 423)
	var rejected ticketView
	call(t, review, "POST", reject, note, 200, &rejected)
	if rejected.Status != "rejected" || rejected.DevelopmentLocked || len(rejected.Events) != 2 || rejected.Events[1].Comment != note["comment"] {
		t.Fatal("驳回时应保留审批意见并立即解除本单的上线锁", rejected)
	}
	if got := releaseSnapshot(t, dev); len(got) != 0 {
		t.Fatal("驳回后仍残留锁", got)
	}
	call(t, publish, "POST", "/releases/"+order.ID+"/deploy", note, 409, nil)
	call(t, dev, "POST", "/releases/"+order.ID+"/withdraw", note, 409, nil)
	call(t, dev, "PUT", writePath, request{Revision: src.Revision, Data: rewrite(t, src.Workspace, "ready", "code", "echo stale"), Locks: map[string]string{"ready": token}}, 423, nil)
	lock(t, dev, "flow_day", "acquire", "first-tab", "", 200)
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
	roots, err := release.RequiredRuns(domain.Project{Workspace: doc}, release.Selection{Flows: []string{"down", "up"}, Tasks: []string{"A", "B", "C"}})
	if err != nil || len(roots) != 1 || roots[0].ID != "down" || !slices.Equal(roots[0].Tasks, []string{"A", "B", "C"}) {
		t.Fatalf("完整运行已覆盖的上游不需要另跑 %+v %v", roots, err)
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
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	runForRelease(t, s, dev, src, "jar")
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
	lock(t, dev, "jar", "acquire", "first-tab", "", 423)
	if err := os.WriteFile(file, jar.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	call(t, pre, "POST", base+"/deploy", note, 200, nil)
	call(t, pre, "GET", path, nil, 200, nil)
	_, rolling := sharedService(t, dir, "pre", "prod")
	call(t, signed(rolling, "pre", "访客", "viewer"), "GET", path, nil, 200, nil)
	call(t, signed(rolling, "dev", "林", "developer"), "GET", "/workspace/"+src.ID+"/jars/"+result.ID, nil, 404, nil)
}
