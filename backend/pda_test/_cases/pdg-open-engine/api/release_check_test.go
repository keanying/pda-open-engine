/**
 * [INPUT]: 隔离的开发、预发工作区，完整运行、选区和草稿实例。
 * [OUTPUT]: 检查空流程、主流程覆盖、未通过拦截、历史单据和审批候选人。
 * [POS]: 沿用真实 HTTP 路由与本地运行服务，不使用外部数据源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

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
	if v := m.Verification; v == nil || len(v.Runs) != 1 || v.Runs[0].RunID != whole.ID || v.Runs[0].Target != "flow_day" || v.Runs[0].Count != 5 {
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
	call(t, dev, "POST", "/releases", in, 200, nil)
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
	people := releasePeople{reviewers: all, publishers: all}
	order := release.Ticket{Selection: release.Selection{Target: "pre"}, Applicant: "author", Status: "pending"}
	if p := people.view(order); p.Status != "pending" || !slices.Equal(p.Handlers, all[1:]) {
		t.Fatal("提交人不应待审批", p)
	}
	if len((releasePeople{}).view(order).Handlers) != 0 {
		t.Fatal("没有配置审批人时不应虚构处理人")
	}
	order.Events = []release.Event{{Action: "submit", User: "author"}, {Action: "approve", User: "reviewer"}}
	order.Status = "approved"
	if p := people.view(order); p.Status != "approved" || !slices.Equal(p.Handlers, all[2:]) {
		t.Fatal("发布人必须独立", p)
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
