/**
 * [INPUT]: repository.Catalog、scheduler.Runner、Oceanus 客户端和公共连接池和指标刷新回调。
 * [OUTPUT]: Workspace 绑定基线消息、路由、执行器和按源环境选库的 Redis 差异摘要缓存。按当前环境摘要验证元数据归属。按序关闭实例库和元数据库。
 * [POS]: 模块挂载点。主服务注册按环境隔离的单工作区和 PDS 全局任务配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"fmt"
	"net/http"
	common "pda-open-engine/backend/common-open-engine"
	"strings"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

type Workspace struct {
	repository.Catalog
	MetricTick  common.MetricTick
	comparisons map[string]repository.ComparisonCache
	runner      *scheduler.Runner
	oceanus     map[string]streamClient
}

func (s *Workspace) Start(ctx context.Context, c execution.Config) error {
	c.PDG.Environments, c.PDG.Runtime = s.Stages, s.Runtime
	s.oceanus = map[string]streamClient{}
	for _, stage := range s.Stages {
		if o := c.ForStage(stage).PDG.Oceanus; o.Enabled {
			client, err := o.Connect(stage)
			if err != nil {
				return fmt.Errorf("Oceanus %s: %w", stage, err)
			}
			s.oceanus[stage] = client
		}
	}
	r, err := scheduler.StartWithMetrics(ctx, c, &s.Catalog, s.MetricTick)
	if err != nil {
		return err
	}
	s.runner = r
	return nil
}

func (s *Workspace) Wait() {
	if s.runner != nil {
		if err := s.runner.Close(); err != nil {
			log.Error().Err(err).Msg("PDG 运行记录关闭失败")
		}
	}
	if s.DB != nil {
		if err := s.DB.Close(); err != nil {
			log.Error().Err(err).Msg("PDG 元数据关闭失败")
		}
	}
}

func (s *Workspace) stage(r *http.Request) string {
	if selected := r.Header.Get("X-PDA-Environment"); selected != "" {
		return selected
	}
	return s.Stages[0]
}

func (s *Workspace) Register(mux *http.ServeMux, clients *data.Clients) {
	if s.runner != nil {
		routes := http.NewServeMux()
		handlers := map[string]http.Handler{}
		for _, stage := range s.Stages {
			runner, err := s.runner.ForStage(stage)
			if err != nil {
				continue
			}
			guard := http.NewServeMux()
			runner.Cloud.Routes(guard).Handle("/", routes)
			handlers[stage] = guard
		}
		execution.RouteStages(mux, s.Stages[0], handlers)
		mux = routes
		s.registerRuns(mux)
		s.registerNotices(mux)
		s.collaborationRoutes(mux)
		s.governanceRoutes(mux)
		if clients != nil && s.DB.IsMySQL() {
			s.comparisons = make(map[string]repository.ComparisonCache)
			for stage, cache := range clients.RedisStages {
				s.comparisons[stage] = repository.ComparisonCache{Client: cache, Database: s.DB.CacheScope()}
			}
		}
		s.releaseRoutes(mux)
		s.streamRoutes(mux)
	}
	mux.HandleFunc("GET /metadata", func(w http.ResponseWriter, r *http.Request) {
		tx, err := s.Transaction(r.Context(), false)
		if err != nil {
			http.Error(w, "无法读取环境元数据", http.StatusServiceUnavailable)
			return
		}
		p, err := s.ActiveSummary(tx, s.stage(r))
		tx.Rollback()
		if err != nil {
			http.Error(w, "无法确认工作区归属", http.StatusServiceUnavailable)
			return
		}
		if !p.HasMetadata || p.ID != s.Initial.ID {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Add("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(s.Compressed)
			return
		}
		w.Write(s.Metadata)
	})
	mux.HandleFunc("GET /workspace", s.projects)
	mux.HandleFunc("PUT /workspace/{id}/{part}", s.projects)
	mux.HandleFunc("POST /workspace/{id}/jars", s.upload)
	mux.HandleFunc("GET /workspace/{id}/jars/{file}", s.download)
	// 在线服务仅暴露单工作区接口，旧链接不能绕过环境和锁校验。
	if s.runner != nil {
		return
	}
	for _, route := range []string{"GET /projects", "POST /projects", "GET /projects/{id}", "PATCH /projects/{id}", "DELETE /projects/{id}", "PUT /projects/{id}/{part}"} {
		mux.HandleFunc(route, s.projects)
	}
	mux.HandleFunc("POST /projects/{id}/jars", s.upload)
	mux.HandleFunc("GET /projects/{id}/jars/{file}", s.download)
}
