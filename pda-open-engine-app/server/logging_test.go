/**
 * [INPUT]: 临时日志目录、标准日志和真实子路由模板。
 * [OUTPUT]: 验证双写、按日切换、异常访问和敏感内容过滤。
 * [POS]: 验证主入口与独立服务共享的日志链路。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

func TestDailyConsoleAndFile(t *testing.T) {
	out := new(bytes.Buffer)
	d := t.TempDir()
	writer := &dailyLog{dir: d, service: "pdg", console: out}
	if err := writer.rotate(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	defer func() { writer.file.Close() }()
	if _, err := writer.Write([]byte("\x1b[31m服务启动\x1b[0m\n")); err != nil {
		t.Fatal(err)
	}
	if writer.day == "2000-01-01" {
		t.Fatal("日期变更后未轮换文件")
	}
	content, err := os.ReadFile(writer.file.Name())
	if err != nil || !bytes.Equal(content, out.Bytes()) || !strings.Contains(out.String(), "[pdg] 服务启动") || strings.Contains(out.String(), "\x1b") {
		t.Fatal("控制台与文件不一致", err)
	}
}

func TestRouteLogging(t *testing.T) {
	dir := t.TempDir()
	closeLog, err := setupLog(filepath.Join(dir, "config.yaml"), "app", logConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	next := router("/api", nil, []Service{{ID: "pdg", Register: func(m *http.ServeMux, _ *common.Clients) {
		m.HandleFunc("POST /test/{secret}", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "secret-response", 422) })
		m.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { panic("secret-panic") })
	}}}, nil)
	h := accessLog(logConfig{}, "/api", next)
	for _, v := range []struct {
		verb, path string
		want       int
	}{{"POST", "test/secret-path?code=secret-query", 422}, {"GET", "health", 200}, {"GET", "panic", 500}} {
		r := httptest.NewRequest(v.verb, "/api/pdg/"+v.path, strings.NewReader("secret-body"))
		r.Header.Set("Authorization", "secret-header")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, common.WithPrincipal(r, common.Principal{Account: common.Account{ID: "developer"}}))
		if w.Code != v.want {
			t.Fatal("访问响应状态不一致", w.Code)
		}
		if v.path != "health" && len(w.Header().Get("X-Request-ID")) != 16 {
			t.Error("缺少关联请求号")
		}
	}
	logAt(func(...any) { panic("模拟日志组件异常") }, "运行记录")
	raw, err := os.ReadFile(log.Writer().(*dailyLog).file.Name())
	if err != nil {
		t.Fatal(err)
	}
	data := string(raw)
	for _, part := range []string{"启动服务 app", "运行记录", "/test/{secret}", "elapsed=", "status=422", "status=500", "account=\"developer\""} {
		if !strings.Contains(data, part) {
			t.Errorf("日志缺少 %s", part)
		}
	}
	if strings.Contains(data, "secret-") || strings.Contains(data, "health") || strings.Count(data, "HTTP request=") != 2 {
		t.Fatal("记录了请求内容或健康轮询")
	}
}
