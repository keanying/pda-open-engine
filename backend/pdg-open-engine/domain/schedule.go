/**
 * [INPUT]: 五段 Cron、时区、调度窗口和运行策略。
 * [OUTPUT]: ReadSchedules 解码调度。Parse 校验 IANA 时区与配置。Matches 计算命中时间。
 * [POS]: 开发校验、手动运行和周期调度共用同一套规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

type Schedule struct {
	ID, Name, Target, Cron, Timezone, Start, End, Concurrency, Execution string
	Enabled                                                              bool
	Retries, RetryMinutes, Timeout                                       int
}
type Rule struct {
	cron.Schedule
	Zone       *time.Location
	start, end time.Time
}

func ReadSchedules(raw []byte) ([]Schedule, error) {
	var ops struct{ Schedules []Schedule }
	if json.Unmarshal(raw, &ops) != nil {
		return nil, errors.New("调度配置格式无效")
	}
	return ops.Schedules, nil
}

var cronTerm = regexp.MustCompile(`^(?:\*|[0-9]+(?:-[0-9]+)?)(?:/([0-9]+))?$`)

// 先限定时区名称的字符，再由时区库验证。禁止把空格或 Cron 指令拼入表达式。
var zoneName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+)*$`)

func (s Schedule) Parse() (Rule, error) {
	var r Rule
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
	if s.Timezone == "Local" || len(s.Timezone) > 128 || !zoneName.MatchString(s.Timezone) {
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
	r = Rule{Schedule: parsed, Zone: zone}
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

func (r Rule) Matches(t time.Time) bool {
	return !t.Before(r.start) && (r.end.IsZero() || t.Before(r.end)) && r.Next(t.Add(-time.Minute)).Equal(t)
}
