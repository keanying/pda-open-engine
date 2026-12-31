/**
 * [INPUT]: 真实环境库中的两次同时登记、同一版本的刷新请求及离线来源。
 * [OUTPUT]: 验证目录序号、版本所有权和刷新互斥。复核环境路径隔离。
 * [POS]: SQLite 与 MySQL 共用写入和领取用例。只在临时目录构造同一文件的两个路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/auth"
)

// 两个窗口基于同一目录改不同编码。各自修改都合法，同时接受会形成循环引用。
func checkSimultaneousEdits(t *testing.T, s store, owner string, first int64) {
	t.Helper()
	ctx := context.Background()
	def := func(left, right string) Definition {
		return Definition{Code: left, Formula: &Formula{Left: right, Op: "+", Right: "goal"}}
	}
	two := []Definition{def("paid", "refund"), def("refund", "paid")}
	checkOneWinner(t, func(i int) error {
		d := two[i]
		_, err := s.appendPlan(ctx, "metric", d.Code, owner, 1, d, false, &first)
		return err
	})
	var loser Definition
	for _, d := range two {
		saved, err := s.latest(ctx, "metric", d.Code)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Revision == 1 {
			loser = d
		}
	}
	if loser.Code == "" {
		t.Fatal("交叉引用不应同时写入")
	}
	next := first + 1
	// 不允许其他维护人覆盖原定义。原作者修订时序号仍可正常推进。
	_, initial := geography()
	original := initial.Definitions[loser.Code]
	if _, err := s.appendPlan(ctx, "metric", loser.Code, "other", 1, original, false, &next); !errors.Is(err, denied) {
		t.Fatal("未拒绝他人覆盖", err)
	}
	a, err := s.appendPlan(ctx, "metric", loser.Code, owner, 1, original, false, &next)
	if err != nil || a.Revision != 2 {
		t.Fatal("目录无法继续登记", a, err)
	}
	// 手工执行和调度同时发现任务未领取，只允许一个进入计算。
	job, err := s.save(ctx, "job", "simultaneous", owner, 0, Publication{Name: "同一时刻", Mode: "precomputed"}, false)
	if err != nil {
		t.Fatal(err)
	}
	claim := func(state refreshState, now int64) {
		checkOneWinner(t, func(i int) error { return s.claim(ctx, job, state, now+int64(i)) })
	}
	claim(refreshState{}, 1000)
	running, err := s.state(ctx, job)
	if err != nil || running.State != "running" {
		t.Fatal(running, err)
	}
	if err = s.claim(ctx, job, running, running.Claim+119999); !errors.Is(err, conflict) {
		t.Fatal("运行中的计算被重复领取", err)
	}
	claim(running, running.Claim+120000)
	if err = s.claim(ctx, job, running, running.Claim+180000); !errors.Is(err, conflict) {
		t.Fatal("过期状态覆盖新一次领取", err)
	}
}

func checkOneWinner(t *testing.T, run func(int) error) {
	t.Helper()
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := range 2 {
		go func() { <-start; results <- run(i) }()
	}
	close(start)
	a, b := <-results, <-results
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, conflict) {
		t.Fatalf("预期一次成功一次版本冲突，收到 %v 与 %v", a, b)
	}
}

func TestConcurrentMetricEditors(t *testing.T) {
	h := newHierarchyFixture(t)
	checkSimultaneousEdits(t, h.runtime["dev"].store, "alice", int64(len(h.plan.Definitions)+1))
	// 新版本可读取。若改为引用下游的净支付，登记应被拒绝。
	for _, code := range []string{"paid", "refund"} {
		latest, err := h.runtime["dev"].latest(context.Background(), "metric", code)
		if err != nil || latest.Revision != 2 {
			t.Fatal(latest, err)
		}
	}
	for _, code := range []string{"paid", "refund"} {
		bad := Definition{Code: code, Formula: &Formula{Left: "net", Op: "+", Right: "goal"}}
		h.post("pdt/metrics", row{"revision": 2, "definition": bad}, 422)
	}
	h.post("pdq/metrics/query", row{"query": Query{Metrics: []string{"net"}}}, 200)
}

func TestRejectAliasedWarehouseFiles(t *testing.T) {
	base := t.TempDir()
	cfg := auth.Config{Mode: "demo", Stages: []string{"dev", "pre"}, Users: []auth.Account{{ID: "admin", Name: "管理员", Roles: []string{"superadmin"}}}}
	id, err := auth.Open(base, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	defer id.Close()
	dev, pre := filepath.Join(base, "dev.db"), filepath.Join(base, "pre.db")
	if err = os.WriteFile(dev, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Link(dev, pre); err != nil {
		t.Skipf("当前临时文件系统不支持硬链接：%v", err)
	}
	rt, err := Open(base, map[string]Source{"dev": {File: dev}, "pre": {File: pre}}, cfg, id, nil)
	if rt != nil {
		rt.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "独立数据文件") {
		t.Fatalf("不同路径实际指向同一文件，应拒绝绑定，收到 %v", err)
	}
	another := filepath.Join(base, "other.db")
	if err = os.WriteFile(another, nil, 0600); err != nil {
		t.Fatal(err)
	}
	rt, err = Open(base, map[string]Source{"dev": {File: dev}, "pre": {File: another}}, cfg, id, nil)
	if err != nil {
		t.Fatal("两个独立文件应可正常绑定", err)
	}
	rt.Close()
}
