/**
 * [INPUT]: 已登录开发者、独立服务与任务引用、PDS 授权变更和真实调用密钥。
 * [OUTPUT]: 对照预览与 GET、POST 响应。验证账号、订阅、版本、行范围以及访问审计。
 * [POS]: 隔离浏览器会话与服务端身份。预览禁止传入模型、SQL 或查询计划。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

const previewRoute = "pdd/metrics/preview"

func (h *hierarchyFixture) previewService(method string, revision int, body row, expected int) row {
	h.t.Helper()
	if body["apiId"] == nil {
		body["apiId"] = "region_view"
	}
	resp := h.post(previewRoute, row{"revision": revision, "method": method, "request": body}, 200)
	var result row
	raw, _ := resp["json"].(string)
	if json.Unmarshal([]byte(raw), &result) != nil || resp["traceId"] == nil || result["traceId"] != resp["traceId"] ||
		resp["code"] != float64(expected) || result["code"] != resp["code"] || result["msg"] != resp["msg"] {
		h.t.Fatalf("预览业务码或响应不符，期望 %d，收到 %v", expected, resp)
	}
	if expected != 0 && len(result["data"].([]any)) != 0 {
		h.t.Fatal("被拒绝的预览返回了数据")
	}
	return result
}

func TestPublishedPreviewUsesCurrentSubscription(t *testing.T) {
	h := newHierarchyFixture(t)
	service := row{"apiId": "region_view", "name": "景区净支付", "method": "GET", "mode": "realtime",
		"query":      Query{Metrics: []string{"net"}, Group: []string{"scenic"}, Concepts: map[string]int64{"scenic": 1}},
		"parameters": []string{"scenic"}}
	h.post("pdd/metrics/publish", service, 200)
	filter := row{"params": row{"scenic": []string{"A", "B"}}}
	h.previewService("GET", 1, filter, 4031)
	h.subscribe(200)
	// 本人登录可以查看本次订阅。真实调用依旧必须单独验证密钥。
	h.call("GET", "pdd/invoke?apiId=region_view", "", 401)
	data := h.previewService("GET", 1, filter, 0)
	if data["total"] != float64(2) {
		t.Fatal(data)
	}
	h.previewService("GET", 1, row{"params": row{"scenic": []string{"不存在"}}}, 3001)
	h.previewService("GET", 1, row{"params": row{"poi": []string{"A"}}}, 4002)
	h.previewService("POST", 1, filter, 4005)
	h.post(previewRoute, row{"revision": 1, "method": "GET", "request": row{"apiId": "region_view", "query": h.plan.Query}}, 400)
	h.post(previewRoute, row{"revision": 0, "method": "GET", "request": filter}, 400)
	h.key = h.post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	login := h.cookie
	h.cookie = nil
	h.post(previewRoute, row{"revision": 1, "method": "GET", "request": filter}, 401)
	actual := h.call("GET", "pdd/invoke?apiId=region_view&params.scenic=A&params.scenic=B", "", 200)
	if !reflect.DeepEqual(data["data"], actual["data"]) || !reflect.DeepEqual(data["units"], actual["units"]) {
		t.Fatal(data, actual)
	}
	h.cookie = h.admin
	audit := h.call("GET", "pdd/metrics/history?action=service.preview&subject=region_view", "", 200)
	found := false
	for _, item := range audit["entries"].([]any) {
		e := item.(map[string]any)
		if e["traceId"] == data["traceId"] && e["actor"] == "alice" && e["revision"] == float64(1) {
			found = true
		}
	}
	raw, _ := json.Marshal(audit)
	if !found || strings.Contains(string(raw), h.key) || strings.Contains(string(raw), "不存在") {
		t.Fatal("审计无对应追踪号或记录了敏感内容")
	}
	h.post("pdd/metrics/subscription", row{"apiId": "region_view", "account": "alice", "revision": 1, "remove": true}, 200)
	h.cookie = login
	h.previewService("GET", 1, filter, 4031)
	service["revision"] = 1
	h.post("pdd/metrics/publish", service, 200)
	h.previewService("GET", 1, filter, 4091)
	h.previewService("GET", 2, filter, 4031)
	h.post("pdd/metrics/publish", row{"revision": 2, "apiId": "region_view", "disabled": true}, 200)
	h.previewService("GET", 2, filter, 4041)
}

func TestPreviewNeedsDevelopPermission(t *testing.T) {
	h := scheduledGeography(t)
	h.tick(time.Now(), true)
	h.cookie = h.admin
	h.call("PUT", "pdg/session/accounts/maintainer", `{"revision":0,"roles":["ops"],"modules":["PDD"],"data":{"allModels":true,"allTags":true}}`, 200)
	h.post("pdd/metrics/subscription", row{"apiId": "region_view", "account": "maintainer", "revision": 1}, 200)
	h.login("maintainer")
	h.key = h.post("pdd/metrics/key", row{"action": "rotate"}, 200)["key"].(string)
	// 订阅、数据范围和应用调用仍有效。运维没有编辑开发与试运行权限。
	h.invoke(row{}, 0)
	h.post(previewRoute, row{"revision": 1, "method": "POST", "request": row{"apiId": "region_view"}}, 403)
}

func TestPreviewBatchScopeAndPagination(t *testing.T) {
	h := scheduledGeography(t)
	h.tick(time.Now(), true)
	args := row{"level": "city", "path": row{"province": "贵州"}, "pageSize": 1}
	initial := h.previewService("POST", 1, args, 0)
	args["page"] = 2
	h.previewService("POST", 1, args, 4002)
	args["batch"] = initial["batch"]
	second := h.previewService("POST", 1, args, 0)
	actual := h.invoke(args, 0)
	if !reflect.DeepEqual(second["data"], actual["data"]) || !reflect.DeepEqual(second["hierarchy"], actual["hierarchy"]) || second["batch"] != actual["batch"] {
		t.Fatal(second, actual)
	}
	h.cookie = h.admin
	h.grant(1, `,"rows":{"returned":{"field":"scenic","values":["A"]}}`)
	h.login("alice")
	h.previewService("POST", 1, args, 4091)
	h.cookie = h.admin
	h.grant(2, `,"fields":{"returned":["scenic"]}`)
	h.login("alice")
	h.previewService("POST", 1, args, 4031)
}
