/**
 * [INPUT]: repository.Catalog、scheduler.Runner、Oceanus 客户端和公共连接池。
 * [OUTPUT]: Workspace 绑定路由、执行器和 Redis 差异摘要缓存。返回元数据，按序关闭实例库和元数据库。
 * [POS]: 模块挂载点。主服务只注册按环境隔离的单工作区接口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/repository"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/scheduler"
	"github.com/rs/zerolog/log"
)

type Workspace struct {
	repository.Catalog
	comparisons repository.ComparisonCache
	runner      *scheduler.Runner
	oceanus     streamClient
}

func (s *Workspace) Start(ctx context.Context, c execution.Config) error {
	if o := c.PDG.Oceanus; o.Enabled {
		client, err := o.Connect(s.Runtime)
		if err != nil {
			return err
		}
		s.oceanus = client
	}
	r, err := scheduler.Start(ctx, c, &s.Catalog)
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
		mux = s.runner.Cloud.Routes(mux)
		s.registerRuns(mux)
		s.collaborationRoutes(mux)
		if clients != nil && s.DB.IsMySQL() {
			s.comparisons = repository.ComparisonCache{Client: clients.Redis, Database: s.DB.Name()}
		}
		s.releaseRoutes(mux)
		s.streamRoutes(mux)
	}
	mux.HandleFunc("GET /metadata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Vary", "Accept-Encoding")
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
