/**
 * [INPUT]: domain 的 Cron 规则、当前发布版本和服务端时钟。
 * [OUTPUT]: 按环境和执行模式派发。读取与领取之间发生发布时，重新核对一次本分钟计划。
 * [POS]: 周期与手动请求共用调度器。journal 按逻辑分钟去重。指标刷新单独限并发，不阻塞工作流。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"errors"
	"time"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

func (r *Runner) scheduleLoop() {
	defer r.wg.Done()
	logger := log.With().Str("stage", r.stage).Str("mode", r.Mode).Str("timezone", r.Zone.String()).Logger()
	logger.Info().Msg("PDG 环境调度已启动")
	for {
		next := time.Now().Truncate(time.Minute).Add(time.Minute)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			// 定时器的时间戳存在亚毫秒舍入。用预定分钟，避免把 00 秒误记到上一分钟。
			if r.metricTick != nil {
				select {
				case r.metricSlot <- struct{}{}:
					r.wg.Add(1)
					go func(at time.Time) {
						defer r.wg.Done()
						defer func() { <-r.metricSlot }()
						if err := r.metricTick(r.ctx, r.stage, at); err != nil {
							logger.Error().Err(err).Msg("PDG 指标刷新失败")
						}
					}(next)
				default:
					logger.Warn().Msg("上轮指标刷新尚未完成")
				}
			}
			if err := r.fire(next); err != nil {
				logger.Error().Err(err).Msg("PDG 定时派发失败")
			}
		}
	}
}

func (r *Runner) fire(at time.Time) error {
	at = at.Truncate(time.Minute)
	err := r.dispatch(at)
	if errors.Is(err, errPlanChanged) {
		// 已领取的计划由分钟记录去重。持续发布时不无限重试。
		return r.dispatch(at)
	}
	return err
}

func (r *Runner) dispatch(at time.Time) error {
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
		if errors.Is(err, errPlanChanged) {
			return err
		}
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
