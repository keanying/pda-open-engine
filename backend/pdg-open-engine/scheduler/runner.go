/**
 * [INPUT]: 本环境的并发名额、取消表、服务端工作区快照、依赖计划、进程上下文、持久化运行记录和可选 DLC 客户端。通过 zerolog 记录进度。logging.Outcome 区分终态级别。
 * [OUTPUT]: 按节点和尝试次数区分云端回执。区分排队和实际运行。只调度已就绪的节点。实例终态落库后刷新基线消息。收集进度、停止和重试回执。
 * [POS]: PDG 手动、定时、重跑与补数共用已领取计划的执行过程。只有协调循环写实例。工作协程不直接修改节点。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/logging"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

func (r *Runner) Launch(p domain.Project, req Request, s domain.Schedule, at time.Time, scheduled bool) (string, error) {
	plan, err := r.Build(p, req, s, at, scheduled)
	if err != nil {
		if !scheduled {
			return "", err
		}
		// 周期任务的预检失败也要有可追溯的实例，避免从运维列表消失。
		v := Instance{zone: r.Zone, Environment: r.stage, ID: domain.NewID(), Workspace: p.ID, Revision: p.Revision, OpsRevision: p.OpsRevision, Mode: r.Mode, Target: s.Target, Name: s.Name, Trigger: "schedule", Planned: at.Format(time.RFC3339), Timezone: at.Location().String(), Schedule: s.ID, Start: time.Now().UnixMilli(), Order: []string{}, Nodes: map[string]*node{}}
		v.finishWaiting("failed", err.Error())
		claimed, saveErr := r.journal.claim(r.ctx, &v, s.Concurrency)
		if !claimed {
			return "", saveErr
		}
		r.RefreshNotices()
		return v.ID, saveErr
	}
	claimed, err := r.journal.claim(r.ctx, &plan.Instance, s.Concurrency)
	if err != nil {
		if errors.Is(err, errBusy) || errors.Is(err, errFull) || errors.Is(err, errPlanChanged) {
			return "", err
		}
		log.Error().Err(err).Str("stage", r.stage).Str("run_id", plan.ID).Msg("PDG 无法保存实例")
		return "", errors.New("运行记录写入失败，未派发任务")
	}
	if !claimed {
		return "", nil
	}
	r.execute(plan)
	return plan.ID, nil
}

func (r *Runner) execute(plan *plan) {
	if plan.End != 0 {
		return
	}
	key := plan.ID
	ctx, cancel := context.WithCancel(r.ctx)
	log.Info().Str("stage", r.stage).Str("run_id", key).Str("workspace", plan.Workspace).Int("revision", plan.Revision).
		Str("mode", r.Mode).Int("nodes", len(plan.Order)).Msg("PDG 开始实例")
	r.cancels.Store(key, cancel)
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer r.cancels.Delete(key)
		defer cancel()
		r.run(ctx, plan)
	}()
}

type change struct {
	id      string
	event   execution.Event
	attempt int
	done    bool
	err     error
}

func (r *Runner) runStep(ctx context.Context, k string, job step, policy domain.Schedule, updates chan<- change) {
	var err error
	defer func() { updates <- change{id: k, done: true, err: err} }()
	report := func(e execution.Event) { updates <- change{id: k, event: e} }
	for attempt := 1; ; attempt++ {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return
		case r.slots <- struct{}{}:
		}
		if attempt > 1 {
			updates <- change{id: k, attempt: attempt, event: execution.Event{Message: fmt.Sprintf("第 %d 次尝试", attempt)}}
		}
		if r.Cloud == nil {
			select {
			case <-ctx.Done():
				err = ctx.Err()
			case <-time.After(r.previewDelay):
				err = job.issue
			}
		} else {
			_, err = r.Cloud.Run(ctx, job.sql, 0, report)
		}
		<-r.slots
		// 只重试已确认失败的只读查询。写入、校验错误、未确认的提交都不重放。
		if !job.readonly || !errors.Is(err, execution.ErrFailed) || attempt > policy.Retries {
			return
		}
		report(execution.Event{Message: "本次查询失败，等待重试"})
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return
		case <-time.After(time.Duration(policy.RetryMinutes) * time.Minute):
		}
	}
}

func (v *Instance) update(c change) {
	n := v.Nodes[c.id]
	// 新一轮提交失败时，不能把上一轮的回执当成本轮待核对的任务。
	if c.attempt > n.Attempt {
		if n.TaskID != "" {
			v.nodeNote(n, "INFO", fmt.Sprintf("第 %d 次回执 · 任务 %s · 批次 %s · 请求 %s", n.Attempt, n.TaskID, n.BatchID, n.RequestID))
		}
		n.Attempt = c.attempt
		n.TaskID, n.BatchID, n.RequestID = "", "", ""
	}
	if c.event.BatchID != "" {
		n.BatchID = c.event.BatchID
	}
	if c.event.TaskID != "" {
		n.TaskID = c.event.TaskID
	}
	if c.event.RequestID != "" {
		n.RequestID = c.event.RequestID
	}
	if !c.done {
		v.nodeNote(n, "INFO", c.event.Message)
		return
	}
	defer func() {
		logging.Outcome(n.Status).Str("stage", v.Environment).Str("run_id", v.ID).Str("node_id", n.ID).
			Int("attempt", n.Attempt).Msg("PDG 节点进度")
	}()
	n.End = time.Now().UnixMilli()
	if c.err == nil {
		n.Status = "success"
		v.nodeNote(n, "INFO", "成功")
		return
	}
	n.Status = "failed"
	n.Error = c.err.Error()
	switch {
	case errors.Is(c.err, execution.ErrUncertain):
		n.Status = "unknown"
	case errors.Is(c.err, context.Canceled), errors.Is(c.err, execution.ErrCanceled):
		n.Status = "stopped"
		n.Error = "已停止"
	case errors.Is(c.err, context.DeadlineExceeded):
		n.Error = "运行超时"
	}
	v.nodeNote(n, "ERROR", n.Error)
}

func (r *Runner) run(parent context.Context, p *plan) {
	v := &p.Instance
	timeout := p.policy.Timeout
	if timeout == 0 {
		timeout = 240
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeout)*time.Minute)
	defer cancel()
	queued := p.policy.Concurrency == "queue"
	updates := make(chan change, 32)
	active := 0
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	failedStorage := false
	abort := func(err error) {
		if !failedStorage {
			log.Error().Err(err).Str("stage", r.stage).Str("run_id", v.ID).Msg("PDG 无法更新实例")
		}
		failedStorage = true
		cancel()
	}
	pulse := func() {
		stop, ready, err := r.journal.pulse(v, queued)
		if err != nil {
			abort(err)
			return
		}
		if stop {
			cancel()
		}
		queued = !ready
		v.Queued = queued
	}
	pulse()
	canceled := ctx.Done()
	for {
		// 每轮均按原节点顺序扫描。倒序存储的依赖也要传递跳过状态。
		changed := false
		var dispatch []string
		if !queued && ctx.Err() == nil {
			for again := true; again; {
				again = false
				for _, key := range v.Order {
					n := v.Nodes[key]
					if n.Status != "waiting" {
						continue
					}
					ready, blocked := v.readiness(n)
					if blocked {
						n.Status, n.Error, n.End = "skipped", "上游任务未成功", time.Now().UnixMilli()
						v.nodeNote(n, "WARN", "上游未成功，已跳过")
						again, changed = true, true
					} else if ready && active < 4 {
						n.Status, n.Start, n.Attempt = "running", time.Now().UnixMilli(), 1
						text := "开始"
						if p.steps[key].dates != "" {
							text += " · " + p.steps[key].dates
						}
						v.nodeNote(n, "INFO", text)
						active++
						changed = true
						dispatch = append(dispatch, key)
					}
				}
			}
		}
		if active == 0 && (!queued || ctx.Err() != nil) {
			break
		}
		if changed {
			if err := r.journal.write(v); err != nil {
				abort(err)
			}
		}
		// 先记下准备派发的节点。再次核对执行权和其他进程发来的停止指令。
		if len(dispatch) > 0 {
			pulse()
			for _, key := range dispatch {
				if ctx.Err() != nil {
					v.update(change{id: key, done: true, err: ctx.Err()})
					active--
					continue
				}
				go r.runStep(ctx, key, p.steps[key], p.policy, updates)
			}
			if active == 0 {
				break
			}
		}
		select {
		case c := <-updates:
			v.update(c)
			if c.done {
				active--
			}
			if err := r.journal.write(v); err != nil {
				abort(err)
			}
		case <-ticker.C:
			pulse()
		case <-canceled:
			canceled = nil
		}
	}
	v.Status, v.End, v.Queued = "success", time.Now().UnixMilli(), false
	if ctx.Err() != nil {
		for _, n := range v.Nodes {
			if n.Status == "waiting" || n.Status == "running" {
				v.finishWaiting("stopped", "实例已停止，未派发的节点不再运行")
				break
			}
		}
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		v.Status = "failed"
		v.note("ERROR", "实例超时")
	}
	for _, n := range v.Nodes {
		if n.Status == "failed" {
			v.Status = "failed"
		}
		if n.Status == "stopped" && v.Status == "success" {
			v.Status = "stopped"
		}
		if n.Status == "unknown" {
			v.Status = "unknown"
			break
		}
	}
	if failedStorage {
		v.Status = "unknown"
	}
	status := map[string]string{"success": "成功", "failed": "失败", "stopped": "已停止", "unknown": "待核对"}
	level := "INFO"
	if v.Status != "success" {
		level = "WARN"
	}
	logging.Outcome(v.Status).Str("stage", r.stage).Str("run_id", v.ID).Int64("elapsed_ms", v.End-v.Start).Msg("PDG 结束实例")
	v.note(level, strings.Join([]string{"实例结束", status[v.Status]}, " · "))
	if err := r.journal.write(v); err != nil {
		abort(err)
	} else if v.baselineEligible() {
		r.RefreshNotices()
	}
}
