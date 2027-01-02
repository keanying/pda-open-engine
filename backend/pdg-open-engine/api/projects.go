/**
 * [INPUT]: 平台身份、环境、元数据事务、domain 校验规则和 zerolog。
 * [OUTPUT]: 运维写入绑定基线负责人和创建环境，提交后刷新站内消息。检查执行模式、调度和基线涉及的上线锁。提交工作区前复核新任务配置、锁、版本和受影响的周期计划。
 * [POS]: 旧项目路径只用于兼容性测试。线上仅提供单工作区入口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

type request struct {
	Name, Description, Owner string
	Revision                 int
	Data                     json.RawMessage
	Locks                    map[string]string
}

func (s *Workspace) projects(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodHead {
		r = r.Clone(r.Context())
		r.Method = http.MethodGet
	}
	var in request
	if r.Method != "GET" {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "需要 JSON 请求", 415)
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20))
		if decoder.Decode(&in) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "请求格式错误或超过 24 MB", 400)
			return
		}
	}
	stage := s.stage(r)
	if !slices.Contains(s.Stages, stage) {
		http.Error(w, "环境未启用", 404)
		return
	}
	if r.Method != "GET" {
		if _, err := os.Stat(filepath.Join(s.Dir, ".writing")); !errors.Is(err, os.ErrNotExist) {
			http.Error(w, "旧工作区正在写入，请先停止旧服务", 503)
			return
		}
		if s.runner != nil && !s.canWrite(r, stage) {
			http.Error(w, "当前身份或环境不允许直接修改", 403)
			return
		}
	}
	tx, err := s.Transaction(r.Context(), r.Method != "GET")
	if err != nil {
		http.Error(w, "工作区存储忙", 503)
		return
	}
	defer tx.Rollback()
	rows, err := repository.ReadCatalog(tx, stage)
	if err != nil {
		http.Error(w, "工作区读取失败", 500)
		return
	}
	key := r.PathValue("id")
	if strings.HasPrefix(r.Pattern, r.Method+" /workspace") {
		rows = domain.WorkspaceRows(rows)
		// 优先使用导入的工作区。旧目录的其他条目原样保留。
		current := domain.ActiveWorkspace(rows).ID
		if key != "" && key != current {
			http.Error(w, "工作区已更换，请刷新页面", 409)
			return
		}
		key = current
	}
	at := -1
	for i := range rows {
		if rows[i].ID == key {
			at = i
			break
		}
	}
	if key != "" && at < 0 {
		http.Error(w, "项目不存在", 404)
		return
	}
	if r.Method == "GET" {
		if at >= 0 {
			common.WriteJSON(w, rows[at])
			return
		}
		list := make([]domain.Summary, len(rows))
		for i := range rows {
			list[i] = rows[i].Summary
		}
		common.WriteJSON(w, list)
		return
	}
	now := time.Now().Format(time.RFC3339)
	if r.Method == "POST" || r.Method == "PATCH" {
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || len([]rune(in.Name)) > 64 || len([]rune(in.Description)) > 500 {
			http.Error(w, "项目名称限 1 至 64 字，描述限 500 字", 422)
			return
		}
		for i := range rows {
			if i != at && strings.EqualFold(rows[i].Name, in.Name) {
				http.Error(w, "项目名称已存在", 422)
				return
			}
		}
	}
	if r.Method == "POST" {
		at = len(rows)
		rows = append(rows, domain.Project{Summary: domain.Summary{ID: domain.NewID(), CreatedAt: now}, Workspace: domain.EmptyWorkspace(in.Name), Ops: json.RawMessage(`{"schedules":[],"instances":[],"baselines":[]}`), Queries: json.RawMessage(`{}`)})
	}
	p := &rows[at]
	rev := &p.Revision
	part := r.PathValue("part")
	if part == "ops" {
		rev = &p.OpsRevision
	}
	if part == "queries" {
		rev = &p.QueryRevision
	}
	if *rev != in.Revision {
		http.Error(w, "服务端版本已更新，请重新加载后再提交", 409)
		return
	}
	switch r.Method {
	case "POST", "PATCH":
		p.Name = in.Name
		p.Owner = strings.TrimSpace(in.Owner)
		p.Description = strings.TrimSpace(in.Description)
		if p.Owner == "" {
			p.Owner = "未指定"
		}
	case "DELETE":
		rows = append(rows[:at], rows[at+1:]...)
	case "PUT":
		if len(in.Data) == 0 || in.Data[0] != '{' {
			http.Error(w, "缺少提交内容", 422)
			return
		}
		before := *p
		switch part {
		case "workspace":
			policy, err := repository.ReadTaskPolicy(tx)
			if err != nil {
				log.Ctx(r.Context()).Error().Err(err).Msg("PDG 无法核对新建任务配置")
				http.Error(w, "无法核对新建任务配置，请重试", 503)
				return
			}
			counts, err := domain.ValidateSubmission(in.Data, p.Workspace, policy.TaskPolicy)
			if err != nil {
				status := http.StatusUnprocessableEntity
				if errors.Is(err, domain.ErrFixedTask) {
					status = http.StatusLocked
				}
				http.Error(w, err.Error(), status)
				return
			}
			if err := domain.ValidateOperations(p.Ops, in.Data); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if err := guardChanges(tx, *p, in, actor(r), stage, s.runner != nil); err != nil {
				http.Error(w, err.Error(), 423)
				return
			}
			p.TaskCount = counts[0]
			p.FlowCount = counts[1]
			p.Workspace = in.Data
		case "ops":
			in.Data, err = domain.BindBaselines(p.Ops, in.Data, stage, baselineOwners(r, stage))
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if err := domain.ValidateOperations(in.Data, p.Workspace); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			if s.runner != nil {
				if err := s.guardOperations(tx, r, *p, in.Data); err != nil {
					http.Error(w, err.Error(), 423)
					return
				}
			}
			p.Ops = in.Data
		case "queries":
			if err := domain.ValidateQueries(in.Data); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			p.Queries = in.Data
		default:
			http.NotFound(w, r)
			return
		}
		if s.runner != nil && (part == "workspace" || part == "ops") {
			runner, err := s.runner.ForStage(stage)
			if err != nil {
				http.Error(w, err.Error(), 404)
				return
			}
			if err := runner.CheckPlans(before, p.Workspace, p.Ops); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
		}
	}
	if r.Method != "DELETE" {
		(*rev)++
		p.UpdatedAt = now
	}
	if r.Method == "DELETE" {
		err = repository.DeleteProject(tx, stage, key)
	} else {
		err = repository.SaveProject(tx, stage, *p, actor(r).ID, r.Method != "PUT" || part == "workspace")
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		log.Ctx(r.Context()).Error().Err(err).Str("stage", stage).Msg("PDG 写入元数据失败")
		http.Error(w, "保存失败，原版本已保留", 500)
		return
	}
	if r.Method == "DELETE" {
		common.WriteJSON(w, map[string]bool{"deleted": true})
		return
	}
	if s.runner != nil && part == "ops" {
		if runner, err := s.runner.ForStage(stage); err == nil {
			runner.RefreshNotices()
		}
	}
	common.WriteJSON(w, p.Summary)
}
