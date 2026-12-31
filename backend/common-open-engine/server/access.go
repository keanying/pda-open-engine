/**
 * [INPUT]: API 前缀、健康检查开关、统一身份和 Go 路由模板。
 * [OUTPUT]: accessLog 关联请求号、已核验的环境、账号、HTTP 状态和耗时。
 * [POS]: 包围认证和路由。只记录模板，排除路径变量、查询串、请求头和正文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/auth"
)

type responseStatus struct {
	http.ResponseWriter
	code int
}

func (w *responseStatus) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *responseStatus) WriteHeader(code int) {
	if w.code != 0 {
		return
	}
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseStatus) Write(b []byte) (int, error) {
	if w.code == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func accessLog(health bool, api string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, ok := strings.CutPrefix(r.URL.Path, api+"/")
		_, tail, _ := strings.Cut(path, "/")
		if !ok || (!health && tail == "health" && r.Method == http.MethodGet) {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		var raw [8]byte
		rand.Read(raw[:])
		trace := hex.EncodeToString(raw[:])
		w.Header().Set("X-Request-ID", trace)
		requestLog := log.With().Str("request_id", trace).Logger()
		r = r.WithContext(requestLog.WithContext(r.Context()))
		status := &responseStatus{ResponseWriter: w}
		defer func() {
			failed := recover() != nil
			if failed && status.code == 0 {
				http.Error(status, "服务内部异常", http.StatusInternalServerError)
			}
			if status.code == 0 {
				status.code = http.StatusOK
			}
			level := zerolog.InfoLevel
			switch {
			case failed || status.code >= 500:
				level = zerolog.ErrorLevel
			case status.code >= 400:
				level = zerolog.WarnLevel
			}
			event := requestLog.WithLevel(level).Str("method", r.Method).Str("route", r.Pattern).
				Str("account", auth.Current(r).ID).Str("environment", w.Header().Get("X-PDA-Environment")).Int("status", status.code).
				Float64("elapsed_ms", float64(time.Since(start).Microseconds())/1000)
			if failed {
				event.Bool("panic", true)
			}
			event.Msg("HTTP")
		}()
		next.ServeHTTP(status, r)
	})
}
