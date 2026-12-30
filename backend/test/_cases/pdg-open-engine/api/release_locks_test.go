/**
 * [INPUT]: 两个服务实例、独立账号、嵌套画布及上线单生命周期。
 * [OUTPUT]: 核对共享工作流的上线锁、旧令牌失效、并发提交与并发发布、回滚、驳回自动解锁、重叠旧单和相邻环境之间的隔离。
 * [POS]: 隔离 SQLite 库。通过工作区、编辑锁和审批接口验证各入口的一致性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func releaseSnapshot(t *testing.T, h http.Handler) map[string]domain.Lease {
	t.Helper()
	var result struct{ Locks map[string]domain.Lease }
	call(t, h, "GET", leasePath, nil, 200, &result)
	return result.Locks
}

func TestFreezeScope(t *testing.T) {
	src := domain.Project{Workspace: json.RawMessage(warehouse)}
	want := []string{"A", "B", "C", "D", "E", "X", "Z", "dim", "dwd", "main", "ods"}
	for _, in := range []release.Selection{
		{Tasks: []string{"C"}},
		{Flows: []string{"dim"}},
		{Flows: []string{"main"}, Exclude: []string{"E"}},
		{Flows: []string{"main", "ods"}, Tasks: []string{"B", "E"}},
	} {
		scope, err := release.FreezeScope(src, in)
		if err != nil || !slices.Equal(scope.IDs, want) {
			t.Fatalf("主流程锁定范围不完整 %+v %v", scope, err)
		}
	}
	src.Workspace = json.RawMessage(`{"tasks":[{"id":"shared"},{"id":"outside"},{"id":"source"}],
	"flows":[{"id":"a","nodes":[{"taskId":"shared"},{"flowId":"empty"}],"dependsOn":["up"]},
	{"id":"b","nodes":[{"taskId":"shared"}]},{"id":"empty","nodes":[]},
	{"id":"up","nodes":[{"taskId":"source"}]},{"id":"other","nodes":[{"taskId":"outside"}],"dependsOn":["up"]}]}`)
	for _, tc := range []struct {
		in   release.Selection
		want []string
	}{
		{release.Selection{Tasks: []string{"shared"}}, []string{"a", "b", "empty", "shared", "source", "up"}},
		{release.Selection{Flows: []string{"empty"}}, []string{"a", "empty", "shared", "source", "up"}},
		{release.Selection{Flows: []string{"b"}}, []string{"b", "shared"}},
	} {
		scope, err := release.FreezeScope(src, tc.in)
		if err != nil || !slices.Equal(scope.IDs, tc.want) {
			t.Fatalf("共享成员、上游或空流程的锁定范围错误 %v %+v %v", tc.want, scope, err)
		}
	}
}

func TestReleaseLocksEntireFlowAndWithdraw(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre")
	dev := signed(h, "dev", "author", "developer")
	other := signed(h, "dev", "other", "superadmin")
	var p domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &p)
	runForRelease(t, s, dev, p, "flow_day")
	in := release.Selection{Source: "dev", Target: "pre", Revision: p.Revision, TargetRevision: new(int), Tasks: []string{"ready"}, Reason: "只选一个任务"}
	const tab = "author-window"
	held := lock(t, dev, "ready", "acquire", tab, "", 200)
	sibling := lock(t, other, "check_amount", "acquire", "other-window", "", 200)
	call(t, dev, "POST", "/releases/preview", in, 200, nil)
	call(t, dev, "POST", "/releases", in, 423, nil)
	if got := lock(t, dev, "ready", "renew", tab, held.Token, 200); got.Token != held.Token {
		t.Fatal("提交失败不应销毁原租约")
	}
	lock(t, other, "check_amount", "release", "other-window", sibling.Token, 200)
	var order release.Ticket
	call(t, dev, "POST", "/releases", in, 200, &order)
	if order.EditScope == nil || order.EditScope.Workspace != p.ID || len(order.EditScope.IDs) != 6 {
		t.Fatalf("单任务上线未锁定整流 %+v", order.EditScope)
	}
	_, otherHost := sharedService(t, dir, "dev", "pre")
	peer := signed(otherHost, "dev", "peer", "developer")
	for _, client := range []http.Handler{dev, peer, other} {
		locks := releaseSnapshot(t, client)
		if len(locks) != 6 {
			t.Fatalf("工作区锁定范围错误 %+v", locks)
		}
		for _, id := range []string{"flow_day", "ready", "ods_store_orders", "dim_retail_store", "dwd_paid_order", "check_amount"} {
			v := locks[id]
			if v.ReleaseID != order.ID || v.ReleaseStatus != "pending" || v.Since != order.Created || v.Token != "" || v.Expires != 0 || v.Owner != order.Applicant {
				t.Fatalf("错误的上线锁 %+v", v)
			}
		}
		for _, action := range []string{"acquire", "renew", "release", "take"} {
			call(t, client, "POST", leasePath, leaseRequest{Action: action, Client: tab, IDs: []string{"ready"}, Tokens: map[string]string{"ready": held.Token}, Expected: &domain.Lease{Owner: order.Applicant, Since: order.Created}}, 423, nil)
		}
	}
	// 一个已冻结的成员使整批编辑请求回滚，不能留下半个成功的锁操作。
	call(t, dev, "POST", leasePath, leaseRequest{Action: "acquire", Client: tab, IDs: []string{"dws_pos_realtime", "flow_day"}}, 423, nil)
	if _, ok := releaseSnapshot(t, dev)["dws_pos_realtime"]; ok {
		t.Fatal("失败的批量占锁未回滚")
	}
	stale := request{Revision: p.Revision, Data: rewrite(t, p.Workspace, "ready", "code", "echo old"), Locks: map[string]string{"ready": held.Token}}
	call(t, dev, "PUT", writePath, stale, 423, nil)
	// 日常协作不再要求流程令牌，但仍不能绕过已提交的上线单。
	frozen := request{Revision: p.Revision, Data: rewrite(t, p.Workspace, "flow_day", "name", "不可改名")}
	call(t, dev, "PUT", writePath, frozen, 423, nil)
	call(t, peer, "PUT", writePath, frozen, 423, nil)
	call(t, dev, "POST", "/workspace/"+p.ID+"/runs", scheduler.Request{Revision: p.Revision, Target: "flow_day"}, 423, nil)
	// 独立任务仍可编辑。工作区版本递增不能让原单提前解锁。
	outside := lock(t, peer, "dws_pos_realtime", "acquire", "peer-window", "", 200)
	edit := request{Revision: p.Revision, Data: rewrite(t, p.Workspace, outside.ID, "name", "实时营业额新名称"), Locks: map[string]string{outside.ID: outside.Token}}
	call(t, peer, "PUT", writePath, edit, 200, nil)
	lock(t, peer, "flow_day", "acquire", "peer-window", "", 423)
	path := "/releases/" + order.ID + "/withdraw"
	call(t, other, "POST", path, map[string]string{}, 403, nil)
	call(t, dev, "POST", path, map[string]string{}, 200, nil)
	if got := releaseSnapshot(t, peer); len(got) != 1 || got[outside.ID].Owner != "peer" {
		t.Fatal("撤回影响了其他锁或恢复了旧令牌", got)
	}
	call(t, dev, "GET", "/workspace", nil, 200, &p)
	stale.Revision = p.Revision
	stale.Data = rewrite(t, p.Workspace, "ready", "code", "echo old")
	call(t, dev, "PUT", writePath, stale, 423, nil)
	fresh := lock(t, dev, "ready", "acquire", tab, "", 200)
	if fresh.Token == held.Token || fresh.Token == "" {
		t.Fatal("旧令牌被复用")
	}
	stale.Locks["ready"] = fresh.Token
	call(t, dev, "PUT", writePath, stale, 200, nil)
}

func concurrentReleasePosts(t *testing.T, first, second http.Handler, path string, in any) []int {
	t.Helper()
	payload, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	result := make(chan int, 2)
	for _, client := range []http.Handler{first, second} {
		go func(client http.Handler) {
			<-start
			req := httptest.NewRequest("POST", path, bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			client.ServeHTTP(w, req)
			result <- w.Code
		}(client)
	}
	close(start)
	codes := []int{<-result, <-result}
	slices.Sort(codes)
	return codes
}

func TestReleaseLockCompetingSubmissions(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre")
	_, peer := sharedService(t, dir, "dev", "pre")
	first := signed(h, "dev", "first", "developer")
	second := signed(peer, "dev", "second", "developer")
	var p domain.Project
	call(t, first, "GET", "/workspace", nil, 200, &p)
	runForRelease(t, s, first, p, "flow_day")
	runForRelease(t, s, first, p, "dws_pos_realtime")
	in := release.Selection{Source: "dev", Target: "pre", Revision: p.Revision, TargetRevision: new(int), Flows: []string{"flow_day"}, Reason: "并发提交"}
	codes := concurrentReleasePosts(t, first, second, "/releases", in)
	if !slices.Equal(codes, []int{200, 423}) {
		t.Fatalf("同一主流程并发提交 %v", codes)
	}
	reviewer := signed(h, "pre", "reviewer", "admin")
	publisher := signed(peer, "pre", "publisher", "superadmin")
	var orders []release.Ticket
	call(t, reviewer, "GET", "/releases", nil, 200, &orders)
	if len(orders) != 1 {
		t.Fatal("产生了重复上线单", len(orders))
	}
	in.Flows = nil
	in.Tasks = []string{"dws_pos_realtime"}
	var other release.Ticket
	call(t, first, "POST", "/releases", in, 200, &other)
	note := map[string]string{}
	path := "/releases/" + orders[0].ID
	call(t, reviewer, "POST", path+"/approve", note, 200, nil)
	// 审批管理员和另一实例的超级管理员同时发布，只允许一个事务落库。
	codes = concurrentReleasePosts(t, reviewer, publisher, path+"/deploy", note)
	if !slices.Equal(codes, []int{200, 409}) {
		t.Fatalf("同一上线单并发发布 %v", codes)
	}
	var result releaseDetail
	call(t, reviewer, "GET", path, nil, 200, &result)
	if result.Ticket.Status != "deployed" || len(result.Ticket.Events) != 3 || result.Ticket.Events[2].Action != "deploy" {
		t.Fatal("并发发布后审批链路不完整或重复")
	}
	call(t, reviewer, "POST", "/releases/"+other.ID+"/approve", note, 409, nil)
	locks := releaseSnapshot(t, first)
	if len(locks) != 1 || locks["dws_pos_realtime"].ReleaseID != other.ID {
		t.Fatal("不相交的单据没有独立生效", locks)
	}
	call(t, first, "POST", "/releases/"+other.ID+"/withdraw", note, 200, nil)
	if len(releaseSnapshot(t, second)) != 0 {
		t.Fatal("所有单据结束后仍存在上线锁")
	}
}

func TestReleaseLockAcrossThreeStages(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre", "prod")
	author := signed(h, "dev", "author", "developer")
	pre := signed(h, "pre", "author", "admin")
	reviewer := signed(h, "pre", "reviewer", "admin")
	publisher := signed(h, "pre", "publisher", "admin")
	note := map[string]string{}
	var src, dst domain.Project
	submit := func() string {
		t.Helper()
		call(t, author, "GET", "/workspace", nil, 200, &src)
		call(t, pre, "GET", "/workspace", nil, 200, &dst)
		runForRelease(t, s, author, src, "flow_day")
		in := release.Selection{Source: "dev", Target: "pre", Revision: src.Revision, TargetRevision: &dst.Revision, Flows: []string{"flow_day"}, Reason: "发布到预发"}
		var row release.Ticket
		call(t, author, "POST", "/releases", in, 200, &row)
		path := "/releases/" + row.ID
		call(t, reviewer, "POST", path+"/approve", note, 200, nil)
		return path
	}
	call(t, publisher, "POST", submit()+"/deploy", note, 200, nil)
	call(t, pre, "GET", "/workspace", nil, 200, &dst)
	runForRelease(t, s, pre, dst, "flow_day")
	in := release.Selection{Source: "pre", Target: "prod", Revision: dst.Revision, TargetRevision: new(int), Flows: []string{"flow_day"}, Reason: "发布到生产"}
	var prod release.Ticket
	call(t, pre, "POST", "/releases", in, 200, &prod)
	// 预发锁不跨环境抢占开发工作区。新版本写入预发前仍要检查预发的在途单。
	token := lock(t, author, "ready", "acquire", "dev-window", "", 200)
	edit := request{Revision: src.Revision, Data: rewrite(t, src.Workspace, "ready", "code", "echo new"), Locks: map[string]string{"ready": token.Token}}
	call(t, author, "PUT", writePath, edit, 200, nil)
	path := submit()
	call(t, publisher, "POST", path+"/deploy", note, 423, nil)
	lock(t, author, "flow_day", "acquire", "dev-window", "", 423)
	var blocked domain.Project
	call(t, pre, "GET", "/workspace", nil, 200, &blocked)
	if dst.Revision != blocked.Revision || !domain.SameJSON(dst.Workspace, blocked.Workspace) {
		t.Fatal("发布失败不应改变预发版本")
	}
	call(t, pre, "POST", "/releases/"+prod.ID+"/withdraw", note, 200, nil)
	call(t, publisher, "POST", path+"/deploy", note, 200, nil)
	lock(t, author, "flow_day", "acquire", "dev-window", "", 200)
}

func TestReleaseLockLegacyOverlap(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "pre")
	author := signed(h, "dev", "author", "developer")
	reviewer := signed(h, "pre", "reviewer", "admin")
	var p domain.Project
	call(t, author, "GET", "/workspace", nil, 200, &p)
	// 升级前存在两张重叠的在途单和一张已结束的驳回单。最后一张缺少历史版本。
	tx, err := s.Transaction(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i, status := range []string{"rejected", "pending", "approved"} {
		row := release.Ticket{ID: status, Applicant: "author", Name: "提交人", Status: status, Created: int64(i + 1),
			Selection: release.Selection{Source: "dev", Target: "pre", Revision: p.Revision, Tasks: []string{"ready"}}}
		if status == "approved" {
			row.Revision += 100
		}
		row.Note("submit", "dev", "历史单据", release.Actor{ID: row.Applicant, Name: row.Name})
		if err = repository.InsertTicket(tx, row, release.Bundle{}); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	check := func(id, status string) {
		t.Helper()
		locked := releaseSnapshot(t, author)
		if len(locked) != 6 || locked["flow_day"].ReleaseID != id || locked["check_amount"].ReleaseStatus != status {
			t.Fatalf("历史单据锁定范围或顺序错误 %+v", locked)
		}
	}
	check("pending", "pending")
	note := map[string]string{"comment": "需补充说明"}
	var result ticketView
	call(t, reviewer, "POST", "/releases/pending/reject", note, 200, &result)
	if result.Status != "rejected" || result.DevelopmentLocked {
		t.Fatalf("旧单驳回后仍占用上线锁 %+v", result)
	}
	call(t, author, "POST", "/releases/pending/withdraw", note, 409, nil)
	check("approved", "approved")
	call(t, author, "POST", "/releases/approved/withdraw", note, 200, nil)
	if got := releaseSnapshot(t, author); len(got) != 0 {
		t.Fatal("升级前已驳回的历史单不能重新锁定开发内容", got)
	}
}
