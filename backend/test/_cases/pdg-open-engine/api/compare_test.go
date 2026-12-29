/**
 * [INPUT]: 隔离工作区、开发、预发、生产和三个不同账号。
 * [OUTPUT]: 验证相邻环境、版本与运行隔离、明细权限和打包差异。
 * [POS]: 通过 HTTP 发布一次后改写脚本，区分新增、未变更和内容变更。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"testing"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
)

func TestEnvironmentComparison(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre", "prod")
	dev := signed(h, "dev", "lin", "developer")
	pre := signed(h, "pre", "lin", "developer")
	var p domain.Project
	call(t, dev, "GET", "/workspace", nil, 200, &p)
	const path = "/releases/compare"
	in := comparisonRequest{Source: "dev", Target: "pre", Revision: p.Revision}
	call(t, signed(h, "dev", "guest", "viewer"), "POST", path, in, 403, nil)
	call(t, pre, "POST", path, in, 403, nil)
	call(t, dev, "POST", path, comparisonRequest{Source: "dev", Target: "prod"}, 403, nil)
	var index release.Manifest
	call(t, dev, "POST", path, in, 200, &index)
	if index.Changed != len(index.Items) || index.Changed < 7 {
		t.Fatal("新增数量错误", index.Changed)
	}
	for _, v := range index.Items {
		if v.Status != "added" || v.After != nil || v.Before != nil {
			t.Fatal("摘要不应含代码或配置")
		}
	}
	in.Kind, in.ID = "task", "ready"
	call(t, dev, "POST", path, in, 422, nil)
	in.TargetRevision = &index.TargetRevision
	var detail release.Manifest
	call(t, dev, "POST", path, in, 200, &detail)
	if len(detail.Items) != 1 || detail.Items[0].Before != nil || detail.Items[0].After == nil {
		t.Fatal("明细范围错误")
	}
	missing := in
	missing.ID = "missing"
	call(t, dev, "POST", path, missing, 404, nil)
	var order release.Ticket
	sel := release.Selection{Source: "dev", Target: "pre", Revision: p.Revision, TargetRevision: in.TargetRevision, Flows: []string{"flow_day"}, Reason: "测试"}
	runForRelease(t, s, dev, p, "flow_day")
	call(t, dev, "POST", "/releases", sel, 200, &order)
	addr := "/releases/" + order.ID
	call(t, signed(h, "pre", "review", "reviewer"), "POST", addr+"/approve", map[string]string{}, 200, nil)
	call(t, signed(h, "pre", "ops", "publisher"), "POST", addr+"/deploy", map[string]string{}, 200, nil)
	call(t, dev, "POST", path, in, 409, nil)
	call(t, dev, "POST", "/releases/preview", sel, 409, nil)
	var after release.Manifest
	call(t, dev, "POST", path, comparisonRequest{Source: "dev", Target: "pre", Revision: p.Revision}, 200, &after)
	for _, v := range after.Items {
		if v.ID == "ready" && v.Status != "same" {
			t.Fatal("已上线的相同版本应无变化")
		}
	}
	call(t, pre, "POST", path, comparisonRequest{Source: "pre", Target: "prod", Revision: after.TargetRevision}, 200, &index)
	if index.Changed != 7 {
		t.Fatal("预发到生产的对象范围错误", index.Changed)
	}
	var promoted domain.Project
	call(t, pre, "GET", "/workspace", nil, 200, &promoted)
	dstRev := 0
	next := release.Selection{Source: "pre", Target: "prod", Revision: promoted.Revision, TargetRevision: &dstRev, Flows: []string{"flow_day"}, Reason: "生产上线"}
	call(t, pre, "POST", "/releases/preview", next, 422, nil)
	call(t, pre, "POST", "/releases", next, 422, nil)
	verified := runForRelease(t, s, signed(h, "pre", "ops", "publisher"), promoted, "flow_day")
	var production release.Manifest
	call(t, pre, "POST", "/releases/preview", next, 200, &production)
	if v := production.Verification; v == nil || v.Source != "pre" || len(v.Runs) != 1 || v.Runs[0].RunID != verified.ID {
		t.Fatal("预发上线不能复用开发环境的运行结果")
	}
	token := lock(t, dev, "ready", "acquire", "first-tab", "", 200).Token
	call(t, dev, "PUT", writePath, request{Revision: p.Revision, Data: rewrite(t, p.Workspace, "ready", "code", "echo next"), Locks: map[string]string{"ready": token}}, 200, nil)
	in.TargetRevision = &after.TargetRevision
	call(t, dev, "POST", path, in, 409, nil)
	in.Revision++
	call(t, dev, "POST", path, in, 200, &detail)
	if len(detail.Items) != 1 || detail.Items[0].Status != "modified" || detail.Items[0].Before == nil || domain.SameJSON(detail.Items[0].After, detail.Items[0].Before) {
		t.Fatal("未识别代码变更")
	}
	sel.Revision, sel.TargetRevision = in.Revision, in.TargetRevision
	var preview release.Manifest
	call(t, dev, "POST", "/releases/preview", sel, 422, nil)
	call(t, dev, "GET", "/workspace", nil, 200, &p)
	runForRelease(t, s, dev, p, "flow_day")
	call(t, dev, "POST", "/releases/preview", sel, 200, &preview)
	if preview.Changed != 1 {
		t.Fatal("预检未复用差异判定", preview.Changed)
	}
	var tickets []release.Ticket
	call(t, dev, "GET", "/releases", nil, 200, &tickets)
	if len(tickets) != 1 {
		t.Fatal("对比不应新建单据")
	}
}
