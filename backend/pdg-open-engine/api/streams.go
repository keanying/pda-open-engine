/**
 * [INPUT]: repository 的提交快照和作业回执。当前环境的已提交 Flink 任务、分环境云作业绑定与时区、编辑锁和上线锁。日志使用 zerolog。
 * [OUTPUT]: 提供离线校验、启动、查态、停止、暂停和恢复，保存配置版本与回执。
 * [POS]: 先在元数据库中占用操作，再释放事务调用云端。中断后必须先核对状态。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

type streamClient interface {
	Bound(string) bool
	Execute(context.Context, execution.Flink, string, execution.Receipt) (execution.Receipt, error)
}

func (s *Workspace) streamRoutes(mux *http.ServeMux) {
	path := "/workspace/{id}/streams/{task}"
	mux.HandleFunc("GET "+path, s.stream)
	mux.HandleFunc("POST "+path, s.stream)
}

func (s *Workspace) streamView(w http.ResponseWriter, stage string, t domain.Task, p domain.Project, v repository.StreamRecord, checked bool) {
	client := s.oceanus[stage]
	common.WriteJSON(w, map[string]any{
		"enabled": client != nil, "bound": client != nil && client.Bound(t.ID), "active": client != nil,
		"revision": p.Revision, "checked": checked, "last": v,
	})
}

func specFor(t domain.Task, at time.Time) (execution.Flink, error) {
	job := execution.Flink{Task: t.ID, Jar: t.Type == "flink_jar"}
	if len(t.DependsOn) > 0 {
		return job, errors.New("独立实时作业不支持批任务上游，请先解除依赖")
	}
	if job.Jar {
		if !domain.JarClass.MatchString(t.Jar.MainClass) || !domain.JarFile.MatchString(t.Jar.URI) {
			return job, errors.New("请检查 JAR 地址与入口类")
		}
		job.URI, job.MainClass, job.Args = t.Jar.URI, t.Jar.MainClass, t.Jar.Args
		return job, nil
	}
	vars, err := execution.ResolveParameters(at, t.Parameters)
	if err == nil {
		job.SQL, err = execution.FlinkSQL(t.Code, vars)
	}
	return job, err
}

func (s *Workspace) stream(w http.ResponseWriter, r *http.Request) {
	stage, k := s.stage(r), r.PathValue("task")
	if !slices.Contains(s.Stages, stage) {
		http.Error(w, "未启用该环境", 404)
		return
	}
	var in struct {
		Action   string
		Revision int
	}
	if r.Method == "POST" {
		if !decode(w, r, &in) {
			return
		}
		if !slices.Contains([]string{"check", "start", "status", "stop", "pause", "resume"}, in.Action) {
			http.Error(w, "不支持该操作", 422)
			return
		}
		if !s.operator(r, stage) {
			http.Error(w, "当前身份没有执行权限", 403)
			return
		}
	}
	live := in.Action != "" && in.Action != "check"
	tx, err := s.Transaction(r.Context(), live)
	if err != nil {
		http.Error(w, "元数据存储忙", 503)
		return
	}
	defer tx.Rollback()
	p, err := repository.Head(tx, stage)
	if err != nil || p.ID != r.PathValue("id") {
		http.Error(w, "当前工作区无效", 409)
		return
	}
	var t domain.Task
	if json.Unmarshal(domain.Assets(p.Workspace)[k], &t) != nil || t.Type != "flink_jar" && (t.Type != "sql" || t.Engine != "flink") {
		http.Error(w, "请先提交 Flink SQL 或 Flink JAR 任务", 422)
		return
	}
	prior, err := repository.ReadStream(tx, stage, k)
	if err != nil {
		http.Error(w, "作业回执读取失败", 503)
		return
	}
	if in.Action == "" {
		s.streamView(w, stage, t, p, prior, false)
		return
	}
	if p.Revision != in.Revision {
		http.Error(w, "当前版本已变化，请刷新", 409)
		return
	}
	if in.Action != "status" && stage == s.Stages[0] {
		locks, err := repository.ReadLeases(tx, p.ID, stage, time.Now().UnixMilli())
		if err != nil {
			http.Error(w, "无法读取锁", 503)
			return
		}
		if v := locks[k]; v.ReleaseID != "" {
			http.Error(w, releaseLocked(v).Error(), http.StatusLocked)
			return
		}
		if held, ok := locks[k]; ok && (held.Owner != actor(r).ID || held.Session != actor(r).Session) {
			http.Error(w, "任务正在由其他人编辑", 423)
			return
		}
	}
	client := s.oceanus[stage]
	spec := execution.Flink{Task: k, Jar: t.Type == "flink_jar"}
	if in.Action == "start" || in.Action == "check" {
		runner, err := s.runner.ForStage(stage)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		spec, err = specFor(t, time.Now().In(runner.Zone))
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	if !live {
		if client != nil && client.Bound(k) {
			if _, err = client.Execute(r.Context(), spec, "check", prior.Receipt); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
		}
		s.streamView(w, stage, t, p, prior, true)
		return
	}
	if client == nil || !client.Bound(k) {
		http.Error(w, "当前环境未启用此任务的 Oceanus 执行", 403)
		return
	}
	now := time.Now()
	if prior.State == "dispatching" && now.UnixMilli()-prior.Updated < 60000 {
		http.Error(w, "正在下发操作，请稍后刷新", 409)
		return
	}
	if in.Action != "status" && slices.Contains([]string{"starting", "stopping", "pausing", "dispatching", "uncertain", "changing", "mismatch"}, prior.State) {
		http.Error(w, "上次操作尚待核对，请先查询状态", 409)
		return
	}
	if in.Action == "resume" && prior.Revision != p.Revision {
		// 无关任务的提交不影响暂停作业。恢复仅允许原始任务内容匹配时进行。
		original, err := repository.VersionBody(tx, stage, p.ID, prior.Revision)
		if err != nil || !domain.SameJSON(domain.Assets(original)[k], domain.Assets(p.Workspace)[k]) {
			http.Error(w, "任务版本已变化，请核对原作业", 409)
			return
		}
	}
	claim := prior
	claim.Action, claim.State, claim.Updated = in.Action, "dispatching", now.UnixMilli()
	if in.Action == "start" {
		claim.Revision = p.Revision
	}
	user := actor(r).ID
	if repository.WriteStream(tx, stage, k, user, claim) != nil || tx.Commit() != nil {
		http.Error(w, "未取得执行权", 503)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	receipt, callErr := client.Execute(ctx, spec, in.Action, prior.Receipt)
	if callErr != nil && receipt.State == prior.State && receipt.Request == prior.Request {
		// 查态失败不能清除既有的未决标记。
		claim = prior
		claim.Action = in.Action
	} else {
		claim.Receipt = receipt
		if callErr != nil && receipt.Version == prior.Version {
			claim.Revision = prior.Revision
		}
	}
	claim.Updated = time.Now().UnixMilli()
	if err := s.finishStream(stage, k, user, claim, now.UnixMilli()); err != nil {
		log.Ctx(r.Context()).Error().Str("stage", stage).Str("task_id", k).Str("action", in.Action).Msg("PDG Oceanus 记录回执失败")
		http.Error(w, "操作结果待核对，请勿重复下发", 503)
		return
	}
	log.Ctx(r.Context()).Info().Str("stage", stage).Str("task_id", k).Str("action", in.Action).
		Str("status", claim.State).Uint64("version", claim.Version).Str("cloud_request_id", claim.Request).Msg("PDG Oceanus 作业操作")
	if callErr != nil {
		http.Error(w, callErr.Error(), 422)
		return
	}
	s.streamView(w, stage, t, p, claim, false)
}

func (s *Workspace) finishStream(stage, k, user string, v repository.StreamRecord, claimAt int64) error {
	// 请求在下发后断开时仍要落库，以便下次查态。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := s.Transaction(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	claim, err := repository.ReadStream(tx, stage, k)
	if err != nil {
		return err
	}
	if claim.State != "dispatching" || claim.Updated != claimAt {
		return fmt.Errorf("操作已被接管")
	}
	if err := repository.WriteStream(tx, stage, k, user, v); err != nil {
		return err
	}
	return tx.Commit()
}
