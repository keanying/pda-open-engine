/**
 * [INPUT]: 配置、元数据目录、执行上下文和可选的 DLC。
 * [OUTPUT]: Start 拉起调度。按工作区读取、停止实例并查询基线。
 * [POS]: HTTP 层只调用 Runner。共享业务库由宿主关闭。离线运行结束后释放 runs.db。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/repository"
)

type Runner struct {
	ctx          context.Context
	wg           sync.WaitGroup
	store        *repository.Catalog
	journal      *journal
	Cloud        *execution.DLC
	Mode         string
	Scheduled    bool
	Zone         *time.Location
	cancels      sync.Map
	slots        chan struct{}
	previewDelay time.Duration
}

func Start(ctx context.Context, c execution.Config, s *repository.Catalog) (*Runner, error) {
	o := c.PDG
	r := &Runner{ctx: ctx, store: s, Mode: "preview", Scheduled: o.Scheduler, slots: make(chan struct{}, 8), previewDelay: 250 * time.Millisecond}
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
	r.journal, err = openJournal(s.Dir, r.Zone, s.DB)
	if err != nil {
		return nil, fmt.Errorf("无法打开运行记录 %w", err)
	}

	if o.Scheduler {
		r.wg.Add(1)
		go r.scheduleLoop()
	}
	return r, nil
}
func (r *Runner) Current() (domain.Project, error) {
	rows, err := repository.ReadCatalog(r.store.DB, r.store.Runtime)
	if err != nil {
		return domain.Project{}, errors.New("工作区读取失败")
	}
	return domain.ActiveWorkspace(rows), nil
}

// Wait 等待已启动的协程退出。常驻调度先由进程取消。
func (r *Runner) Wait() { r.wg.Wait() }

func (r *Runner) Close() error { r.Wait(); return r.journal.db.Close() }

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
