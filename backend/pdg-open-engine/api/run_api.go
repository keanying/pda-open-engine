/**
 * [INPUT]: 已认证账号、会话使用的工作区标识、提交版本、运维版本、周期配置、重跑来源、补数时段或校验草稿。
 * [OUTPUT]: 按请求环境选取调度器和时区。手动请求从会话记录发起人。预检、重跑和补数共用环境授权与目标锁。列表提供成员基线结果和运行中节点日志，详情提供历史节点日志。按目标启动并按本地实例标识取消。拒绝跨环境运行、无权限和过期工作区。
 * [POS]: zerolog 用 run_id 关联请求与异步执行。与开发和运维使用同一路由前缀。运行历史不允许前端重新写入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
	"pda-open-engine/backend/pdg-open-engine/scheduler"
)

func (s *Workspace) registerRuns(mux *http.ServeMux) {
	const prefix = "/workspace/{id}/runs"
	mux.HandleFunc("POST "+prefix, s.create)
	mux.HandleFunc("POST "+prefix+"/preview", s.create)
	mux.HandleFunc("GET "+prefix, s.serve)
	mux.HandleFunc("GET "+prefix+"/{run}", s.serve)
	mux.HandleFunc("POST "+prefix+"/{run}/cancel", s.serve)
}

func (s *Workspace) workspace(w http.ResponseWriter, req *http.Request) (domain.Project, bool) {
	w.Header().Set("Cache-Control", "no-store")
	if req.Method == "POST" {
		if typ, _, _ := mime.ParseMediaType(req.Header.Get("Content-Type")); typ != "application/json" {
			http.Error(w, "需要 JSON 请求", 415)
			return domain.Project{}, false
		}
	}
	stage := s.stage(req)
	if !slices.Contains(s.Stages, stage) {
		http.Error(w, "环境未启用", 404)
		return domain.Project{}, false
	}
	if req.Method == "POST" {
		if !s.operator(req, stage) {
			http.Error(w, "当前环境或身份未获执行权限", 403)
			return domain.Project{}, false
		}
	}
	p, err := repository.Head(s.DB, stage)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return p, false
	}
	if p.ID != req.PathValue("id") {
		http.Error(w, "工作区已更换，请刷新页面", 409)
		return p, false
	}
	return p, true
}

func (s *Workspace) create(w http.ResponseWriter, req *http.Request) {
	p, ok := s.workspace(w, req)
	if !ok {
		return
	}
	runner, err := s.runner.ForStage(s.stage(req))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	var in scheduler.Request
	dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 24<<20))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || in.Target == "" {
		http.Error(w, "运行请求格式错误或超过 24 MB", 400)
		return
	}
	if in.Mode == "" && runner.Cloud == nil {
		in.Mode = "preview"
	}
	if in.Mode != runner.Mode {
		http.Error(w, "运行模式已变更，请刷新后确认执行方式", 409)
		return
	}
	if p.Revision != in.Revision {
		http.Error(w, "开发版本已更新，请重新加载后运行", 409)
		return
	}
	if (in.Recovery() && in.OpsRevision == nil) || (in.OpsRevision != nil && *in.OpsRevision != p.OpsRevision) {
		http.Error(w, "运维版本已更新，请刷新后确认调度配置", 409)
		return
	}
	if s.stage(req) != s.Stages[0] && (in.HasDraft() || in.Selection != nil) {
		http.Error(w, "受控环境仅允许运行完整的已上线版本", 403)
		return
	}
	if err := s.allowRun(req, p, in); err != nil {
		http.Error(w, err.Error(), 423)
		return
	}
	var policy domain.Schedule
	zone := runner.Zone
	if in.ScheduleID != "" {
		list, err := domain.ReadSchedules(p.Ops)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		for _, candidate := range list {
			if candidate.ID == in.ScheduleID {
				policy = candidate
				break
			}
		}
		if policy.Target != in.Target || (policy.Execution == "dlc") != (runner.Cloud != nil) {
			http.Error(w, "调度目标或运行模式已变更，请核对后重新保存调度", 409)
			return
		}
		parsed, err := policy.Parse()
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		zone = parsed.Zone
	}
	user := actor(req)
	in.Initiator = scheduler.Initiator{ID: user.ID, Name: user.Name}
	preview := strings.HasSuffix(req.URL.Path, "/preview")
	if preview || in.Recovery() {
		result, err := runner.Recover(p, in, policy, preview)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		if !preview {
			log.Ctx(req.Context()).Info().Strs("run_ids", result.IDs).Str("user", user.ID).
				Str("stage", s.stage(req)).Str("rerun_of", in.RerunOf).Msg("PDG 运维实例受理")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusAccepted)
		}
		common.WriteJSON(w, result)
		return
	}
	key, err := runner.Launch(p, in, policy, time.Now().In(zone), false)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	log.Ctx(req.Context()).Info().Str("run_id", key).Msg("PDG 运行受理")
	w.WriteHeader(http.StatusAccepted)
	common.WriteJSON(w, map[string]string{"id": key})
}

func (s *Workspace) serve(w http.ResponseWriter, req *http.Request) {
	p, ok := s.workspace(w, req)
	if !ok {
		return
	}
	runner, err := s.runner.ForStage(s.stage(req))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	key := req.PathValue("run")
	if req.Method == "POST" {
		if err := runner.Cancel(p.ID, key); err != nil {
			http.Error(w, "停止请求未保存", 503)
			return
		}
	}
	list, err := runner.List(p.ID, key)
	if err != nil {
		http.Error(w, "运行记录读取失败", 500)
		return
	}
	if key == "" {
		// 列表轮询不重复传输已结束实例的全部节点日志。单实例读取使用完整快照。
		for _, instance := range list {
			if instance.Status != "running" {
				for _, n := range instance.Nodes {
					n.Log = nil
				}
			}
		}
		now := time.Now()
		earlier, err := runner.Earlier(p.ID, now)
		if err != nil {
			http.Error(w, "基线结果读取失败", 500)
			return
		}
		common.WriteJSON(w, map[string]any{"opsRevision": p.OpsRevision, "mode": runner.Mode, "scheduler": runner.Scheduled, "timezone": runner.Zone.String(), "now": now.UnixMilli(), "runs": list, "earlier": earlier, "members": runner.MemberOutcomes(list, now)})
		return
	}
	if len(list) == 0 {
		http.Error(w, "找不到运行记录", 404)
		return
	}
	common.WriteJSON(w, list[0])
}
