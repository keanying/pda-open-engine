/**
 * [INPUT]: 角色样本、隔离的 SQLite 授权库、会话中间件与查询摘要。
 * [OUTPUT]: 核对自审拦截、动作与终态、环境隔离、游标稳定性、导出失效和审计失败回滚。
 * [POS]: 通过真实申请接口验证授权与审计一致。仅在本测试库模拟写入失败。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const auditPath = "pdq/session/data-audit"

type eventPage struct {
	Entries []dataEvent `json:"entries"`
	Next    string      `json:"next"`
}

func auditPage(t *testing.T, s *Identity, viewer *http.Cookie, stage, filters string) eventPage {
	t.Helper()
	w := authRequest(t, s, "GET", auditPath+filters, "", viewer, map[string]string{stageHeader: stage}, 200)
	var page eventPage
	if w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &page) != nil || page.Entries == nil {
		t.Fatal("审计响应缺少禁止缓存标志或列表")
	}
	for _, secret := range []string{"区域核对", "请说明范围", "SH001", "store_id", "SELECT", "PRIVATE_VALUE", "private_alias"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatalf("审计不应包含 %s", secret)
		}
	}
	return page
}

func TestDataAuditScopeAndActions(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin, super := loginRole(t, s, "admin"), loginRole(t, s, "superadmin")
	for _, role := range []string{"ordinary", "developer", "business", "product", "analyst", "ops"} {
		authRequest(t, s, "GET", auditPath, "", loginRole(t, s, role), nil, 403)
	}
	authRequest(t, s, "POST", auditPath, "{}", admin, nil, 405)
	for _, q := range []string{"?action=grant", "?key=a%20b", "?before=-1", "?before=NaN", "?before="} {
		authRequest(t, s, "GET", auditPath+q, "", admin, nil, 400)
	}
	first := queueOne(t, s, admin, modelBody)
	path := requestPath + "/" + first.ID
	authRequest(t, s, "POST", path+"/approve", "{}", admin, nil, 403)
	authRequest(t, s, "POST", path+"/reject", "{}", super, nil, 422)
	authRequest(t, s, "POST", path+"/reject", `{"comment":"请说明范围"}`, super, nil, 200)
	second := queueOne(t, s, admin, modelBody)
	authRequest(t, s, "POST", requestPath+"/"+second.ID+"/withdraw", "{}", admin, nil, 200)

	rows := auditPage(t, s, admin, "dev", "?key="+first.ID).Entries
	if len(rows) != 3 || rows[2].Action != "submit" || rows[1].Result != "denied" || rows[1].Action != "approve" ||
		rows[0].Action != "reject" || rows[0].Actor != "superadmin" || rows[0].Account != "admin" || rows[0].Object != "dim_store" {
		t.Fatal("申请、拒绝自审和驳回记录不完整", rows)
	}
	if got := auditPage(t, s, super, "dev", "?key=admin&action=withdraw").Entries; len(got) != 1 || got[0].RequestID != second.ID {
		t.Fatal("按申请人查撤回", got)
	}
	if got := auditPage(t, s, admin, "dev", "?key=superadmin").Entries; len(got) != 1 || got[0].Actor != "superadmin" {
		t.Fatal("按操作人查驳回", got)
	}
	if got := auditPage(t, s, super, "pre", "").Entries; len(got) != 0 {
		t.Fatal("跨环境泄漏", got)
	}
}

func TestQueryAuditBindingAndCursor(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin, user := loginRole(t, s, "admin"), loginRole(t, s, "analyst")
	var record func(QuerySummary) error
	r := httptest.NewRequest("POST", "/api/pdq/queries", nil)
	r.AddCookie(user)
	r.Header.Set(stageHeader, "pre")
	r.Header.Set("X-PDA-User", "admin")
	s.Wrap("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record = BindQueryAudit(r)
	})).ServeHTTP(httptest.NewRecorder(), r)
	if record == nil {
		t.Fatal("未绑定当前环境和账号")
	}
	// 请求返回后仍须写入提交环境。翻页之间插入新记录，第二页不得重叠。
	push := func(n int) {
		if err := record(QuerySummary{ID: fmt.Sprintf("job%02d", n), Mode: "starrocks", Status: "success", Models: []string{"dim_store"}, Rows: 2, Fields: 1, MS: 8}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 32; i++ {
		push(i)
	}
	a := auditPage(t, s, admin, "pre", "?key=analyst&action=query")
	if len(a.Entries) != 30 || a.Next == "" || a.Entries[0].Actor != "analyst" || a.Entries[29].QueryID != "job03" {
		t.Fatal("第一页不符", a)
	}
	push(33)
	b := auditPage(t, s, admin, "pre", "?key=analyst&action=query&before="+a.Next)
	if len(b.Entries) != 2 || b.Next != "" || b.Entries[0].QueryID != "job02" || b.Entries[1].QueryID != "job01" {
		t.Fatal("翻页遗漏或重复", b)
	}
	if got := auditPage(t, s, admin, "dev", "").Entries; len(got) > 0 {
		t.Fatal("写入错误环境", got)
	}
}

func TestDataAuditFailureRollsBack(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin, user := loginRole(t, s, "admin"), loginRole(t, s, "analyst")
	a := queueOne(t, s, user, modelBody)
	if _, err := s.db.Exec(`CREATE TRIGGER main.fail_audit BEFORE INSERT ON src_opr_pds_audit_f BEGIN SELECT RAISE(ABORT, 'test'); END`); err != nil {
		t.Fatal(err)
	}
	authRequest(t, s, "POST", requestPath, tagBody, user, nil, 503)
	authRequest(t, s, "POST", requestPath+"/"+a.ID+"/approve", "{}", admin, nil, 503)
	if rows := requestRows(t, s, user, "mine"); len(rows) != 1 || rows[0].State != "pending" {
		t.Fatal("审计失败，不应新增单据或授权", rows)
	}
	if current, err := s.liveAccount(t.Context(), "analyst"); err != nil || current.Data.Model("dim_store") {
		t.Fatal("审计失败仍能查看数据", err)
	}
}

func TestRevocationClearsPendingAndApprovedExports(t *testing.T) {
	s := openRoles(t, t.TempDir())
	admin, user := loginRole(t, s, "admin"), loginRole(t, s, "analyst")
	authRequest(t, s, "PUT", "pdg/session/accounts/analyst", `{"revision":0,"roles":["analyst"],"modules":["PDQ"],"features":["query"],"data":{"export":true}}`, admin, nil, 200)
	approve := func(id string) { authRequest(t, s, "POST", requestPath+"/"+id+"/approve", "{}", admin, nil, 200) }
	grant := queueOne(t, s, user, modelBody)
	approve(grant.ID)
	current, err := s.liveAccount(t.Context(), "analyst")
	if err != nil {
		t.Fatal(err)
	}
	if current.Expires == 0 {
		t.Fatal("临时授权没有到期时间")
	}
	current.Expires -= dayMillis
	export := func(id string) string {
		row, err := s.submitRequest(t.Context(), current, application{RequestInput: RequestInput{Kind: "export", Asset: id, Fields: []string{"private_alias"}}, Total: 1, Format: "CSV", SnapshotScope: current.Scope}, []byte(`{"rows":[["PRIVATE_VALUE"]]}`))
		if err != nil {
			t.Fatal(err)
		}
		if row.Until != current.Expires {
			t.Fatal("导出不能超过临时授权有效期", row.Until)
		}
		return row.ID
	}
	approved, pending := export("q1"), export("q2")
	approve(approved)
	file := requestPath + "/" + approved + "/download"
	authRequest(t, s, "GET", file, "", user, nil, 200)
	authRequest(t, s, "POST", requestPath+"/"+grant.ID+"/revoke", `{"comment":"结束"}`, admin, nil, 200)
	authRequest(t, s, "GET", file, "", user, nil, 403)
	approve(queueOne(t, s, user, modelBody).ID)
	authRequest(t, s, "GET", file, "", user, nil, 403)
	authRequest(t, s, "POST", requestPath+"/"+pending+"/approve", "{}", admin, nil, 409)
	var n int
	if err := s.policyDB.QueryRowContext(t.Context(), s.accountSQL("SELECT COUNT(*)"+requestWhere+"AND request_type='export' AND (export_body IS NOT NULL OR claim_key IS NOT NULL)"), s.config.Mode).Scan(&n); err != nil || n != 0 {
		t.Fatal("旧导出未清除", n, err)
	}
	if rows := auditPage(t, s, admin, "dev", "?key=q1&action=download").Entries; len(rows) != 3 || rows[0].Result != "denied" || rows[2].Result != "success" {
		t.Fatal("下载结果不符", rows)
	}
}
