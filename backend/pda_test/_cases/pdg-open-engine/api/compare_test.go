/**
 * [INPUT]: 隔离工作区、开发、预发、生产和三个不同账号。
 * [OUTPUT]: 验证相邻环境、版本与运行隔离、调度与基线、明细权限和打包差异。
 * [POS]: 核对 HTTP 打包快照、配置并发修改和目标环境写入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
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
	if index.Changed != 8 {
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

func TestPublishBoundSettings(t *testing.T) {
	s, h := sharedService(t, t.TempDir(), "dev", "pre", "prod")
	dev := signed(h, "dev", "lin", "developer")
	pre := signed(h, "pre", "chen", "admin")
	prod := signed(h, "prod", "admin", "superadmin")
	read := func(who http.Handler) domain.Project {
		t.Helper()
		var p domain.Project
		call(t, who, "GET", "/workspace", nil, 200, &p)
		return p
	}
	change := func(who http.Handler, p domain.Project, key, value string, status int) {
		t.Helper()
		data := bytes.Replace(p.Ops, []byte(key), []byte(value), 1)
		if bytes.Equal(data, p.Ops) {
			t.Fatal("未找到运维配置", key)
		}
		call(t, who, "PUT", "/workspace/"+p.ID+"/ops", request{Revision: p.OpsRevision, Data: data}, status, nil)
	}
	p, dst := read(dev), read(pre)
	var config map[string]any
	if err := json.Unmarshal(p.Ops, &config); err != nil {
		t.Fatal(err)
	}
	config["baselines"] = []any{
		map[string]any{"id": "bl1", "name": "日结保障", "target": "flow_day", "owner": "林晓", "enabled": true, "events": []string{"warning", "late", "failed"}, "lead": 20, "time": "09:00", "ack": "dev-alert", "updatedAt": "dev-time"},
		map[string]any{"id": "bl2", "name": "实时保障", "target": "dws_pos_realtime", "enabled": true, "events": []string{"failed"}, "time": "11:00"},
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	in := release.Selection{Source: "dev", Target: "pre", Revision: p.Revision, TargetRevision: &dst.Revision, OpsRevision: &p.OpsRevision, TargetOpsRevision: &dst.OpsRevision, Flows: []string{"flow_day"}, Reason: "日结上线"}
	call(t, dev, "PUT", "/workspace/"+p.ID+"/ops", request{Revision: p.OpsRevision, Data: data}, 200, nil)
	call(t, dev, "POST", "/releases/preview", in, 409, nil)
	p = read(dev)
	runForRelease(t, s, dev, p, "flow_day")
	cp := comparisonRequest{Source: "dev", Target: "pre", Revision: p.Revision, TargetRevision: &dst.Revision, Kind: "baseline", ID: "bl1", OpsRevision: &p.OpsRevision, TargetOpsRevision: &dst.OpsRevision}
	var diff release.Manifest
	call(t, dev, "POST", "/releases/compare", cp, 200, &diff)
	if len(diff.Items) != 1 || diff.Items[0].Binding != "flow_day" || bytes.Contains(diff.Items[0].After, []byte("dev-alert")) || diff.OpsRevision != p.OpsRevision {
		t.Fatal("基线对比缺少绑定或带入告警状态")
	}
	var manifest release.Manifest
	call(t, dev, "POST", "/releases/preview", in, 200, &manifest)
	if manifest.Changed != 9 || len(manifest.Items) != 9 || manifest.TargetOpsRevision != dst.OpsRevision {
		t.Fatalf("应包含一个关联调度和一个基线，变更 %d 项", manifest.Changed)
	}
	var ticket release.Ticket
	call(t, dev, "POST", "/releases", in, 200, &ticket)
	addr := "/releases/" + ticket.ID
	change(dev, p, "09:00", "09:05", 423)
	change(dev, p, "dev-alert", "dev-ack", 200)
	note := map[string]string{}
	call(t, pre, "POST", addr+"/approve", note, 200, nil)
	call(t, pre, "POST", addr+"/deploy", note, 200, nil)
	first := read(pre)
	for _, value := range []string{"sch_day", "bl1", "warning", "09:00", "Asia/Shanghai", "林晓"} {
		if !bytes.Contains(first.Ops, []byte(value)) {
			t.Fatalf("发布丢失配置 %q", value)
		}
	}
	for _, value := range []string{"bl2", "dev-alert", "dev-ack", "updatedAt"} {
		if bytes.Contains(first.Ops, []byte(value)) {
			t.Fatalf("不应带入 %q", value)
		}
	}
	if first.OpsRevision != dst.OpsRevision+1 || !domain.SameJSON(domain.Assets(first.Workspace)["flow_day"], domain.Assets(p.Workspace)["flow_day"]) {
		t.Fatal("运维版本或工作流参数不一致")
	}
	preUser := signed(h, "pre", "lin", "developer")
	runForRelease(t, s, pre, first, "flow_day")
	end := read(prod)
	next := release.Selection{Source: "pre", Target: "prod", Revision: first.Revision, TargetRevision: &end.Revision, OpsRevision: &first.OpsRevision, TargetOpsRevision: &end.OpsRevision, Flows: in.Flows, Reason: "复核结果"}
	call(t, preUser, "POST", "/releases", next, 200, &ticket)
	addr = "/releases/" + ticket.ID
	change(pre, first, "09:00", "09:05", 423)
	call(t, prod, "POST", addr+"/approve", note, 200, nil)
	call(t, prod, "POST", addr+"/deploy", note, 200, nil)
	if !domain.SameJSON(read(prod).Ops, first.Ops) {
		t.Fatal("预发到生产的配置不一致")
	}

	// 开发版本不变，只发保障时间。审批期间目标变更同一配置，旧包须阻断。
	p = read(dev)
	change(dev, p, "09:00", "09:15", 200)
	p = read(dev)
	dst = read(pre)
	call(t, dev, "POST", "/releases", in, 200, &ticket)
	if ticket.Changed != 1 {
		t.Fatal("仅修改基线也应可单独发布", ticket.Changed)
	}
	addr = "/releases/" + ticket.ID
	call(t, pre, "POST", addr+"/approve", note, 200, nil)
	change(pre, dst, "09:00", "08:50", 200)
	var detail releaseDetail
	call(t, pre, "GET", addr, nil, 200, &detail)
	if !strings.Contains(detail.Blocked, "日结保障") {
		t.Fatal("未明确指出冲突项", detail.Blocked)
	}
	call(t, pre, "POST", addr+"/deploy", note, 409, nil)
	if after := read(pre); after.Revision != dst.Revision || !bytes.Contains(after.Ops, []byte("08:50")) {
		t.Fatal("发布冲突后发生了部分写入")
	}
	call(t, dev, "POST", addr+"/withdraw", note, 200, nil)
	call(t, dev, "POST", "/releases/preview", in, 409, nil)
	dst = read(pre)
	call(t, dev, "POST", "/releases", in, 200, &ticket)
	addr = "/releases/" + ticket.ID
	call(t, pre, "POST", addr+"/approve", note, 200, nil)
	call(t, pre, "POST", addr+"/deploy", note, 200, nil)
	after := read(pre)
	if !bytes.Contains(after.Ops, []byte("09:15")) || after.OpsRevision != dst.OpsRevision+1 || !domain.SameJSON(after.Workspace, first.Workspace) {
		t.Fatal("基线变更未单独生效")
	}
}
