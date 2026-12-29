/**
 * [INPUT]: 根配置副本、临时变量文件、公共客户端和 HTTP 测试请求。
 * [OUTPUT]: 验证路由隔离、客户端共享和前端配置边界。
 * [POS]: 约束前端配置与服务路由的一致性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
)

func TestSharedClients(t *testing.T) {
	path := testConfigPath(t, "MYSQL_PASSWORD=test-only\n")
	_, cfg, err := load(path, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	clients, err := data.Open(cfg.Data)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	count := 0
	register := func(_ *http.ServeMux, got *data.Clients) {
		if got != clients {
			t.Fatal("客户端未共享")
		}
		count++
	}
	handler := router(cfg.API, fstest.MapFS{}, []common.Service{{ID: "pdd", Register: register}, {ID: "pdk", Register: register}}, clients)
	if count != 2 {
		t.Fatal("模块未全部注册")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/runtime-config.json", nil))
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &fields); err != nil || len(fields) != 2 || fields["api"] == nil || fields["services"] == nil {
		t.Fatal("前端只能获取 api 和 services")
	}
}

func TestRoutes(t *testing.T) {
	services := []common.Service{{ID: "pdd"}, {ID: "pdt"}}
	web := fstest.MapFS{"index.html": {Data: []byte("home")}}
	for _, tc := range []struct {
		app  bool
		path string
		code int
		want string
	}{
		{true, "/", 200, "home"},
		{true, "/runtime-config.json", 200, `"api":"/v2/api"`},
		{true, "/v2/api/pdt/health", 200, `"id":"pdt"`},
		{true, "/v2/api/pdd/health", 200, `"id":"pdd"`},
		{true, "/v2/api/unknown", 404, ""},
		{false, "/v2/api/pdd/health", 200, `"status":"ok"`},
		{false, "/v2/api/pdt/health", 404, ""},
		{false, "/", 404, ""},
	} {
		handler := router("/v2/api", nil, services[:1], nil)
		if tc.app {
			handler = router("/v2/api", web, services, nil)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%+v: %d %s", tc, w.Code, w.Body.String())
		}
	}
}
