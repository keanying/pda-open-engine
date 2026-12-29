/**
 * [INPUT]: 当前环境的已提交 Flink 任务、服务端云作业绑定和独占锁。
 * [OUTPUT]: 提供离线校验、启动、查态、停止、暂停和恢复，保存配置版本与回执。
 * [POS]: 先在元数据库中占用操作，再释放事务调用云端。中断后必须先核对状态。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"

	common "github.com/keanying/pda-open-engine/common-open-engine"
	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

type streamClient interface {
	Bound(string) bool
	Execute(context.Context, execution.Flink, string, execution.Receipt) (execution.Receipt, error)
}

type streamRecord struct {
	execution.Receipt
	Revision int    `json:"revision"`
	Action   string `json:"action"`
	Updated  int64  `json:"updated"`
}

func (s *store) streamRoutes(mux *http.ServeMux) {
	path := "/workspace/{id}/streams/{task}"
	mux.HandleFunc("GET "+path, s.stream)
	mux.HandleFunc("POST "+path, s.stream)
}

func (s *store) streamView(w http.ResponseWriter, stage string, t task, p project, v streamRecord, checked bool) {
	client := s.runner.oceanus
	common.WriteJSON(w, map[string]any{
		"enabled": client != nil, "bound": client != nil && client.Bound(t.ID), "active": s.runtime == stage,
		"revision": p.Revision, "checked": checked, "last": v,
	})
}

func readStream(tx *sql.Tx, stage, k string) (streamRecord, error) {
	var raw []byte
	var v streamRecord
	err := tx.QueryRow("SELECT request FROM streams WHERE stage=? AND task=?", stage, k).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	return v, json.Unmarshal(raw, &v)
}

func writeStream(tx *sql.Tx, stage, k, user string, v streamRecord) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT OR REPLACE INTO streams(stage,task,job,revision,action,state,version,request,updated) VALUES(?,?,?,?,?,?,?,?,?)",
		stage, k, v.Job, v.Revision, v.Action, v.State, v.Version, raw, v.Updated)
	if err == nil {
		err = audit(tx, user, stage, k, "oceanus."+v.Action, string(raw))
	}
	return err
}

func specFor(t task, at time.Time) (execution.Flink, error) {
	job := execution.Flink{Task: t.ID, Jar: t.Type == "flink_jar"}
	if len(t.DependsOn) > 0 {
		return job, errors.New("独立实时作业不支持批任务上游，请先解除依赖")
	}
	if job.Jar {
		if !jarClass.MatchString(t.Jar.MainClass) || !jarFile.MatchString(t.Jar.URI) {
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

func (s *store) stream(w http.ResponseWriter, r *http.Request) {
	stage, k := s.stage(r), r.PathValue("task")
	if !slices.Contains(s.stages, stage) {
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
	tx, err := s.transaction(r.Context(), live)
	if err != nil {
		http.Error(w, "元数据存储忙", 503)
		return
	}
	defer tx.Rollback()
	p, err := head(tx, stage)
	if err != nil || p.ID != r.PathValue("id") {
		http.Error(w, "当前工作区无效", 409)
		return
	}
	var t task
	if json.Unmarshal(assets(p.Workspace)[k], &t) != nil || t.Type != "flink_jar" && (t.Type != "sql" || t.Engine != "flink") {
		http.Error(w, "请先提交 Flink SQL 或 Flink JAR 任务", 422)
		return
	}
	prior, err := readStream(tx, stage, k)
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
	if in.Action != "status" && stage == s.stages[0] {
		locks, err := readLeases(tx, p.ID, stage, time.Now().UnixMilli())
		if err != nil {
			http.Error(w, "无法读取锁", 503)
			return
		}
		if held, ok := locks[k]; ok && (held.Owner != actor(r).ID || held.session != actor(r).Session) {
			http.Error(w, "任务正在由其他人编辑", 423)
			return
		}
	}
	client := s.runner.oceanus
	spec := execution.Flink{Task: k, Jar: t.Type == "flink_jar"}
	if in.Action == "start" || in.Action == "check" {
		spec, err = specFor(t, time.Now().In(s.runner.zone))
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	if !live {
		if client != nil && client.Bound(k) && stage == s.runtime {
			if _, err = client.Execute(r.Context(), spec, "check", prior.Receipt); err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
		}
		s.streamView(w, stage, t, p, prior, true)
		return
	}
	if client == nil || !client.Bound(k) || stage != s.runtime {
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
		var original []byte
		if err := tx.QueryRow("SELECT body FROM versions WHERE stage=? AND space=? AND revision=?", stage, p.ID, prior.Revision).Scan(&original); err != nil || !sameJSON(assets(original)[k], assets(p.Workspace)[k]) {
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
	if writeStream(tx, stage, k, user, claim) != nil || tx.Commit() != nil {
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
		log.Printf("PDG Oceanus 记录回执失败 环境=%s 任务=%q 操作=%s", stage, k, in.Action)
		http.Error(w, "操作结果待核对，请勿重复下发", 503)
		return
	}
	log.Printf("PDG Oceanus 环境=%s 任务=%q 操作=%s 状态=%s 云版本=%d 请求=%q", stage, k, in.Action, claim.State, claim.Version, claim.Request)
	if callErr != nil {
		http.Error(w, callErr.Error(), 422)
		return
	}
	s.streamView(w, stage, t, p, claim, false)
}

func (s *store) finishStream(stage, k, user string, v streamRecord, claimAt int64) error {
	// 请求在下发后断开时仍要落库，以便下次查态。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := s.transaction(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	claim, err := readStream(tx, stage, k)
	if err != nil {
		return err
	}
	if claim.State != "dispatching" || claim.Updated != claimAt {
		return fmt.Errorf("操作已被接管")
	}
	if err := writeStream(tx, stage, k, user, v); err != nil {
		return err
	}
	return tx.Commit()
}
