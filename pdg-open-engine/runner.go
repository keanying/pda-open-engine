/**
 * [INPUT]: 服务端工作区快照、依赖计划、进程上下文、持久化运行记录和可选 DLC 与 Oceanus 客户端。
 * [OUTPUT]: 记录实例和节点的生命周期。 只调度已就绪的节点。收集并发进度、停止、超时和可安全重试的查询失败。
 * [POS]: PDG 手动与定时入口共享。只有协调循环写实例。工作协程不直接修改节点。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/keanying/pda-open-engine/common-open-engine/execution"
)

type runner struct {
	ctx          context.Context
	wg           sync.WaitGroup
	store        *store
	journal      *journal
	cloud        *execution.DLC
	oceanus      streamClient
	mode         string
	scheduled    bool
	zone         *time.Location
	cancels      sync.Map
	slots        chan struct{}
	previewDelay time.Duration
}

func (s *store) start(ctx context.Context, c execution.Config) error {
	o := c.PDG
	r := &runner{ctx: ctx, store: s, mode: "preview", scheduled: o.Scheduler, slots: make(chan struct{}, 8), previewDelay: 250 * time.Millisecond}
	if o.Timezone == "" {
		o.Timezone = "Asia/Shanghai"
	}
	zone, err := time.LoadLocation(o.Timezone)
	if err != nil || o.Timezone == "Local" {
		return errors.New("PDG 时区无效")
	}
	r.zone = zone
	switch o.Mode {
	case "", "preview":
	case "dlc":
		r.cloud, err = o.DLC.Connect()
		if err != nil {
			return err
		}
		r.mode = "dlc"
	default:
		return errors.New("PDG mode 仅支持 preview 或 dlc")
	}
	if o.Oceanus.Enabled {
		oceanus, err := o.Oceanus.Connect(s.runtime)
		if err != nil {
			return err
		}
		r.oceanus = oceanus
	}
	r.journal, err = openJournal(s.dir, r.zone)
	if err != nil {
		return fmt.Errorf("无法打开运行记录 %w", err)
	}
	s.runner = r
	if o.Scheduler {
		r.wg.Add(1)
		go r.scheduleLoop()
	}
	return nil
}

func (s *store) wait() {
	if s.db != nil {
		defer s.db.Close()
	}
	if s.runner == nil {
		return
	}
	s.runner.wg.Wait()
	if err := s.runner.journal.db.Close(); err != nil {
		log.Print("PDG 运行记录关闭失败", err)
	}
}

func (r *runner) current() (project, error) {
	rows, err := readCatalog(r.store.db, r.store.runtime)
	if err != nil {
		return project{}, errors.New("工作区读取失败")
	}
	return activeWorkspace(rows), nil
}

func (r *runner) launch(p project, req runRequest, s schedule, at time.Time, scheduled bool) (string, error) {
	plan, err := r.build(p, req, s, at, scheduled)
	if err != nil {
		if !scheduled {
			return "", err
		}
		// 周期任务的预检失败也要有可追溯的实例，避免从运维列表消失。
		v := instance{zone: r.zone, ID: id(), Workspace: p.ID, Revision: p.Revision, Mode: r.mode, Target: s.Target, Name: s.Name, Trigger: "schedule", Planned: at.Format(time.RFC3339), Schedule: s.ID, Start: time.Now().UnixMilli(), Order: []string{}, Nodes: map[string]*node{}}
		v.finishWaiting("failed", err.Error())
		_, saveErr := r.journal.claim(r.ctx, &v, s.Concurrency)
		return v.ID, saveErr
	}
	claimed, err := r.journal.claim(r.ctx, &plan.instance, s.Concurrency)
	if err != nil {
		if errors.Is(err, errBusy) || errors.Is(err, errFull) {
			return "", err
		}
		log.Printf("PDG 无法保存实例 %s %v", plan.ID, err)
		return "", errors.New("运行记录写入失败，未派发任务")
	}
	if !claimed {
		return "", nil
	}
	key := plan.ID
	if plan.End != 0 {
		return key, nil
	}
	ctx, cancel := context.WithCancel(r.ctx)
	log.Printf("PDG 开始实例=%s 工作区=%q 版本=%d 模式=%s 节点=%d", key, p.ID, p.Revision, r.mode, len(plan.Order))
	r.cancels.Store(key, cancel)
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer r.cancels.Delete(key)
		defer cancel()
		r.run(ctx, plan)
	}()
	return key, nil
}

type change struct {
	id      string
	event   execution.Event
	attempt int
	done    bool
	err     error
}

func (r *runner) runStep(ctx context.Context, k string, job step, policy schedule, updates chan<- change) {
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
		if r.cloud == nil {
			select {
			case <-ctx.Done():
				err = ctx.Err()
			case <-time.After(r.previewDelay):
				err = job.issue
			}
		} else {
			_, err = r.cloud.Run(ctx, job.sql, 0, report)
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

func (v *instance) update(c change) {
	n := v.Nodes[c.id]
	if c.event.BatchID != "" {
		n.BatchID = c.event.BatchID
	}
	if c.event.TaskID != "" {
		n.TaskID = c.event.TaskID
	}
	if c.event.RequestID != "" {
		n.RequestID = c.event.RequestID
	}
	if c.attempt > 0 {
		n.Attempt = c.attempt
	}
	if !c.done {
		v.note("INFO", n.Name+" · "+c.event.Message)
		return
	}
	defer func() { log.Printf("PDG 实例=%s 节点=%q 状态=%s 次数=%d", v.ID, n.ID, n.Status, n.Attempt) }()
	n.End = time.Now().UnixMilli()
	if c.err == nil {
		n.Status = "success"
		v.note("INFO", n.Name+" · 成功")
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
	v.note("ERROR", n.Name+" · "+n.Error)
}

func (r *runner) run(parent context.Context, p *plan) {
	v := &p.instance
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
			log.Printf("PDG 无法更新实例 %s %v", v.ID, err)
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
						v.note("WARN", n.Name+" · 上游未成功，已跳过")
						again, changed = true, true
					} else if ready && active < 4 {
						n.Status, n.Start, n.Attempt = "running", time.Now().UnixMilli(), 1
						text := n.Name + " · 开始"
						if p.steps[key].dates != "" {
							text += " · " + p.steps[key].dates
						}
						v.note("INFO", text)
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
	v.Status, v.End = "success", time.Now().UnixMilli()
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
	log.Printf("PDG 结束实例=%s 状态=%s 耗时=%dms", v.ID, v.Status, v.End-v.Start)
	v.note(level, strings.Join([]string{"实例结束", status[v.Status]}, " · "))
	if err := r.journal.write(v); err != nil {
		abort(err)
	}
}
