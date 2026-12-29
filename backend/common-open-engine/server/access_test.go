/**
 * [INPUT]: 测试 API、临时日志目录、路由变量和请求号。
 * [OUTPUT]: 验证访问事件的结构、级别、健康轮询开关和敏感信息边界。
 * [POS]: 从真实路由进入公共中间件，读取 zerolog 每日文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/auth"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/logging"
	"github.com/rs/zerolog/log"
)

func TestRouteLogging(t *testing.T) {
	dir := t.TempDir()
	closeLog, err := logging.Setup(filepath.Join(dir, "config.yaml"), "app", logging.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	next := router("/api", nil, []common.Service{{ID: "pdg", Register: func(m *http.ServeMux, _ *data.Clients) {
		m.HandleFunc("POST /test/{secret}", func(w http.ResponseWriter, r *http.Request) {
			log.Ctx(r.Context()).Info().Msg("业务事件")
			http.Error(w, "secret-response", 422)
		})
		m.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { panic("secret-panic") })
	}}}, nil)
	expected := map[string]int{}
	var businessTrace string
	for _, v := range []struct {
		verb, path string
		want       int
		health     bool
	}{{"POST", "test/secret-path?code=secret-query", 422, false}, {"GET", "health", 200, false}, {"GET", "health", 200, true}, {"GET", "panic", 500, false}, {"GET", "secret-path", 404, false}} {
		r := httptest.NewRequest(v.verb, "/api/pdg/"+v.path, strings.NewReader("secret-body"))
		r.Header.Set("Authorization", "secret-header")
		w := httptest.NewRecorder()
		accessLog(v.health, "/api", next).ServeHTTP(w, auth.WithPrincipal(r, auth.Principal{Account: auth.Account{ID: "developer"}}))
		if w.Code != v.want {
			t.Fatal("响应状态不一致", w.Code)
		}
		trace := w.Header().Get("X-Request-ID")
		if v.path == "health" && !v.health {
			if trace != "" {
				t.Fatal("关闭轮询日志时不生成请求号")
			}
			continue
		}
		if len(trace) != 16 {
			t.Fatal("缺少请求号")
		}
		expected[trace] = v.want
	}
	files, err := filepath.Glob(filepath.Join(dir, "logs", "app-*.log"))
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil || bytes.Contains(raw, []byte("secret-")) {
			t.Fatal("日志包含敏感数据或不可读", err)
		}
		for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
			var row map[string]any
			if err := json.Unmarshal(line, &row); err != nil {
				t.Fatal(err)
			}
			id, _ := row["request_id"].(string)
			switch row["message"] {
			case "启动服务":
				continue
			case "业务事件":
				businessTrace = id
				continue
			}
			code, ok := expected[id]
			if !ok || row["message"] != "HTTP" || row["account"] != "developer" || row["status"] != float64(code) || row["elapsed_ms"] == nil {
				t.Fatal(row)
			}
			if row["level"] != map[int]string{200: "info", 404: "warn", 422: "warn", 500: "error"}[code] {
				t.Fatal(row)
			}
			if code == 422 && (businessTrace != id || !strings.Contains(row["route"].(string), "/test/{secret}")) {
				t.Fatal(row)
			}
			if code == 500 && row["panic"] != true {
				t.Fatal(row)
			}
			delete(expected, id)
		}
	}
	if len(expected) != 0 {
		t.Fatal("缺少访问事件", expected)
	}
}
