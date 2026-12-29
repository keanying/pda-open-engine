/**
 * [INPUT]: 临时元数据库、受控执行器、Flink SQL 样例和两名开发者。
 * [OUTPUT]: 验证云操作互斥、持久化回执、待核对状态和只读边界。
 * [POS]: 走 PDG 的真实路由，隔离腾讯云网络。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"testing"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/repository"
)

type testStreams struct {
	fn func(execution.Flink, string, execution.Receipt) execution.Receipt
}

func (testStreams) Bound(id string) bool { return id == "dws_pos_realtime" }
func (f testStreams) Execute(_ context.Context, spec execution.Flink, act string, old execution.Receipt) (execution.Receipt, error) {
	return f.fn(spec, act, old), nil
}

func TestOceanusLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "dev", "prod")
	owner := signed(h, "dev", "甲", "developer")
	viewer := signed(h, "dev", "乙", "viewer")
	other := signed(h, "dev", "乙", "developer")
	const k = "dws_pos_realtime"
	const endpoint = "/workspace/retail-mini/streams/" + k
	var p domain.Project
	call(t, owner, "GET", "/workspace", nil, 200, &p)
	body := func(action string) any { return map[string]any{"action": action, "revision": p.Revision} }
	var res struct {
		Enabled, Checked bool
		Last             repository.StreamRecord
	}
	call(t, owner, "POST", endpoint, body("check"), 200, &res)
	if !res.Checked || res.Enabled {
		t.Fatal("未启用云端时仅供本地校验")
	}
	call(t, owner, "POST", endpoint, body("start"), 403, nil)
	call(t, viewer, "POST", endpoint, body("check"), 403, nil)
	call(t, owner, "POST", endpoint, map[string]string{"action": "start"}, 409, nil)
	lock(t, owner, k, "acquire", "first-owner", "", 200)
	call(t, other, "POST", endpoint, body("start"), 423, nil)

	calls := 0
	s.oceanus = testStreams{func(f execution.Flink, action string, prior execution.Receipt) execution.Receipt {
		calls++
		if action != "start" || f.Task != k || f.SQL == "" || prior.Job != "" {
			t.Fatalf("下发内容无效 %s %v", action, f)
		}
		// 调用期间另一请求不能重复下发，且不能持有元数据库事务阻塞其他请求。
		call(t, owner, "POST", endpoint, body("start"), 409, nil)
		return execution.Receipt{Job: "job-local", Version: 7, Request: "offline", State: "starting"}
	}}
	call(t, owner, "POST", endpoint, body("start"), 200, &res)
	if res.Last.State != "starting" || calls != 1 {
		t.Fatal("启动操作重复或状态不正确")
	}
	call(t, owner, "POST", endpoint, body("start"), 409, nil)

	replica, next := sharedService(t, dir, "dev", "prod")
	call(t, next, "GET", endpoint, nil, 200, &res)
	if res.Last.Revision != p.Revision || res.Last.Version != 7 || res.Last.Request != "offline" {
		t.Fatal("回执未持久化")
	}
	step := "running"
	replica.oceanus = testStreams{func(f execution.Flink, action string, prior execution.Receipt) execution.Receipt {
		if prior.Version != 7 || prior.Job != "job-local" {
			t.Fatal("下发版本发生漂移")
		}
		prior.State = step
		prior.Published = 7
		return prior
	}}
	next = signed(next, "dev", "甲", "developer")
	for _, op := range []struct{ action, state string }{
		{"status", "running"}, {"pause", "pausing"}, {"status", "paused"}, {"resume", "starting"},
		{"status", "running"}, {"stop", "stopping"}, {"status", "stopped"},
	} {
		step = op.state
		call(t, next, "POST", endpoint, body(op.action), 200, &res)
		if res.Last.State != op.state || res.Last.Action != op.action {
			t.Fatalf("回执状态未更新 %+v", res.Last)
		}
	}
	var n int
	if err := s.DB.QueryRow("SELECT COUNT(*) FROM audit WHERE subject=? AND action='oceanus.start'", k).Scan(&n); err != nil || n != 2 {
		t.Fatal("启动应仅产生一对下发和回执事件", n, err)
	}
}
