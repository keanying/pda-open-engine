/**
 * [INPUT]: PDQ 路由、统一登录会话与运行环境、授权版本或可信网关身份和本地查询标识、模式与可选开发参数。
 * [OUTPUT]: 按环境、会话和授权版本隔离查询、取消、分页和导出。提交时绑定当前环境的审计写入器。
 * [POS]: zerolog 用 query_id 关联请求与异步执行。状态与行数据分开输出。StarRocks 返回可读模型、分享标识和字段，不返回物理连接与行规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package query

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/metrics"
)

func (s *Service) Register(parent *http.ServeMux) {
	if len(s.stages) > 0 {
		handlers := map[string]http.Handler{}
		for stage, child := range s.stages {
			mux := http.NewServeMux()
			child.Register(mux)
			handlers[stage] = mux
		}
		execution.RouteStages(parent, s.first, handlers)
		return
	}
	mux := s.cloud.Routes(parent)
	mux.HandleFunc("GET /queries/options", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !s.acceptsEnvironment(w, r) {
			return
		}
		options := map[string]any{"mode": s.mode, "engine": "SQLite", "timezone": s.zone.String(), "maxRows": s.maxRows, "ttlMinutes": int(s.ttl.Minutes())}
		if s.mode == "starrocks" {
			source, err := metrics.BindAnalysis(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}
			options["engine"], options["models"] = "StarRocks", source.Models(r.Context())
		} else if s.cloud != nil {
			options["engine"] = s.cloud.TaskType()
		}
		s.owner(w, r, true)
		common.WriteJSON(w, options)
	})
	mux.HandleFunc("POST /queries", s.create)
	mux.HandleFunc("GET /queries/{id}", s.serve)
	mux.HandleFunc("GET /queries/{id}/rows", s.serve)
	mux.HandleFunc("POST /queries/{id}/cancel", s.serve)
	mux.HandleFunc("POST /queries/{id}/exports", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		v, table, ok := s.get(r.PathValue("id"), s.owner(w, r, false), false)
		if !ok || table == nil || v.Status != "success" {
			http.Error(w, "查询结果已失效，请重新执行查询", 409)
			return
		}
		auth.QueueExport(w, r, v.ID, table.Columns, table.Rows)
	})
}

func (s *Service) owner(w http.ResponseWriter, r *http.Request, create bool) string {
	prefix := r.Header.Get("X-PDA-Environment") + ":"
	if u := auth.Current(r); u.ID != "" {
		return prefix + u.ID + ":" + u.Session + ":" + strconv.FormatInt(u.Revision, 10) + ":" + u.Scope
	}
	if s.cloud != nil {
		return prefix + r.Header.Get("X-PDA-User")
	}
	const name = "pda_pdq_session"
	if cookie, err := r.Cookie(name); err == nil && len(cookie.Value) == 32 {
		return prefix + cookie.Value
	}
	if !create {
		return ""
	}
	id := randomID()
	http.SetCookie(w, &http.Cookie{Name: name, Value: id, Path: "/", SameSite: http.SameSiteStrictMode, HttpOnly: true, Secure: r.TLS != nil})
	return prefix + id
}

func (s *Service) acceptsEnvironment(w http.ResponseWriter, r *http.Request) bool {
	if s.cloud != nil && s.runtime != "" && r.Header.Get("X-PDA-Environment") != s.runtime {
		http.Error(w, "当前环境未配置 DLC 执行端，请切换至运行环境", http.StatusForbidden)
		return false
	}
	return true
}

func (s *Service) create(w http.ResponseWriter, r *http.Request) {
	if !s.acceptsEnvironment(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var body struct {
		SQL        string                `json:"sql"`
		Mode       string                `json:"mode"`
		Parameters []execution.Parameter `json:"parameters"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	d.UseNumber()
	if typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); typ != "application/json" || d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF || body.SQL == "" {
		http.Error(w, "需要含 sql 的 JSON 请求，最大 1 MiB", 400)
		return
	}
	if body.Mode == "" && s.mode == "local" {
		body.Mode = "local"
	}
	if body.Mode != s.mode {
		http.Error(w, "查询模式已变更，请刷新页面后确认数据来源", 409)
		return
	}
	u := auth.Current(r)
	source := querySource{audit: auth.BindQueryAudit(r)}
	if s.mode == "starrocks" {
		analysis, err := metrics.BindAnalysis(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		source.analysis = analysis
	} else if u.ID != "" {
		if u.Data == nil || (s.cloud != nil && !u.Data.DLC) {
			http.Error(w, "无查询数据源权限，请联系平台管理员", 403)
			return
		}
		source.local = *u.Data
	} else if s.mode == "local" {
		source.local.AllModels = true
	}
	v, err := s.submit(s.owner(w, r, true), source, body.SQL, body.Parameters...)
	if err != nil {
		http.Error(w, err.Error(), 429)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	log.Ctx(r.Context()).Info().Str("query_id", v.ID).Msg("PDQ 查询受理")
	w.WriteHeader(http.StatusAccepted)
	common.WriteJSON(w, v)
}

func (s *Service) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, table, ok := s.get(r.PathValue("id"), s.owner(w, r, false), r.Method == "POST")
	if !ok {
		http.Error(w, "结果已过期或当前会话无法访问", 404)
		return
	}
	if r.Pattern != "GET /queries/{id}/rows" {
		common.WriteJSON(w, v)
		return
	}
	if table == nil {
		http.Error(w, "本次查询没有可读取的结果", 409)
		return
	}
	offset, limit := 0, 100
	params := r.URL.Query()
	var err error
	if params.Has("offset") {
		offset, err = strconv.Atoi(params.Get("offset"))
	}
	if err == nil && params.Has("limit") {
		limit, err = strconv.Atoi(params.Get("limit"))
	}
	if err != nil || offset < 0 || offset > v.Total || limit < 1 || limit > 1000 {
		http.Error(w, "offset 需在预览行数内，limit 需为 1 至 1000", 400)
		return
	}
	end := min(offset+limit, v.Total)
	common.WriteJSON(w, map[string]any{"columns": table.Columns, "rows": table.Rows[offset:end], "offset": offset, "total": v.Total, "truncated": v.Truncated})
}
