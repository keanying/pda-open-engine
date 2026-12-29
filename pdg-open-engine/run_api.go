/**
 * [INPUT]: 会话使用的工作区标识、提交版本、周期配置或校验草稿。
 * [OUTPUT]: 显示执行模式、实例和当日基线摘要，按目标启动并按本地实例标识取消。拒绝跨环境运行、无权限和过期工作区。
 * [POS]: 与开发和运维使用同一路由前缀。运行历史不允许前端重新写入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"slices"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
)

func (r *runner) register(mux *http.ServeMux) {
	const prefix = "/workspace/{id}/runs"
	mux.HandleFunc("POST "+prefix, r.create)
	mux.HandleFunc("GET "+prefix, r.serve)
	mux.HandleFunc("GET "+prefix+"/{run}", r.serve)
	mux.HandleFunc("POST "+prefix+"/{run}/cancel", r.serve)
}

func (r *runner) workspace(w http.ResponseWriter, req *http.Request) (project, bool) {
	w.Header().Set("Cache-Control", "no-store")
	if req.Method == "POST" {
		if typ, _, _ := mime.ParseMediaType(req.Header.Get("Content-Type")); typ != "application/json" {
			http.Error(w, "需要 JSON 请求", 415)
			return project{}, false
		}
	}
	stage := r.store.stage(req)
	if !slices.Contains(r.store.stages, stage) {
		http.Error(w, "环境未启用", 404)
		return project{}, false
	}
	if req.Method == "POST" {
		if !r.store.operator(req, stage) || (r.cloud != nil && stage != r.store.runtime) {
			http.Error(w, "当前环境或身份未获执行权限", 403)
			return project{}, false
		}
	}
	p, err := head(r.store.db, stage)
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

func (r *runner) create(w http.ResponseWriter, req *http.Request) {
	p, ok := r.workspace(w, req)
	if !ok {
		return
	}
	var in runRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 24<<20))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || in.Target == "" {
		http.Error(w, "运行请求格式错误或超过 24 MB", 400)
		return
	}
	if in.Mode == "" && r.cloud == nil {
		in.Mode = "preview"
	}
	if in.Mode != r.mode {
		http.Error(w, "运行模式已变更，请刷新后确认执行方式", 409)
		return
	}
	if p.Revision != in.Revision {
		http.Error(w, "开发版本已更新，请重新加载后运行", 409)
		return
	}
	if r.store.stage(req) != r.store.stages[0] && (in.hasDraft() || in.Selection != nil) {
		http.Error(w, "受控环境仅允许运行完整的已上线版本", 403)
		return
	}
	if err := r.store.allowRun(req, p, in); err != nil {
		http.Error(w, err.Error(), 423)
		return
	}
	var policy schedule
	zone := r.zone
	if in.ScheduleID != "" {
		list, err := readSchedules(p.Ops)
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
		if policy.Target != in.Target || (policy.Execution == "dlc") != (r.cloud != nil) {
			http.Error(w, "调度目标或运行模式已变更，请核对后重新保存调度", 409)
			return
		}
		parsed, err := policy.parse()
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		zone = parsed.zone
	}
	key, err := r.launch(p, in, policy, time.Now().In(zone), false)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	common.WriteJSON(w, map[string]string{"id": key})
}

func (r *runner) serve(w http.ResponseWriter, req *http.Request) {
	p, ok := r.workspace(w, req)
	if !ok {
		return
	}
	key := req.PathValue("run")
	if req.Method == "POST" {
		if err := r.journal.cancel(p.ID, key); err != nil {
			http.Error(w, "停止请求未保存", 503)
			return
		}
		if c, ok := r.cancels.Load(key); ok {
			c.(context.CancelFunc)()
		}
	}
	list, err := r.journal.list(p.ID, key)
	if err != nil {
		http.Error(w, "运行记录读取失败", 500)
		return
	}
	if key == "" {
		now := time.Now()
		earlier, err := r.journal.earlier(p.ID, r.mode, now)
		if err != nil {
			http.Error(w, "基线结果读取失败", 500)
			return
		}
		common.WriteJSON(w, map[string]any{"mode": r.mode, "scheduler": r.scheduled && r.store.stage(req) == r.store.runtime, "timezone": r.zone.String(), "now": now.UnixMilli(), "runs": list, "earlier": earlier})
		return
	}
	if len(list) == 0 {
		http.Error(w, "找不到运行记录", 404)
		return
	}
	common.WriteJSON(w, list[0])
}
