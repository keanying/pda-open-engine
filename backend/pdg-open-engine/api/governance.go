/**
 * [INPUT]: 平台账号、PDS 新建任务配置、审计筛选条件和 PDG 业务库。
 * [OUTPUT]: 读写全局配置，仅超级管理员写入并核对版本。按当前环境和账号筛选审计。
 * [POS]: PDS 与 PDG 共用此接口。写入与新任务提交使用同一把事务锁。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

func (s *Workspace) governanceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /task-policy", s.taskPolicy)
	mux.HandleFunc("PUT /task-policy", s.taskPolicy)
	mux.HandleFunc("GET /audit", s.audit)
}

func (s *Workspace) taskPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := actor(r)
	if user.ID == "" {
		http.Error(w, "请登录后查看任务配置", 401)
		return
	}
	write := r.Method == http.MethodPut
	var in struct {
		Revision *int `json:"revision"`
		domain.TaskPolicy
	}
	if write {
		if !user.Can("system") {
			http.Error(w, "仅超级管理员可以修改新建任务配置", 403)
			return
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Revision == nil || *in.Revision < 0 {
			http.Error(w, "请提供有效的配置版本", 422)
			return
		}
		if err := in.Validate(); err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	tx, err := s.Transaction(r.Context(), write)
	if err != nil {
		http.Error(w, "配置存储忙，请重试", 503)
		return
	}
	defer tx.Rollback()
	current, err := repository.ReadTaskPolicy(tx)
	if err != nil {
		log.Ctx(r.Context()).Error().Err(err).Msg("PDS 读取新建任务配置失败")
		http.Error(w, "新建任务配置读取失败，请重试", 503)
		return
	}
	if write {
		if *in.Revision != current.Revision {
			http.Error(w, "其他管理员已更新配置，请重新加载后再保存", 409)
			return
		}
		updated, err := repository.SaveTaskPolicy(tx, current, in.TaskPolicy, user.ID)
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			log.Ctx(r.Context()).Error().Err(err).Msg("PDS 保存新建任务配置失败")
			http.Error(w, "配置保存失败，请重新加载后核对", 503)
			return
		}
		if updated.Revision != current.Revision {
			log.Ctx(r.Context()).Info().Str("account", user.ID).Int("revision", updated.Revision).Msg("PDS 更新新建任务配置")
		}
		current = updated
	}
	if !user.Can("system") {
		current.UpdatedBy = ""
	}
	common.WriteJSON(w, current)
}

func (s *Workspace) audit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := actor(r)
	if user.ID == "" {
		http.Error(w, "请登录后查看审计", 401)
		return
	}
	filters := r.URL.Query()
	who, action := filters.Get("actor"), filters.Get("action")
	if !user.Can("audit") {
		if who != "" && who != user.ID {
			http.Error(w, "仅平台管理员可以查看其他账号的审计", 403)
			return
		}
		who = user.ID
	}
	if len(action) > 96 || len(who) > 96 {
		http.Error(w, "审计筛选条件过长", 400)
		return
	}
	var before int64
	if value := filters.Get("before"); value != "" {
		var err error
		before, err = strconv.ParseInt(value, 10, 64)
		if err != nil || before < 1 {
			http.Error(w, "审计分页游标无效", 400)
			return
		}
	}
	data, err := repository.ReadAudit(s.DB, who, action, before, s.stage(r))
	if err != nil {
		log.Ctx(r.Context()).Error().Err(err).Msg("PDS 读取审计失败")
		http.Error(w, "读取审计记录失败，请重试", 503)
		return
	}
	common.WriteJSON(w, data)
}
