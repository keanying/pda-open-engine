/**
 * [INPUT]: 同时启用的开发和生产环境、临时离线库、隔离会话、真实配置与工作区路由。
 * [OUTPUT]: 验证管理员边界、并发版本、开关持久化、审计隔离和新旧任务行为。
 * [POS]: 从 PDS 配置跨到 PDG 提交与试运行。所有执行使用本地校验。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"encoding/json"
	"strings"
	"testing"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

const policyPath = "/task-policy"

func updatePolicy(revision int, types, engines []string) map[string]any {
	return map[string]any{"revision": revision, "taskTypes": types, "sqlEngines": engines}
}

func TestTaskPolicyAccessAndPersistence(t *testing.T) {
	dir := t.TempDir()
	initial := domain.DefaultTaskPolicy()
	config := updatePolicy(0, []string{"sql", "python"}, []string{"flink"})
	t.Run("保存与冲突", func(t *testing.T) {
		_, h := sharedService(t, dir, "dev", "prod")
		_, second := sharedService(t, dir, "dev", "prod")
		admin := signed(h, "dev", "admin", "superadmin")
		call(t, signed(h, "pre", "admin", "superadmin"), "GET", policyPath, nil, 404, nil)
		var first repository.PolicyVersion
		call(t, h, "GET", policyPath, nil, 200, &first)
		if first.Revision != 0 || first.Changes(initial) != "" || len(first.TaskTypes) != 5 || len(first.SQLEngines) != 7 {
			t.Fatalf("默认值 %v", first)
		}
		for _, role := range []string{"developer", "reviewer", "publisher", "viewer", "ops", "admin"} {
			call(t, signed(h, "dev", "other", role), "PUT", policyPath, config, 403, nil)
		}
		call(t, signed(h, "dev", "", "admin"), "GET", policyPath, nil, 401, nil)
		call(t, admin, "POST", policyPath, config, 405, nil)
		call(t, admin, "PUT", policyPath, map[string]any{"unexpected": 1}, 400, nil)
		for _, bad := range []any{
			map[string]any{"taskTypes": []string{}, "sqlEngines": []string{}},
			updatePolicy(-1, []string{}, []string{}),
			updatePolicy(0, nil, []string{}), updatePolicy(0, []string{}, nil),
			updatePolicy(0, []string{"python", "python"}, []string{}),
			updatePolicy(0, []string{"invalid"}, []string{}),
			updatePolicy(0, []string{"sql"}, []string{"spark", "spark"}),
			updatePolicy(0, []string{"sql"}, []string{"other"}),
		} {
			call(t, admin, "PUT", policyPath, bad, 422, nil)
		}
		var written repository.PolicyVersion
		call(t, admin, "PUT", policyPath, config, 200, &written)
		if written.Revision != 1 || written.UpdatedBy != "admin" || written.UpdatedAt == 0 {
			t.Fatal(written)
		}
		call(t, signed(second, "prod", "other", "superadmin"), "PUT", policyPath, config, 409, nil)
		call(t, admin, "PUT", policyPath, updatePolicy(1, []string{"python", "sql"}, []string{"flink"}), 200, &written)
		if written.Revision != 1 {
			t.Fatal("相同集合重复保存产生新版本")
		}
	})
	_, h := sharedService(t, dir, "dev", "prod")
	var after repository.PolicyVersion
	call(t, signed(h, "prod", "viewer", "viewer"), "GET", policyPath, nil, 200, &after)
	if after.Revision != 1 || after.UpdatedBy != "" || len(after.SQLEngines) != 1 || after.SQLEngines[0] != "flink" {
		t.Fatal("跨环境重启读取失败", after)
	}
	admin := signed(h, "dev", "admin", "superadmin")
	var log repository.AuditPage
	call(t, admin, "GET", "/audit?action=taskPolicy.update", nil, 200, &log)
	if len(log.Entries) != 1 || log.Entries[0].Stage != "global" || log.Entries[0].Actor != "admin" || !strings.Contains(log.Entries[0].Detail, "停用引擎 spark") {
		t.Fatal(log)
	}
	call(t, admin, "PUT", policyPath, updatePolicy(1, []string{}, []string{}), 200, nil)
	var disabled repository.PolicyVersion
	call(t, h, "GET", policyPath, nil, 200, &disabled)
	if disabled.TaskTypes == nil || disabled.SQLEngines == nil || len(disabled.TaskTypes)+len(disabled.SQLEngines) != 0 {
		t.Fatal("全部关闭后错误回退到默认值", disabled)
	}
}

func TestTaskPolicyAuditRollbackAndVisibility(t *testing.T) {
	s, h := sharedService(t, t.TempDir())
	admin := signed(h, "dev", "admin", "superadmin")
	if _, err := s.DB.Exec("CREATE TRIGGER reject_audit BEFORE INSERT ON audit BEGIN SELECT RAISE(ABORT,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	call(t, admin, "PUT", policyPath, updatePolicy(0, []string{}, []string{}), 503, nil)
	var p repository.PolicyVersion
	call(t, h, "GET", policyPath, nil, 200, &p)
	if p.Revision != 0 {
		t.Fatal("审计失败后配置仍然生效")
	}
	if _, err := s.DB.Exec("DROP TRIGGER reject_audit"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 51; i++ {
		if _, err := s.DB.Exec("INSERT INTO audit(at,actor,stage,subject,action,detail) VALUES(1,'dev','dev','task','oceanus.start','secret')"); err != nil {
			t.Fatal(err)
		}
	}
	lock(t, signed(h, "dev", "other", "developer"), "ready", "acquire", "browser-one", "", 200)
	var first, second, other repository.AuditPage
	call(t, h, "GET", "/audit", nil, 200, &first)
	if len(first.Entries) != 50 || first.Next == "" {
		t.Fatal("审计分页数量不对", len(first.Entries))
	}
	for _, row := range first.Entries {
		if row.Actor != "dev" || row.Detail != "" {
			t.Fatal("审计范围或云端明细泄漏")
		}
	}
	call(t, h, "GET", "/audit?before="+first.Next, nil, 200, &second)
	if len(second.Entries) != 1 || second.Next != "" || second.Entries[0].ID == first.Next {
		t.Fatal("审计游标重复或丢行", second)
	}
	call(t, h, "GET", "/audit?actor=other", nil, 403, nil)
	call(t, h, "GET", "/audit?before=bad", nil, 400, nil)
	call(t, admin, "GET", "/audit?actor=other&action=acquire", nil, 200, &other)
	if len(other.Entries) != 1 || other.Entries[0].Subject != "ready" {
		t.Fatal("未按账号与动作过滤", other)
	}
}

func TestTaskPolicyCreationAndExistingWork(t *testing.T) {
	s, h := sharedService(t, t.TempDir())
	admin := signed(h, "dev", "admin", "superadmin")
	call(t, admin, "PUT", policyPath, updatePolicy(0, []string{"sql", "flink_jar"}, []string{"flink"}), 200, nil)
	var p domain.Project
	call(t, h, "GET", "/workspace", nil, 200, &p)
	lease := lock(t, h, "new", "acquire", "browser-one", "", 200)
	in := request{Revision: p.Revision, Locks: map[string]string{"new": lease.Token}}
	previous := p.Workspace
	var doc domain.Document
	if err := json.Unmarshal(p.Workspace, &doc); err != nil {
		t.Fatal(err)
	}
	addition := func(kind, engine, mode string) json.RawMessage {
		task, _ := json.Marshal(map[string]string{"id": "new", "folderId": "root", "name": "新任务", "type": kind, "engine": engine, "mode": mode, "code": "select 1"})
		copied := doc
		copied.Tasks = append(doc.Tasks, task)
		data, _ := json.Marshal(copied)
		return data
	}
	for _, tc := range [][3]string{{"shell", "bash", "batch"}, {"sql", "spark", "batch"}, {"sql", "fake", "batch"}, {"sql", "", "batch"}, {"sql", "flink", "batch"}, {"flink_jar", "flink", "batch"}, {"flink_jar", "spark", "streaming"}} {
		in.Data = addition(tc[0], tc[1], tc[2])
		call(t, h, "PUT", writePath, in, 422, nil)
	}
	in.Data = addition("sql", "spark", "batch")
	call(t, h, "POST", runsPath, scheduler.Request{Target: "new", Revision: p.Revision, Draft: in.Data}, 422, nil)
	// 复用原标识也不能在试运行里替换已有任务的引擎。
	changed := rewrite(t, previous, "ready", "engine", "spark")
	call(t, h, "POST", runsPath, scheduler.Request{Target: "ready", Revision: p.Revision, Draft: changed}, 422, nil)
	// 当前任务未修改。无关草稿被停用不影响选中的已提交任务。
	call(t, h, "POST", runsPath, scheduler.Request{Target: "ready", Revision: p.Revision, Draft: in.Data}, 202, nil)
	s.runner.Wait()
	in.Data = addition("sql", "flink", "streaming")
	call(t, h, "PUT", writePath, in, 200, &p)
	call(t, admin, "PUT", policyPath, updatePolicy(1, []string{}, []string{}), 200, nil)
	in.Revision = p.Revision
	in.Data = rewrite(t, in.Data, "new", "code", "select 2")
	call(t, h, "PUT", writePath, in, 200, &p)
	call(t, h, "POST", runsPath, scheduler.Request{Target: "flow_day", Revision: p.Revision}, 202, nil)
	s.runner.Wait()
	// 启用 Flink JAR 时不依赖 SQL 引擎开关。
	call(t, admin, "PUT", policyPath, updatePolicy(2, []string{"flink_jar"}, []string{}), 200, nil)
	var v repository.PolicyVersion
	call(t, h, "GET", policyPath, nil, 200, &v)
	if err := v.CheckTasks(previous, []domain.Task{{ID: "new", Name: "包", Type: "flink_jar", Engine: "flink", Mode: "streaming"}}); err != nil {
		t.Fatal(err)
	}
}
