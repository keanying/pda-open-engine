/**
 * [INPUT]: 隔离的元数据库、历史 JSON、两个独立 HTTP 服务与不同登录会话。
 * [OUTPUT]: 验证迁移、抢锁、释放、只读边界、提交令牌、调度互斥与任务引擎固定。
 * [POS]: 通过实际服务路由回归并发访问，隔离线上工作区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	common "github.com/keanying/pda-open-engine/common-open-engine"
	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

func sharedService(t *testing.T, dir string, stages ...string) (*store, http.Handler) {
	t.Helper()
	var cfg execution.Config
	cfg.PDG.Environments = stages
	s := new(store)
	if err := s.configure(cfg); err != nil {
		t.Fatal(err)
	}
	if err := s.open(dir); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() { stop(); s.wait() })
	if err := s.start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.register(mux, nil)
	return s, mux
}

func signed(h http.Handler, stage, user string, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-PDA-Environment", stage)
		u := common.Principal{Account: common.Account{ID: user, Name: "用户" + user, Roles: roles}, Session: user + "-session"}
		h.ServeHTTP(w, common.WithPrincipal(r, u))
	})
}

const leasePath = "/workspace/retail-mini/locks"
const writePath = "/workspace/retail-mini/workspace"

func lock(t *testing.T, h http.Handler, k, act, client, token string, code int) lease {
	t.Helper()
	var out struct{ Locks map[string]lease }
	in := leaseRequest{Action: act, Client: client, IDs: []string{k}, Tokens: map[string]string{k: token}}
	if code == 200 {
		call(t, h, "POST", leasePath, in, code, &out)
	} else {
		call(t, h, "POST", leasePath, in, code, nil)
	}
	return out.Locks[k]
}

func rewrite(t *testing.T, raw json.RawMessage, key, field string, value any) json.RawMessage {
	t.Helper()
	var d document
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	for _, rows := range [][]json.RawMessage{d.Tasks, d.Flows, d.Folders} {
		for i, row := range rows {
			if describe(row).ID != key {
				continue
			}
			var obj map[string]any
			if err := json.Unmarshal(row, &obj); err != nil {
				t.Fatal(err)
			}
			obj[field] = value
			rows[i], _ = json.Marshal(obj)
			out, _ := json.Marshal(d)
			return out
		}
	}
	t.Fatalf("测试对象不存在 %s", key)
	return nil
}

func TestImportOnce(t *testing.T) {
	dir := t.TempDir()
	var seed struct{ Project project }
	if err := json.Unmarshal(example, &seed); err != nil {
		t.Fatal(err)
	}
	seed.Project.Revision = 42
	seed.Project.Workspace = rewrite(t, seed.Project.Workspace, "ready", "name", "迁移前")
	data, _ := json.Marshal([]project{seed.Project})
	old := filepath.Join(dir, "projects.json")
	if err := os.WriteFile(old, data, 0600); err != nil {
		t.Fatal(err)
	}
	s := new(store)
	if err := s.open(dir); err != nil {
		t.Fatal(err)
	}
	s.wait()
	if raw, err := os.ReadFile(old); err != nil || !bytes.Equal(raw, data) {
		t.Fatal("原数据被覆盖")
	}
	if err := os.WriteFile(old, []byte("不可读取"), 0600); err != nil {
		t.Fatal(err)
	}
	s, h := sharedService(t, dir, "dev", "prod")
	var p project
	call(t, h, "GET", "/workspace", nil, 200, &p)
	if p.Revision != 42 || describe(assets(p.Workspace)["ready"]).Name != "迁移前" {
		t.Fatal("迁移未保留版本和代码")
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM objects WHERE stage='dev' AND kind='task'").Scan(&count); err != nil || count != 6 {
		t.Fatal("任务索引未持久化", err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM versions WHERE stage='dev' AND revision=42").Scan(&count); err != nil || count != 1 {
		t.Fatal("版本未持久化", err)
	}
}

func TestLeaseFencing(t *testing.T) {
	dir := t.TempDir()
	s, h := sharedService(t, dir, "pre", "prod")
	_, h2 := sharedService(t, dir, "pre", "prod")
	a, b := signed(h, "pre", "甲", "developer"), signed(h2, "pre", "乙", "developer")
	viewer := signed(h, "pre", "访客", "viewer")
	const client = "first-tab"
	var p project
	call(t, a, "GET", "/workspace", nil, 200, &p)
	call(t, a, "GET", "/projects", nil, 404, nil)
	got := lock(t, a, "ready", "acquire", client, "", 200)
	if got.Owner != "甲" || got.Since == 0 || got.Expires <= got.Since || got.Token == "" {
		t.Fatal("锁无所有者或时间")
	}
	var public struct{ Locks map[string]lease }
	call(t, viewer, "GET", leasePath, nil, 200, &public)
	if v := public.Locks["ready"]; v.Token != "" || v.Name != "用户甲" || v.Since != got.Since {
		t.Fatal("公开锁状态不正确")
	}
	lock(t, a, "ready", "acquire", "another-tab", "", 423)
	lock(t, b, "ready", "acquire", "second-tab", "", 423)
	lock(t, viewer, "ready", "take", "third-tab", "", 403)
	call(t, b, "POST", runsPath, runRequest{Target: "flow_day", Revision: p.Revision}, 423, nil)
	change := request{Revision: p.Revision, Data: rewrite(t, p.Workspace, "ready", "code", "echo changed"), Locks: map[string]string{"ready": got.Token}}
	call(t, b, "PUT", writePath, change, 423, nil)
	if lock(t, a, "ready", "renew", client, "无效令牌", 200).Token != "" {
		t.Fatal("续约泄露了原令牌")
	}
	lock(t, b, "ready", "take", "second-tab", "", 409)
	take := leaseRequest{Action: "take", Client: "second-tab", IDs: []string{"ready"}, Expected: &lease{Owner: got.Owner, Since: got.Since}}
	call(t, b, "POST", leasePath, take, 200, &public)
	taken := public.Locks["ready"]
	call(t, a, "POST", leasePath, take, 409, nil)
	if taken.Token == got.Token || taken.Owner != "乙" {
		t.Fatal("抢锁未轮换令牌")
	}
	if lock(t, a, "ready", "renew", client, got.Token, 200).Token != "" {
		t.Fatal("旧会话续约成功")
	}
	lock(t, a, "ready", "release", client, got.Token, 200)
	call(t, a, "PUT", writePath, change, 423, nil)
	change.Locks["ready"] = taken.Token
	bad := change
	bad.Data = rewrite(t, p.Workspace, "ready", "engine", "spark")
	call(t, b, "PUT", writePath, bad, 423, nil)
	call(t, viewer, "PUT", writePath, change, 403, nil)
	call(t, b, "PUT", writePath, change, 200, nil)
	call(t, a, "PUT", writePath, change, 409, nil)
	if _, err := s.db.Exec("UPDATE leases SET expires=1"); err != nil {
		t.Fatal(err)
	}
	lock(t, a, "ready", "acquire", client, "", 200)
	f := lock(t, a, "flow_day", "acquire", client, "", 200)
	lock(t, b, "flow_day", "acquire", "second-tab", "", 423)
	lock(t, a, "flow_day", "release", client, f.Token, 200)
	lock(t, b, "flow_day", "acquire", "second-tab", "", 200)
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM audit WHERE action='take' AND detail='甲'").Scan(&count); err != nil || count != 1 {
		t.Fatal("缺少抢锁记录", err)
	}
}

func TestFirstWriterAndAllOrNothing(t *testing.T) {
	dir := t.TempDir()
	_, h := sharedService(t, dir)
	_, other := sharedService(t, dir)
	var p project
	call(t, h, "GET", "/workspace", nil, 200, &p)
	var d document
	_ = json.Unmarshal(p.Workspace, &d)
	d.Tasks = append(d.Tasks, json.RawMessage(`{"id":"new","name":"新任务","type":"shell","engine":"bash","mode":"batch","folderId":"root","code":"echo ok"}`))
	data, _ := json.Marshal(d)
	a := signed(h, "dev", "甲", "developer")
	b := signed(other, "dev", "乙", "developer")
	in := request{Revision: p.Revision, Data: data}
	call(t, a, "PUT", writePath, in, 423, nil)
	v := lock(t, a, "new", "acquire", "first-tab", "", 200)
	call(t, b, "POST", leasePath, leaseRequest{Action: "acquire", Client: "other-tab", IDs: []string{"ready", "new"}}, 423, nil)
	lock(t, a, "ready", "acquire", "first-tab", "", 200)
	in.Locks = map[string]string{"new": v.Token}
	call(t, a, "PUT", writePath, in, 200, nil)
	call(t, b, "GET", "/workspace", nil, 200, &p)
	if p.TaskCount != 7 || p.Revision != 2 {
		t.Fatal("跨进程读取未更新")
	}
}

func TestEditLockAlsoGuardsSchedules(t *testing.T) {
	_, h := sharedService(t, t.TempDir(), "dev", "prod")
	a := signed(h, "dev", "林", "developer")
	b := signed(h, "dev", "王", "developer")
	var p project
	call(t, a, "GET", "/workspace", nil, 200, &p)
	lock(t, a, "ready", "acquire", "editing-window", "", 200)
	var ops map[string]any
	if err := json.Unmarshal(p.Ops, &ops); err != nil {
		t.Fatal(err)
	}
	const path = "/workspace/retail-mini/ops"
	save := func(who http.Handler, status int) {
		data, _ := json.Marshal(ops)
		call(t, who, "PUT", path, request{Revision: p.OpsRevision, Data: data}, status, nil)
		if status == 200 {
			p.OpsRevision++
		}
	}
	save(b, 200)
	row := ops["schedules"].([]any)[0].(map[string]any)
	row["target"] = "dwd_paid_order"
	save(b, 423)
	row["target"] = "flow_day"
	row["enabled"] = false
	save(b, 423)
	save(a, 200)
	ops["schedules"] = []any{}
	save(b, 423)
	save(a, 200)
}
