/**
 * [INPUT]: 已提交的运维配置、五段 Cron、时区数据库和服务端时钟。
 * [OUTPUT]: 校验执行模式、时间窗口与并发策略。按计划整分钟给运行环境派发周期实例。
 * [POS]: PDG 调度在服务端触发。journal 按调度标识和逻辑分钟去重。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	"encoding/json"
	"errors"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

type schedule struct {
	ID, Name, Target, Cron, Timezone, Start, End, Concurrency, Execution string
	Enabled                                                              bool
	Retries, RetryMinutes, Timeout                                       int
}
type rule struct {
	cron.Schedule
	zone       *time.Location
	start, end time.Time
}

func readSchedules(raw []byte) ([]schedule, error) {
	var ops struct{ Schedules []schedule }
	if json.Unmarshal(raw, &ops) != nil {
		return nil, errors.New("调度配置格式无效")
	}
	return ops.Schedules, nil
}

var cronTerm = regexp.MustCompile(`^(?:\*|[0-9]+(?:-[0-9]+)?)(?:/([0-9]+))?$`)
var allowedZones = map[string]bool{"Asia/Shanghai": true, "Asia/Hong_Kong": true, "America/New_York": true, "Europe/London": true, "UTC": true}

func (s schedule) parse() (rule, error) {
	var r rule
	fields := strings.Fields(s.Cron)
	if len(fields) != 5 || len(s.Cron) > 256 {
		return r, errors.New("需要五段 Cron 表达式")
	}
	for i, field := range fields {
		for _, term := range strings.Split(field, ",") {
			m := cronTerm.FindStringSubmatch(term)
			if m == nil {
				return r, errors.New("Cron 仅支持数字、范围、步长和通配符")
			}
			if m[1] != "" {
				step, err := strconv.Atoi(m[1])
				if err != nil || step < 1 || step > []int{60, 24, 31, 12, 7}[i] {
					return r, errors.New("Cron 步长超出范围")
				}
			}
		}
	}
	if s.Timezone == "" {
		s.Timezone = "Asia/Shanghai"
	}
	if !allowedZones[s.Timezone] {
		return r, errors.New("请选择有效的调度时区")
	}
	zone, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return r, errors.New("无法加载调度时区")
	}
	parsed, err := cron.ParseStandard("CRON_TZ=" + s.Timezone + " " + strings.Join(fields, " "))
	if err != nil {
		return r, errors.New("Cron 时间范围无效")
	}
	r = rule{Schedule: parsed, zone: zone}
	for _, item := range []struct {
		raw  string
		dest *time.Time
	}{{s.Start, &r.start}, {s.End, &r.end}} {
		if item.raw == "" {
			continue
		}
		layout := "2006-01-02T15:04"
		if len(item.raw) == 19 {
			layout += ":05"
		}
		d, err := time.ParseInLocation(layout, item.raw, zone)
		if err != nil || d.Format(layout) != item.raw {
			return r, errors.New("生效或失效时间无效")
		}
		*item.dest = d
	}
	if s.Start != "" && s.End != "" && !r.start.Before(r.end) {
		return r, errors.New("失效时间必须晚于生效时间")
	}
	if s.Concurrency != "" && s.Concurrency != "parallel" && s.Concurrency != "queue" && s.Concurrency != "skip" {
		return r, errors.New("并发策略无效")
	}
	if s.Retries < 0 || s.Retries > 100 || s.RetryMinutes < 0 || s.RetryMinutes > 1440 || s.Timeout < 0 || s.Timeout > 10080 || (s.Retries > 0 && s.RetryMinutes == 0) {
		return r, errors.New("重试或超时参数无效")
	}
	if s.Execution != "" && s.Execution != "preview" && s.Execution != "dlc" {
		return r, errors.New("执行模式无效")
	}
	return r, nil
}

func (r rule) matches(t time.Time) bool {
	return !t.Before(r.start) && (r.end.IsZero() || t.Before(r.end)) && r.Next(t.Add(-time.Minute)).Equal(t)
}

func (r *runner) scheduleLoop() {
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
				log.Printf("PDG 定时派发失败 %v", err)
			}
		}
	}
}

func (r *runner) fire(at time.Time) error {
	at = at.Truncate(time.Minute)
	p, err := r.current()
	if err != nil {
		return err
	}
	list, err := readSchedules(p.Ops)
	if err != nil {
		return err
	}
	var failed []error
	for _, s := range list {
		if !s.Enabled || (s.Execution == "dlc") != (r.cloud != nil) {
			continue
		}
		parsed, err := s.parse()
		if err != nil {
			failed = append(failed, err)
			continue
		}
		if !parsed.matches(at) {
			continue
		}
		_, err = r.launch(p, runRequest{Revision: p.Revision, Target: s.Target}, s, at.In(parsed.zone), true)
		if err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

// 网页显示的模式决定新计划可以使用的执行器。保留旧配置，切换模式后须明确保存。
func (r *runner) checkMode(p project, next []byte) error {
	before, err := readSchedules(p.Ops)
	if err != nil {
		return err
	}
	old := map[string]schedule{}
	for _, v := range before {
		old[v.ID] = v
	}
	after, err := readSchedules(next)
	if err != nil {
		return err
	}
	for _, v := range after {
		if old[v.ID] == v {
			continue
		}
		if (v.Execution == "dlc") != (r.cloud != nil) {
			return errors.New("调度执行方式与当前服务不一致，请重新确认")
		}
		if v.Enabled && r.cloud != nil {
			rule, err := v.parse()
			if err != nil {
				return err
			}
			if _, err = r.build(p, runRequest{Target: v.Target}, v, time.Now().In(rule.zone), true); err != nil {
				return err
			}
		}
	}
	return nil
}
