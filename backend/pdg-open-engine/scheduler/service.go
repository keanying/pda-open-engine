/**
 * [INPUT]: 指标调度回调、配置、元数据目录、执行上下文和可选的 DLC。
 * [OUTPUT]: Start 为每个启用环境创建调度器，隔离并发、取消、时区、历史和执行器。基线时钟独立于任务派发开关。
 * [POS]: HTTP 层只调用 Runner。共享业务库由宿主关闭。离线运行结束后释放 runs.db。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"errors"
	"fmt"
	common "pda-open-engine/backend/common-open-engine"
	"sync"
	"time"

	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

type Runner struct {
	metricTick   common.MetricTick
	metricSlot   chan struct{}
	stage        string
	ctx          context.Context
	wg           sync.WaitGroup
	store        *repository.Catalog
	journal      *journal
	environments map[string]*Runner
	Cloud        *execution.DLC
	Mode         string
	Scheduled    bool
	Zone         *time.Location
	noticeMu     sync.Mutex
	clocks       sync.WaitGroup
	stopClocks   context.CancelFunc
	cancels      sync.Map
	slots        chan struct{}
	previewDelay time.Duration
}

func Start(ctx context.Context, c execution.Config, s *repository.Catalog) (*Runner, error) {
	return StartWithMetrics(ctx, c, s, nil)
}
func StartWithMetrics(ctx context.Context, c execution.Config, s *repository.Catalog, tick common.MetricTick) (*Runner, error) {
	// 先完成全部配置检查，再启动派发。启动失败时不会遗留后台循环。
	c.PDG.Runtime, c.PDG.Environments = s.Runtime, s.Stages
	all := make(map[string]*Runner, len(s.Stages))
	for _, stage := range s.Stages {
		r, err := newRunner(ctx, c.ForStage(stage), s)
		if err != nil {
			return nil, fmt.Errorf("PDG %s: %w", stage, err)
		}
		r.metricTick = tick
		r.metricSlot = make(chan struct{}, 1)
		all[stage] = r
	}
	root := all[s.Runtime]
	if root == nil {
		return nil, errors.New("默认执行环境未启用")
	}
	root.environments = all
	// MySQL 使用独立的环境库。SQLite 共用单连接离线文件，工作区标识带环境后缀。
	if !s.DB.IsMySQL() {
		j, err := openJournal(s.Dir, root.Zone, s.DB)
		if err != nil {
			return nil, fmt.Errorf("无法打开运行记录 %w", err)
		}
		for _, r := range all {
			r.journal = &journal{j.db, r.Zone}
		}
	}
	clockContext, stop := context.WithCancel(ctx)
	root.stopClocks = stop
	for _, stage := range s.Stages {
		r := all[stage]
		root.clocks.Go(func() { r.observeNotices(clockContext) })
		if r.Scheduled {
			r.wg.Add(1)
			go r.scheduleLoop()
		}
	}
	return root, nil
}

func newRunner(ctx context.Context, c execution.Config, s *repository.Catalog) (*Runner, error) {
	o := c.PDG
	r := &Runner{stage: o.Runtime, ctx: ctx, store: s, Mode: "preview", Scheduled: o.Scheduler, slots: make(chan struct{}, 8), previewDelay: 250 * time.Millisecond}
	if o.Timezone == "" {
		o.Timezone = "Asia/Shanghai"
	}
	zone, err := time.LoadLocation(o.Timezone)
	if err != nil || o.Timezone == "Local" {
		return nil, errors.New("PDG 时区无效")
	}
	r.Zone = zone
	switch o.Mode {
	case "", "preview":
	case "dlc":
		r.Cloud, err = o.DLC.Connect()
		if err != nil {
			return nil, err
		}
		r.Mode = "dlc"
	default:
		return nil, errors.New("PDG mode 仅支持 preview 或 dlc")
	}
	if s.DB.IsMySQL() {
		db, err := s.DB.In(o.Runtime)
		if err != nil {
			return nil, err
		}
		r.journal = &journal{db, zone}
	}
	return r, nil
}

func (r *Runner) Current() (domain.Project, error) {
	rows, err := repository.ReadCatalog(r.store.DB, r.stage)
	if err != nil {
		return domain.Project{}, errors.New("工作区读取失败")
	}
	return domain.ActiveWorkspace(rows), nil
}

// Wait 等待已启动的协程退出。常驻调度先由进程取消。
func (r *Runner) Wait() {
	r.wg.Wait()
	for _, child := range r.environments {
		if child != r {
			child.wg.Wait()
		}
	}
}

// ForStage 由已校验的工作区环境选择实例。离线实例沿用工作区标识隔离。
func (r *Runner) ForStage(stage string) (*Runner, error) {
	if stage == r.stage {
		return r, nil
	}
	child, ok := r.environments[stage]
	if !ok {
		return nil, errors.New("运行环境未启用")
	}
	return child, nil
}

func (r *Runner) Close() error {
	if r.stopClocks != nil {
		r.stopClocks()
		r.clocks.Wait()
	}
	r.Wait()
	return r.journal.db.Close()
}

func (r *Runner) Cancel(space, key string) error {
	if err := r.journal.cancel(space, key); err != nil {
		return err
	}
	if cancel, ok := r.cancels.Load(key); ok {
		cancel.(context.CancelFunc)()
	}
	return nil
}

func (r *Runner) List(space, key string) ([]Instance, error) { return r.journal.list(space, key) }

func (r *Runner) Earlier(space string, at time.Time) ([]Outcome, error) {
	return r.journal.earlier(space, r.Mode, at)
}
