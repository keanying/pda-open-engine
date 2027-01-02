/**
 * [INPUT]: 同一会话从五个模块入口访问当前环境的个人业务记录。
 * [OUTPUT]: 核对分层混查对话、检索标记、环境与账号隔离、批量回滚、空集合和过期版本。拒绝工具明细。
 * [POS]: 使用与前端相同的 HTTP 契约。分别运行 SQLite 和同实例或独立实例用例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/test/testdb"
)

func TestLocalPersonalRecords(t *testing.T) {
	verifyRecords(t, openRoles(t, t.TempDir()))
}

func TestMySQLPersonalRecords(t *testing.T) {
	pool, platform, names, pools := testdb.Topology(t, "assets")
	cfg := roleConfig()
	db, err := storage.OpenInstances(context.Background(), pool, platform, cfg.Stages, names, pools)
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenWithStore("", cfg, false, db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	verifyRecords(t, s)
}

func verifyRecords(t *testing.T, s *Identity) {
	t.Helper()
	developer := loginRole(t, s, "developer")
	admin := loginRole(t, s, "admin")
	analyst := loginRole(t, s, "analyst")
	const initial = `{"environment":"pre","changes":[
        {"name":"queryTasks","revision":0,"rows":[{"id":88,"values":["预发专用","临时查询","SELECT 1",""],"chat":{"mode":"assistant","start":0,"turns":[
          {"question":"查看计划差额","steps":["各自求和后相减"],"query":{"metrics":["balance"],"group":[],"versions":{"balance":1}},"draft":"SELECT 1","written":true},
          {"question":"有哪些可用接口","catalog":true},
          {"question":"按城市看退款金额和售票记录数","query":{"metrics":["refund"],"group":[],"versions":{"refund":1},"hierarchy":{"code":"geo","revision":1,"level":"city","finest":"scenic"},"where":{"city":["贵阳"]}},
           "measures":[{"model":"ticket","field":"*","aggregate":"COUNT"}],"columns":["refund","measure_1"],"groups":["province","city"],"headers":{"refund":"退款金额"}}
        ]}}]},
        {"name":"favorites","revision":0,"rows":[{"id":"s1","values":["门店"]}]},
        {"name":"endpoints","revision":0,"rows":[{"id":1,"values":["服务一"],"spec":{"id":"API001"}}]},
        {"name":"domains","revision":0,"rows":[{"id":17,"values":["主题域"]}]}
    ]}`
	put := func(stage string, user *http.Cookie, body string, status int) {
		authRequest(t, s, "PUT", "pdq/session/records", body, user, map[string]string{stageHeader: stage}, status)
	}
	read := func(module, stage string, user *http.Cookie) string {
		w := authRequest(t, s, "GET", module+"/session/records", "", user, map[string]string{stageHeader: stage}, 200)
		if !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Body.String())
		}
		return w.Body.String()
	}
	put("prod", developer, initial, 400)
	put("pre", analyst, initial, 403)
	put("pre", developer, initial, 200)
	put("pre", developer, initial, 409)
	for _, module := range []string{"pdg", "pdq", "pdd", "pdt", "pdk"} {
		local := read(module, "pre", developer)
		for _, expected := range []string{"预发专用", "查看计划差额", "各自求和后相减", "finest", "scenic", "贵阳", "measure_1", "门店", "API001", "主题域"} {
			if !strings.Contains(local, expected) || strings.Contains(read(module, "prod", developer), expected) ||
				strings.Contains(read(module, "pre", admin), expected) {
				t.Fatal(module, expected, "记录不符合环境和账号范围")
			}
		}
	}
	if strings.Contains(read("pdg", "pre", analyst), "endpoints") {
		t.Fatal("无数据服务权限时不返回集合")
	}
	for _, extra := range []string{`"rows":[[1]]`, `"apiKey":"不可传输"`, `"query":{"rows":[]}`, `"tools":[{"tool":"list_fields","items":[] }]`} {
		put("pre", developer, strings.Replace(initial, `"written":true`, extra, 1), 422)
	}
	put("pre", developer, strings.Replace(initial, `"queryTasks"`, `"history"`, 1), 422)
	put("pre", developer, strings.Replace(initial, `"finest":"scenic"`, `"rows":[1]`, 1), 422)
	// 更新同一集合中的一条，保留另一条。相似的大整数不可因浮点转换而被视为相等。
	put("pre", developer, `{"environment":"pre","changes":[{"name":"endpoints","revision":1,"rows":[{"id":1,"values":["服务一"],"spec":{"id":"API001"}},{"id":2,"values":["服务二",9007199254740992]}]}]}`, 200)
	put("pre", developer, `{"environment":"pre","changes":[{"name":"endpoints","revision":2,"rows":[{"spec":{"id":"API001"},"id":1,"values":["服务一"]},{"id":2,"values":["服务三",9007199254740993]}]}]}`, 200)
	if raw := read("pdd", "pre", developer); !strings.Contains(raw, "服务一") || strings.Contains(raw, "服务二") || !strings.Contains(raw, "9007199254740993") {
		t.Fatal("单行更新异常", raw)
	}
	const conflict = `{"environment":"pre","changes":[{"name":"domains","revision":1,"rows":[]},{"name":"queryTasks","revision":0,"rows":[]}]}`
	put("pre", developer, conflict, 409)
	if !strings.Contains(read("pdt", "pre", developer), "主题域") {
		t.Fatal("第二个集合版本冲突时，第一个集合未回滚")
	}
	put("pre", developer, strings.Replace(conflict, `"revision":0`, `"revision":1`, 1), 200)
	if now := read("pdt", "pre", developer); strings.Contains(now, "预发专用") || !strings.Contains(now, `"revision":2,"rows":[]`) {
		t.Fatal("空集合不得恢复原有数据", now)
	}
	for _, row := range []string{`{"id":1,"values":["原始数据"],"rows":[[1]]}`, `{"id":1,"values":["a"]},{"id":"1","values":["b"]}`, `{"id":{},"values":[]}`, `{"id":1,"values":["aa"],"apiKey":"不可传输"}`} {
		put("pre", developer, `{"environment":"pre","changes":[{"name":"history","revision":0,"rows":[`+row+`]}]}`, 422)
	}
}
