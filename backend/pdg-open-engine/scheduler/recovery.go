/**
 * [INPUT]: 当前环境已提交的工作区、调度时区、历史实例与请求账号。
 * [OUTPUT]: Recover 预检或派发完整重跑和区间补数。按原逻辑时间展开全部依赖。DLC 写入需确认。
 * [POS]: API 校验身份和锁。调度器构造同一份计划。journal 在领取事务内复核重复请求。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"errors"
	"fmt"
	"time"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

const queueLimit = 16

var errRepeated = errors.New("已有实例或队列发生变化，请刷新后重新核对")

type Window struct {
	From string `json:"from"`
	To   string `json:"to,omitempty"`
}

// 预检只返回待运行的时间和规模。SQL 和参数留在执行进程内。
type Recovery struct {
	ID       string   `json:"id,omitempty"`
	IDs      []string `json:"ids,omitempty"`
	Planned  []string `json:"planned"`
	Timezone string   `json:"timezone"`
	Nodes    int      `json:"nodes"`
	Writes   bool     `json:"writes"`
}

func (in Request) Recovery() bool { return in.RerunOf != "" || in.Backfill != nil }

func (r *Runner) Recover(p domain.Project, in Request, s domain.Schedule, preview bool) (Recovery, error) {
	var result Recovery
	if !in.Recovery() || in.Backfill != nil && in.RerunOf != "" || in.HasDraft() || in.Selection != nil {
		return result, errors.New("重跑和补数只支持完整的已提交版本，请选择一种操作")
	}
	if (s.ID != "" && (s.Execution == "dlc") != (r.Cloud != nil)) || in.OpsRevision == nil || *in.OpsRevision != p.OpsRevision || in.Revision != p.Revision || in.Mode != r.Mode ||
		in.ScheduleID != s.ID || s.ID != "" && s.Target != in.Target {
		return result, errors.New("工作区或计划已变化，请刷新后重新确认")
	}
	list, err := r.List(p.ID, "")
	if err != nil {
		return result, errors.New("无法核对已有实例")
	}
	now := time.Now()
	var times []time.Time
	var historical bool
	if in.Backfill != nil {
		if s.ID == "" {
			return result, errors.New("补数需要指定周期任务")
		}
		rule, err := s.Parse()
		if err != nil {
			return result, err
		}
		times, err = rule.History(in.Backfill.From, in.Backfill.To, now, queueLimit)
		if err != nil {
			return result, err
		}
		historical = true
	} else {
		at, past, err := r.rerunTime(list, in, s, now)
		if err != nil {
			return result, err
		}
		times, historical = []time.Time{at}, past
	}
	result.Timezone = times[0].Location().String()
	plans := make([]*plan, 0, len(times))
	values := make([]*Instance, 0, len(times))
	for _, at := range times {
		job, err := r.Build(p, in, s, at, false)
		if err != nil {
			return Recovery{}, err
		}
		if len(job.Order) == 0 {
			return Recovery{}, errors.New("当前版本没有可执行的任务")
		}
		job.Historical, job.RerunOf = historical, in.RerunOf
		if in.Backfill != nil {
			job.Trigger = "backfill"
			// 每个时点有独立实例。复用计划队列，即使关闭页面也按时间顺序运行。
			job.policy.Concurrency = "queue"
			job.note("INFO", fmt.Sprintf("补数 %d/%d · %s", len(plans)+1, len(times), job.Planned))
		} else {
			job.Trigger = "rerun"
			job.note("INFO", "重跑来源 · "+in.RerunOf)
		}
		for _, step := range job.steps {
			if r.Cloud != nil && !step.readonly {
				result.Writes = true
			}
		}
		result.Nodes = len(job.Order)
		result.Planned = append(result.Planned, job.Planned)
		plans = append(plans, job)
		values = append(values, &job.Instance)
	}
	if err := checkRecovery(list, values); err != nil || preview {
		return result, err
	}
	if result.Writes && !in.ConfirmWrites {
		return Recovery{}, errors.New("含写入或无法确认为只读的任务，请核对重复执行风险后确认")
	}
	claimed, err := r.journal.reserve(r.ctx, values, s.Concurrency)
	if err != nil {
		if errors.Is(err, errPlanChanged) || errors.Is(err, errFull) || errors.Is(err, errBusy) || errors.Is(err, errRepeated) {
			return Recovery{}, err
		}
		return Recovery{}, errors.New("运行记录写入失败，请刷新实例核对结果")
	}
	if !claimed {
		return Recovery{}, errors.New("实例已存在，请刷新运维记录")
	}
	for _, job := range plans {
		result.IDs = append(result.IDs, job.ID)
		r.execute(job)
	}
	result.ID = result.IDs[0]
	return result, nil
}

func (r *Runner) rerunTime(list []Instance, in Request, s domain.Schedule, now time.Time) (time.Time, bool, error) {
	for _, old := range list {
		if old.ID != in.RerunOf {
			continue
		}
		if old.Target != in.Target || old.Mode != in.Mode || old.Schedule != s.ID ||
			old.Environment != "" && old.Environment != r.stage || old.Draft || old.Partial || old.End == 0 ||
			(old.Status != "failed" && old.Status != "stopped") {
			return time.Time{}, false, errors.New("仅能重跑本环境同一对象已失败或已停止的完整实例")
		}
		zone := r.Zone
		if s.ID != "" {
			rule, err := s.Parse()
			if err != nil {
				return time.Time{}, false, err
			}
			zone = rule.Zone
		}
		at, err := time.Parse(time.RFC3339, old.Planned)
		if err != nil || old.Timezone != "" && old.Timezone != zone.String() || at.In(zone).Format(time.RFC3339) != old.Planned {
			return time.Time{}, false, errors.New("原实例的逻辑时间或时区与当前配置不一致，请核对计划")
		}
		return at.In(zone), old.Historical || at.UnixMilli() < r.journal.midnight(now), nil
	}
	return time.Time{}, false, errors.New("未找到可重跑的实例，请刷新列表")
}

// 在工作区锁内重读运行记录，阻止双击或其他账号重复派发同一时点。
func checkRecovery(list []Instance, values []*Instance) error {
	first := values[0]
	found := first.RerunOf == ""
	requested := make(map[int64]string)
	for _, item := range values {
		at, err := time.Parse(time.RFC3339, item.Planned)
		if err != nil {
			return errors.New("运行时间无效")
		}
		requested[at.Unix()] = item.Planned
	}
	for _, prev := range list {
		if prev.ID == first.RerunOf {
			found = true
		}
		if prev.Mode != first.Mode || prev.Target != first.Target || prev.Partial || prev.Draft {
			continue
		}
		if prev.Status == "running" {
			return errors.New("该对象仍有运行中的实例，请稍后重试")
		}
		if first.RerunOf != "" {
			if prev.RerunOf == first.RerunOf {
				return errors.New("此实例已重跑，请查看新的运行记录")
			}
			continue
		}
		if prev.Schedule != first.Schedule || prev.Status == "skipped" {
			continue
		}
		at, err := time.Parse(time.RFC3339, prev.Planned)
		if err != nil {
			continue
		}
		if planned, ok := requested[at.Unix()]; ok {
			return fmt.Errorf("%s 已有实例，请查看运行记录，失败时从原实例重跑", planned)
		}
	}
	if !found {
		return errors.New("原实例已移出运行列表，请刷新")
	}
	return nil
}
