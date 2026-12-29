/**
 * [INPUT]: domain 的 Cron 规则、当前发布版本和服务端时钟。
 * [OUTPUT]: 在整分钟派发运行环境的周期任务。校验当前执行模式。
 * [POS]: 周期与手动请求共用调度器。journal 按逻辑分钟去重。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"errors"
	"time"

	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
	"github.com/rs/zerolog/log"
)

func (r *Runner) scheduleLoop() {
	defer r.wg.Done()
	for {
		next := time.Now().Truncate(time.Minute).Add(time.Minute)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			// 定时器的时间戳存在亚毫秒舍入。用预定分钟，避免把 00 秒误记到上一分钟。
			if err := r.fire(next); err != nil {
				log.Error().Err(err).Msg("PDG 定时派发失败")
			}
		}
	}
}

func (r *Runner) fire(at time.Time) error {
	at = at.Truncate(time.Minute)
	p, err := r.Current()
	if err != nil {
		return err
	}
	list, err := domain.ReadSchedules(p.Ops)
	if err != nil {
		return err
	}
	var failed []error
	for _, s := range list {
		if !s.Enabled || (s.Execution == "dlc") != (r.Cloud != nil) {
			continue
		}
		parsed, err := s.Parse()
		if err != nil {
			failed = append(failed, err)
			continue
		}
		if !parsed.Matches(at) {
			continue
		}
		_, err = r.Launch(p, Request{Revision: p.Revision, Target: s.Target}, s, at.In(parsed.Zone), true)
		if err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

// 网页显示的模式决定新计划可以使用的执行器。保留旧配置，切换模式后须明确保存。
func (r *Runner) CheckMode(p domain.Project, next []byte) error {
	before, err := domain.ReadSchedules(p.Ops)
	if err != nil {
		return err
	}
	old := map[string]domain.Schedule{}
	for _, v := range before {
		old[v.ID] = v
	}
	after, err := domain.ReadSchedules(next)
	if err != nil {
		return err
	}
	for _, v := range after {
		if old[v.ID] == v {
			continue
		}
		if (v.Execution == "dlc") != (r.Cloud != nil) {
			return errors.New("调度执行方式与当前服务不一致，请重新确认")
		}
		if v.Enabled && r.Cloud != nil {
			rule, err := v.Parse()
			if err != nil {
				return err
			}
			if _, err = r.Build(p, Request{Target: v.Target}, v, time.Now().In(rule.Zone), true); err != nil {
				return err
			}
		}
	}
	return nil
}
