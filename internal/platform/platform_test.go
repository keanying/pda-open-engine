/**
 * [INPUT]: 内存文件系统和 HTTP 测试请求。
 * [OUTPUT]: 验证统一模式和独立模式的路由。
 * [POS]: 约束前端配置与服务路由的一致性。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package platform

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	services := []Service{{ID: "pdd"}, {ID: "pdt"}}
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
		handler := router("/v2/api", nil, services[:1])
		if tc.app {
			handler = router("/v2/api", web, services)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%+v: %d %s", tc, w.Code, w.Body.String())
		}
	}
}
