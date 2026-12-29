/**
 * [INPUT]: 串行和并行的空任务、空工作流、调度参数和临时调度器。
 * [OUTPUT]: 核对跳过范围、草稿参数、上游失败传播、真实错误和零执行记录。
 * [POS]: 使用本地运行计划验证依赖闭合。DLC 只校验计划，不访问云端。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

const emptyChain = `{
 "folders":[{"id":"root","name":"目录"}],
 "tasks":[
 {"id":"a","name":"上游","folderId":"root","type":"sql","engine":"sql","code":"SELECT 1"},
 {"id":"b","name":"下游","folderId":"root","type":"sql","engine":"sql","code":"SELECT 2"},
 {"id":"q","name":"SQL","folderId":"root","type":"sql","code":"  # 文件头\n-- 备注\n/* 说明 */ "},
 {"id":"p","name":"脚本","folderId":"root","type":"python","code":" # comments only"},
 {"id":"s","name":"检查","folderId":"root","type":"shell","code":"#!/bin/bash\n"},
 {"id":"j","name":"程序包","folderId":"root","type":"spark_jar","jar":{}}],
 "flows":[
 {"id":"main","folderId":"root","name":"总调度","nodes":[{"taskId":"b"},{"taskId":"p"},{"flowId":"child"},{"taskId":"a"},{"taskId":"q"},{"taskId":"s"},{"taskId":"j"}],
 "edges":[["a","q"],["a","s"],["q","child"],["s","child"],["child","p"],["p","j"],["j","b"]],"groups":[]},
 {"id":"child","folderId":"root","name":"工作流","nodes":[{"flowId":"blank"}],"edges":[],"groups":[]},
 {"id":"blank","folderId":"root","name":"空流程","nodes":[],"edges":[],"groups":[]}]}`

func TestEmptyBypass(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	p := domain.Project{Workspace: json.RawMessage(emptyChain)}
	p.ID = "preview"
	req := Request{Target: "main"}
	build := func(ids ...string) *plan {
		t.Helper()
		req.Selection = ids
		plan, err := r.Build(p, req, domain.Schedule{}, time.Now(), false)
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	full := build()
	if len(full.Order) != 2 || len(full.Ignored) != 5 || full.Partial || len(full.steps) != 2 || !slices.Equal(full.Nodes["b"].Parents, []string{"a"}) {
		t.Fatalf("空链没有正确折叠 %+v", full.Instance)
	}
	if !slices.Equal(build("a", "q", "child", "p", "j", "b").Nodes["b"].Parents, []string{"a"}) {
		t.Fatal("选区内依赖断开")
	}
	if len(build("a", "q", "b").Nodes["b"].Parents) != 0 {
		t.Fatal("不应越过未选中的工作流补连线")
	}
	if v := build("child"); v.Status != "skipped" || len(v.Nodes) != 0 || v.Ignored["blank"] == "" {
		t.Fatal("空子工作流没有跳过")
	}
	for _, id := range []string{"p", "s", "j", "q", "blank", "child"} {
		req.Target = id
		if v := build(); v.Status != "skipped" || len(v.steps) != 0 || v.Partial || v.End == 0 {
			t.Fatalf("空目标 %s 产生了派发任务", id)
		}
	}
	r.Cloud = &execution.DLC{}
	req.Target = "main"
	if v := build(); len(v.steps) != 2 || !v.steps["a"].readonly {
		t.Fatal("不应下发空脚本或空程序包")
	}
}

func TestEmptyStillWaitsForParents(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	var doc struct {
		Folders []domain.Folder
		Tasks   []domain.Task
		Flows   []domain.Graph
	}
	if err := json.Unmarshal([]byte(emptyChain), &doc); err != nil {
		t.Fatal(err)
	}
	doc.Tasks[0].Code = "SELECT '"
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.Project{Workspace: raw}
	p.ID = "preview"
	id, err := r.Launch(p, Request{Target: "main"}, domain.Schedule{}, time.Now(), true)
	if err != nil {
		t.Fatal(err)
	}
	r.Wait()
	list, err := r.List(p.ID, id)
	if err != nil || len(list) != 1 {
		t.Fatal(err)
	}
	v := list[0]
	if v.Status != "failed" || v.Nodes["a"].Status != "failed" || v.Nodes["b"].Status != "skipped" || v.Nodes["b"].Start != 0 || len(v.Ignored) != 5 {
		t.Fatalf("不应绕过失败的上游 %+v", v)
	}
}

func TestEmptyDraftParameters(t *testing.T) {
	r := openTestRunner(t, t.TempDir())
	p := domain.Project{Workspace: json.RawMessage(emptyChain)}
	p.ID = "preview"
	for _, id := range []string{"q", "blank", "a"} {
		marker := `"id":"` + id + `"`
		data := []byte(strings.Replace(emptyChain, marker, marker+`,"parameters":[{"name":""}]`, 1))
		if _, err := domain.Validate(data); err == nil {
			t.Fatalf("%s 的空参数名不能提交", id)
		}
		req := Request{Target: "main", Draft: data}
		v, err := r.Build(p, req, domain.Schedule{}, time.Now(), false)
		if id == "a" {
			if err == nil {
				t.Fatal("有效任务仍须检查参数名")
			}
		} else if err != nil || len(v.Order) != 2 || v.Ignored[id] == "" {
			t.Fatalf("%s 的未填参数阻塞了空节点 %v", id, err)
		}
	}
}

func TestOnlyUnconfiguredIsEmpty(t *testing.T) {
	if (domain.Task{Type: "sql", Code: "# 文件头\n; /* 注释 */ ;"}).EmptyReason() == "" {
		t.Fatal("单独的语句结束符不构成 SQL 正文")
	}
	for _, sql := range []string{"SELECT '--'", "/* unfinished", "/*! SELECT 1 */", "SELECT '", "#{param}", "-- x\nWITH demo AS (SELECT 1) SELECT * FROM demo"} {
		if (domain.Task{Type: "sql", Code: sql}).EmptyReason() != "" {
			t.Fatalf("错误跳过 %q", sql)
		}
	}
	jar := domain.Task{Type: "spark_jar"}
	jar.Jar.MainClass = "test.Job"
	if jar.EmptyReason() != "" || prepare(jar, execution.Variables{}, nil).issue == nil {
		t.Fatal("必须校验未填完的 JAR")
	}
}
