/**
 * [INPUT]: API 前缀、已装配的模块、共享客户端和可选静态资源。
 * [OUTPUT]: router 挂载健康检查、业务子路由和前端运行配置。
 * [POS]: 只向访问日志传递路由模板。对浏览器隐藏服务端配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"io/fs"
	"net/http"
	"strings"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
)

func router(api string, web fs.FS, services []common.Service, clients *data.Clients) http.Handler {
	mux := http.NewServeMux()
	for _, s := range services {
		sub := http.NewServeMux()
		sub.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
			common.WriteJSON(w, map[string]string{"id": s.ID, "name": s.Name, "status": "ok"})
		})
		if s.Register != nil {
			s.Register(sub, clients)
		}
		prefix := api + "/" + s.ID
		mux.Handle(prefix+"/", moduleRoutes(prefix, sub))
	}
	if web != nil {
		mux.HandleFunc("GET /runtime-config.json", func(w http.ResponseWriter, r *http.Request) {
			common.WriteJSON(w, map[string]any{"api": api, "services": services})
		})
		mux.Handle(api+"/", http.NotFoundHandler())
		mux.Handle("/", http.FileServerFS(web))
	}
	return mux
}

// StripPrefix 复制请求。只将子路由匹配出的模板传回外层，避免复制正文或重复匹配。
func moduleRoutes(prefix string, sub *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, original *http.Request) {
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				method, path, ok := strings.Cut(r.Pattern, " ")
				if ok && (method == r.Method || method == "GET" && r.Method == "HEAD") {
					original.Pattern = prefix + path
				}
			}()
			sub.ServeHTTP(w, r)
		})
		http.StripPrefix(prefix, inner).ServeHTTP(w, original)
	})
}
