/**
 * [INPUT]: 隔离的开发、预发工作区，完整运行、选区和草稿实例。
 * [OUTPUT]: 检查空流程、主流程覆盖、来源时区、目标原有计划、目标基线负责人、无调度旧单补验、旧单锁定与冻结发布。区分审批和发布候选人。
 * [POS]: 沿用真实 HTTP 路由与本地运行服务，不使用外部数据源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func TestReleaseChecksExistingTargetSchedule(t *testing.T) {
	s, _ := sharedService(t, t.TempDir(), "dev", "pre")
	pre, err := s.runner.ForStage("pre")
	if err != nil {
		t.Fatal(err)
	}
	pre.Cloud = &execution.DLC{}
	pre.Mode = "dlc"
	dst := domain.Project{
		Workspace: json.RawMessage(`{"folders":[{"id":"root","name":"目录"}],"tasks":[
			{"id":"sql","name":"日结","type":"sql","folderId":"root","engine":"sql","code":"SELECT 1"},
			{"id":"py","name":"脚本","type":"python","folderId":"root","code":"# 待补"}],
			"flows":[{"id":"main","name":"汇总","folderId":"root","nodes":[{"taskId":"sql"},{"taskId":"py"}],"edges":[],"groups":[]}]}`),
		Ops: json.RawMessage(`{"instances":[],"baselines":[],"schedules":[
			{"id":"s","name":"预发计划","target":"main","cron":"0 8 * * *","enabled":true,"execution":"dlc"}]}`),
	}
	// 计划只存在于目标环境。原有空节点填入脚本后，预发 DLC 不再能执行它。
	b := release.Bundle{Workspace: bytes.Replace(dst.Workspace, []byte("# 待补"), []byte("print(1)"), 1)}
	if _, _, err = s.releaseOperations("pre", dst, b, nil); err == nil || !strings.Contains(err.Error(), "预发计划") || !strings.Contains(err.Error(), "DLC") {
		t.Fatalf("目标原有调度未复核：%v", err)
	}
	b.Workspace = bytes.Replace(dst.Workspace, []byte("SELECT 1"), []byte("SELECT 2"), 1)
	next, changed, err := s.releaseOperations("pre", dst, b, nil)
	if err != nil || changed || !domain.SameJSON(next, dst.Ops) {
		t.Fatalf("只更新 SQL 不应改写目标调度：%v %s", err, next)
	}
	b.Manifest.Items = []release.Item{{ID: "b", Kind: "baseline", Status: "added", After: json.RawMessage(`{"id":"b","name":"日报","time":"08:00","events":["late"],"target":"main","ownerId":"ops","enabled":true}`)}}
	if _, _, err = s.releaseOperations("pre", dst, b, map[string]string{"dev": "开发"}); err == nil || !strings.Contains(err.Error(), "负责人") {
		t.Fatal("预发缺少负责人应阻止发布", err)
	}
	if _, changed, err = s.releaseOperations("pre", dst, b, map[string]string{"ops": "运维"}); err != nil || !changed {
		t.Fatal("预发有可用负责人应正常合并", err)
	}
}

func TestReleaseRequiresWholeRun(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre")
	dev := signed(h, "dev", "dev", "developer")
	var src domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	zero := 0
	in := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision, TargetRevision: &zero, Tasks: []string{"ready"}, Reason: "单任务也要检查所属工作流"}
	deny := func() {
		t.Helper()
		call(t, dev, "POST", "/releases/preview", in, 422, nil)
		call(t, dev, "POST", "/releases", in, 422, nil)
	}
	runForRelease(t, s, dev, src, "ready")
	deny()
	runForCheck(t, s, dev, src.ID, scheduler.Request{Target: "flow_day", Revision: src.Revision, Draft: src.Workspace})
	deny()
	for _, selected := range [][]string{{"ready"}, {"ready", "ods_store_orders", "dim_retail_store", "dwd_paid_order", "check_amount"}} {
		v := runForCheck(t, s, dev, src.ID, scheduler.Request{Target: "flow_day", Revision: src.Revision, Selection: selected})
		if !v.Partial {
			t.Fatal("选区执行不能作为完整运行", selected)
		}
		deny()
	}
	whole := runForRelease(t, s, dev, src, "flow_day")
	var m release.Manifest
	call(t, dev, "POST", "/releases/preview", in, 200, &m)
	if v := m.Verification; v == nil || v.Timezone != s.runner.Zone.String() || len(v.Runs) != 1 || v.Runs[0].RunID != whole.ID || v.Runs[0].Target != "flow_day" || v.Runs[0].Count != 5 {
		t.Fatalf("单任务缺少所属工作流凭据 %+v", v)
	}
	// 预检之后发起另一轮。运行中和取消后均不能使用之前的成功实例。
	var key struct{ ID string }
	path := "/workspace/" + src.ID + "/runs"
	call(t, dev, "POST", path, scheduler.Request{Target: "flow_day", Revision: src.Revision}, 202, &key)
	call(t, dev, "POST", "/releases", in, 422, nil)
	call(t, dev, "POST", path+"/"+key.ID+"/cancel", map[string]string{}, 200, nil)
	s.runner.Wait()
	deny()
	runForRelease(t, s, dev, src, "flow_day")
	var ticket release.Ticket
	call(t, dev, "POST", "/releases", in, 200, &ticket)
	if ticket.Timezone != m.Verification.Timezone {
		t.Fatalf("上线单未沿用核验时区 %q", ticket.Timezone)
	}
}

func TestReleaseEmptyAndNestedWorkflows(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre")
	dev := signed(h, "dev", "dev", "developer")
	var src domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	var doc domain.Document
	if err := json.Unmarshal(src.Workspace, &doc); err != nil {
		t.Fatal(err)
	}
	doc.Flows = append(doc.Flows,
		json.RawMessage(`{"id":"blank","name":"空流程","folderId":"root","nodes":[],"edges":[],"groups":[]}`),
		json.RawMessage(`{"id":"dim","name":"DIM","folderId":"root","nodes":[],"edges":[],"groups":[]}`),
		json.RawMessage(`{"id":"main","name":"主流程","folderId":"root","nodes":[{"flowId":"flow_day"},{"flowId":"dim"}],"edges":[["flow_day","dim"]],"groups":[]}`))
	tokens := map[string]string{}
	for _, id := range []string{"blank", "dim", "main"} {
		tokens[id] = lock(t, dev, id, "acquire", "flow-tab", "", 200).Token
	}
	payload, _ := json.Marshal(doc)
	call(t, dev, "PUT", writePath, request{Data: payload, Revision: src.Revision, Locks: tokens}, 200, nil)
	call(t, dev, "GET", "/workspace", nil, 200, &src)
	zero := 0
	in := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision, TargetRevision: &zero, Flows: []string{"blank"}, Reason: "保留空工作流结构"}
	var m release.Manifest
	call(t, dev, "POST", "/releases/preview", in, 200, &m)
	if m.Changed != 1 || m.Verification == nil || len(m.Verification.Runs) != 1 || m.Verification.Runs[0].RunID != "" || m.Verification.Runs[0].Empty != 1 {
		t.Fatalf("空结构不要求运行也不伪造成功 %+v", m)
	}
	var ticket release.Ticket
	call(t, dev, "POST", "/releases", in, 200, &ticket)
	path := "/releases/" + ticket.ID
	call(t, signed(h, "pre", "zhou", "reviewer"), "POST", path+"/approve", map[string]string{}, 200, nil)
	publisher := signed(h, "pre", "chen", "publisher")
	call(t, publisher, "POST", path+"/deploy", map[string]string{}, 200, nil)
	var dst domain.Project
	call(t, publisher, "GET", "/workspace", nil, 200, &dst)
	if dst.Revision != 1 || dst.TaskCount != 0 || domain.Assets(dst.Workspace)["blank"] == nil {
		t.Fatal("空工作流未完整发布到预发")
	}
	in.TargetRevision = &dst.Revision
	in.Flows = []string{"dim"}
	call(t, dev, "POST", "/releases/preview", in, 200, &m)
	if v := m.Verification; v == nil || len(v.Runs) != 1 || v.Runs[0].Target != "dim" || v.Runs[0].Count != 0 {
		t.Fatal("单独上线空子工作流不能要求运行父工作流", v)
	}
	in.Flows = []string{"main", "dim"}
	runForRelease(t, s, dev, src, "flow_day")
	call(t, dev, "POST", "/releases/preview", in, 422, nil)
	call(t, dev, "POST", "/releases", in, 422, nil)
	full := runForRelease(t, s, dev, src, "main")
	call(t, dev, "POST", "/releases/preview", in, 200, &m)
	if v := m.Verification; v == nil || len(v.Runs) != 1 || v.Runs[0].Count != 5 || v.Runs[0].Empty != 1 || v.Runs[0].RunID != full.ID {
		t.Fatal("主流程应覆盖有效任务并忽略空 DIM", v)
	}
	in.Tasks = []string{"ready", "dim_retail_store"}
	call(t, dev, "POST", "/releases", in, 200, nil)
}

func TestReleaseHandlerEligibility(t *testing.T) {
	all := []auth.Member{{ID: "author"}, {ID: "reviewer"}, {ID: "publisher"}}
	people := releasePeople{
		reviewers: all, publishers: all[1:],
		submitters: map[string]auth.Member{"author": all[0], "other": {ID: "other"}},
	}
	order := release.Ticket{Selection: release.Selection{Target: "pre"}, Applicant: "author", Status: "pending"}
	if p := people.view(order); p.Status != "pending" || !slices.Equal(p.Handlers, all[1:]) {
		t.Fatal("提交人不应待审批", p)
	}
	if len((releasePeople{}).view(order).Handlers) != 0 {
		t.Fatal("没有配置审批人时不应虚构处理人")
	}
	order.Events = []release.Event{{Action: "submit", User: "author"}, {Action: "approve", Stage: "pre", User: "reviewer"}}
	order.Status = "approved"
	if p := people.view(order); p.Status != "approved" || !slices.Equal(p.Handlers, all) {
		t.Fatal("本人、审批管理员和其他发布人都可发布，其他开发不能发布", p)
	}
	people.publishers = all
	if p := people.view(order); !slices.Equal(p.Handlers, all) {
		t.Fatal("提交人不能在发布名单中重复出现", p)
	}
	people.publishers = all[1:]
	delete(people.submitters, order.Applicant)
	if p := people.view(order); !slices.Equal(p.Handlers, all[1:]) {
		t.Fatal("失去打包资格的提交人仍在候选名单中", p)
	}
	for _, status := range []string{"rejected", "withdrawn", "deployed"} {
		order.Status = status
		if len(people.view(order).Handlers) != 0 {
			t.Fatal("终态不应有待处理人")
		}
	}
}

func TestReleaseRunProofBoundaries(t *testing.T) {
	required := release.RunTarget{ID: "main", Tasks: []string{"a", "b"}}
	ok := scheduler.FullRun{Outcome: scheduler.Outcome{ID: "instance", Target: "main", Status: "success", End: 10}, Tasks: []string{"a", "b"}}
	if issue := runIssue(required, ok); issue != "" {
		t.Fatal(issue)
	}
	for _, status := range []string{"running", "stopped", "failed", "unknown", "skipped", "incomplete"} {
		r := ok
		r.Status = status
		if runIssue(required, r) == "" {
			t.Errorf("错误放行 %s", status)
		}
	}
	for _, change := range []func(*scheduler.FullRun){
		func(r *scheduler.FullRun) { r.End = 0 },
		func(r *scheduler.FullRun) { r.Target = "other" },
		func(r *scheduler.FullRun) { r.Tasks = []string{"a", "c"} },
		func(r *scheduler.FullRun) { r.Tasks = []string{"a"} },
	} {
		r := ok
		change(&r)
		if runIssue(required, r) == "" {
			t.Errorf("凭据不完整或任务集合不同，仍放行 %+v", r)
		}
	}
}

func TestReleaseWithoutProofCanOnlyClose(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre")
	dev := signed(h, "dev", "author", "developer")
	for _, status := range []string{"pending", "approved"} {
		legacy := release.Ticket{ID: domain.NewID(), Applicant: "author", Status: status,
			Selection: release.Selection{Source: "dev", Target: "pre", Revision: 1, TargetRevision: new(int)}}
		legacy.Note("submit", "dev", "旧单", release.Actor{ID: "author"})
		action, user := "approve", signed(h, "pre", "zhou", "reviewer")
		if status == "approved" {
			legacy.Note("approve", "pre", "", release.Actor{ID: "zhou"})
			action, user = "deploy", signed(h, "pre", "chen", "publisher")
		}
		tx, err := s.Transaction(context.Background(), true)
		if err != nil {
			t.Fatal(err)
		}
		if err = repository.InsertTicket(tx, legacy, release.Bundle{}); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
		path := "/releases/" + legacy.ID + "/"
		call(t, user, "POST", path+action, map[string]string{}, 409, nil)
		call(t, dev, "POST", path+"withdraw", map[string]string{}, 200, nil)
	}
}

func TestReleaseLegacyReview(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre")
	author := signed(h, "dev", "author", "developer")
	reviewer := signed(h, "pre", "reviewer", "admin")
	publisher := signed(h, "pre", "publisher", "admin")
	var src, dst domain.Project
	call(t, author, "GET", "/workspace", nil, 200, &src)
	call(t, reviewer, "GET", "/workspace", nil, 200, &dst)
	in := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision, TargetRevision: &dst.Revision,
		Flows: []string{"flow_day"}, Reason: "历史申请"}
	legacy := src
	legacy.Ops = nil // 旧单只冻结工作区，不能引入后来启用的调度。
	frozen, err := release.Pack(legacy, dst, in)
	if err != nil {
		t.Fatal(err)
	}
	run := runForRelease(t, s, author, src, "flow_day")
	insert := func(b release.Bundle, at int64) string {
		t.Helper()
		row := release.Ticket{Selection: in, ID: domain.NewID(), Status: "pending", Applicant: "author",
			Name: "提交人", Created: at, Changed: b.Manifest.Changed}
		row.Note("submit", "dev", in.Reason, release.Actor{ID: row.Applicant, Name: row.Name})
		tx, err := s.Transaction(context.Background(), true)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := repository.InsertTicket(tx, row, b); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		return "/releases/" + row.ID
	}
	type detail struct {
		Ticket           release.Ticket
		Manifest         release.Manifest
		Recheck          *release.Verification
		Blocked          string
		CheckUnavailable bool
	}
	note := map[string]string{"comment": "核对原包"}
	blocked := func(path, reason string) {
		t.Helper()
		var got detail
		call(t, reviewer, "GET", path, nil, 200, &got)
		if got.Recheck != nil || !strings.Contains(got.Blocked, reason) || got.CheckUnavailable {
			t.Fatalf("阻断原因与预期不符 %q %q", reason, got.Blocked)
		}
		call(t, reviewer, "POST", path+"/approve", note, 409, nil)
		call(t, reviewer, "GET", path, nil, 200, &got)
		if got.Ticket.Status != "pending" || len(got.Ticket.Events) != 1 || got.Ticket.ReviewVerification != nil {
			t.Fatal("拒绝放行后改变了原单")
		}
	}

	// 模拟升级前源工作区已经产生新版本，在途单仍指向原版本。
	token := lock(t, author, "ready", "acquire", "legacy-review", "", 200).Token
	call(t, author, "PUT", writePath, request{Revision: src.Revision, Locks: map[string]string{"ready": token},
		Data: rewrite(t, src.Workspace, "ready", "code", "echo newer")}, 200, nil)
	lock(t, author, "ready", "release", "legacy-review", token, 200)
	late := insert(frozen, run.Start-1)
	blocked(late, "尚无完整运行")
	call(t, reviewer, "POST", late+"/reject", note, 200, nil)
	blocked(insert(frozen, run.End-1), "未全部成功")
	modified := frozen
	modified.Workspace = rewrite(t, frozen.Workspace, "ready", "code", "echo changed")
	blocked(insert(modified, run.End), "内容不一致")
	modified = frozen
	modified.Manifest.Items = slices.Clone(frozen.Manifest.Items)
	modified.Manifest.Items[0].Name = "不同的变更清单"
	blocked(insert(modified, run.End), "内容不一致")
	modified = frozen
	modified.Manifest.Verification = &release.Verification{Source: "dev", Revision: src.Revision, Mode: "dlc",
		Runs: []release.RunProof{{Target: "flow_day", RunID: run.ID, End: run.End, Count: 5}}}
	blocked(insert(modified, run.End), "执行模式")

	path := insert(frozen, run.End)
	concurrent := insert(frozen, run.End)
	lock(t, author, "ready", "acquire", "legacy-review", "", 423)
	var got detail
	call(t, reviewer, "GET", path, nil, 200, &got)
	if got.CheckUnavailable || got.Blocked != "" || got.Recheck == nil || len(got.Recheck.Runs) != 1 ||
		got.Recheck.Runs[0].RunID != run.ID || got.Manifest.Verification != nil || got.Ticket.ReviewVerification != nil {
		t.Fatalf("未按提交版本只读核验 %q %+v", got.Blocked, got.Recheck)
	}
	call(t, signed(h, "pre", "author", "admin"), "POST", path+"/approve", note, 403, nil)
	call(t, signed(h, "pre", "other", "ops"), "POST", path+"/approve", note, 403, nil)
	var approved release.Ticket
	call(t, reviewer, "POST", path+"/approve", note, 200, &approved)
	if approved.Status != "approved" || approved.ReviewVerification == nil ||
		approved.ReviewVerification.Runs[0].RunID != run.ID || len(approved.Events) != 2 {
		t.Fatal("审批未保存原始运行依据")
	}
	call(t, reviewer, "POST", path+"/approve", note, 409, nil)
	call(t, signed(h, "pre", "reviewer", "reviewer"), "POST", path+"/deploy", note, 403, nil)
	call(t, publisher, "GET", concurrent, nil, 200, nil)
	_, restart := sharedService(t, dir, "dev", "pre")
	after := signed(restart, "pre", "reviewer", "admin")
	var saved detail
	call(t, after, "GET", path, nil, 200, &saved)
	if saved.Manifest.Verification != nil || saved.Recheck != nil || saved.Ticket.ReviewVerification == nil || saved.Blocked != "" {
		t.Fatal("重启后未区分原始清单和审批补验记录")
	}
	call(t, after, "POST", path+"/deploy", note, 200, nil)
	call(t, after, "GET", "/workspace", nil, 200, &dst)
	if dst.Revision != 1 || bytes.Contains(dst.Ops, []byte("sch_day")) || !domain.SameJSON(dst.Workspace, frozen.Workspace) {
		t.Fatal("应只发布审批时核对的原包")
	}
	blocked(concurrent, "目标版本已变更")
	call(t, author, "POST", concurrent+"/withdraw", note, 200, nil)
}
