/**
 * [INPUT]: 编辑锁的账号、会话和令牌及外部 JSON。
 * [OUTPUT]: 验证锁持有人、序列化与反序列化边界。
 * [POS]: 只测试领域规则，不启动 HTTP 或 SQLite。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestLeaseIdentity(t *testing.T) {
	lease := Lease{ID: "task:one", Owner: "lin", Token: "lock-proof", Session: "server-only", Client: "browser-only"}
	if !lease.HeldBy("lin", "server-only", "lock-proof") {
		t.Fatal("持有人无法修改")
	}
	for _, other := range [][3]string{
		{"wang", "server-only", "lock-proof"}, {"lin", "new-session", "lock-proof"},
		{"lin", "server-only", "other-lock"}, {"lin", "server-only", ""},
	} {
		if lease.HeldBy(other[0], other[1], other[2]) {
			t.Fatal("接受了错误的持有证明")
		}
	}

	data, err := json.Marshal(lease)
	if err != nil || bytes.Contains(data, []byte("only")) {
		t.Fatal("泄露了会话或标签页", err)
	}
	var submitted Lease
	if err := json.Unmarshal([]byte(`{"id":"task:one","session":"server-only","Client":"browser-only"}`), &submitted); err != nil {
		t.Fatal(err)
	}
	if submitted.ID != lease.ID || submitted.Session != "" || submitted.Client != "" {
		t.Fatal("接受了客户端指定的内部身份")
	}
}
