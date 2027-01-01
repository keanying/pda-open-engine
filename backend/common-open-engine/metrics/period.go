/**
 * [INPUT]: 已授权的时间概念来源、用户分组周期和固定或动态筛选。
 * [OUTPUT]: 推导实际来源的最细共同周期。按来源粒度检查日期，再按共同周期筛选和分组。
 * [POS]: PDT、PDQ、PDD 与调度共用。在聚合前拦截细拆。旧定义保留原值筛选。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"time"
)

var invalidPeriodFilter = errors.New("时间筛选值无效")

// ISO 公历前缀的长度随粒度变粗而变短。亦用于 SQL 截取与结果日期检查。
func periodLayout(grain string) string {
	switch grain {
	case "day":
		return "2006-01-02"
	case "month":
		return "2006-01"
	case "year":
		return "2006"
	}
	return ""
}

func checkTimeSources(c Concept) error {
	declared := 0
	for _, b := range c.Bindings {
		if b.Grain == "" {
			continue
		}
		if c.Kind != "time" || periodLayout(b.Grain) == "" {
			return errors.New("只有时间概念可以声明日、月或年粒度")
		}
		declared++
	}
	if declared != 0 && declared != len(c.Bindings) {
		return errors.New("请为所有时间来源声明粒度，或全部保留原值")
	}
	return nil
}

// 只对显式声明粒度的时间概念启用。行权限与指标自带条件始终按源字段匹配。
func (p *compiled) alignTime(c Concept) error {
	if c.Kind != "time" || c.Bindings[0].Grain == "" {
		return nil
	}
	common := c.Bindings[0].Grain
	for _, b := range c.Bindings[1:] {
		if len(periodLayout(b.Grain)) < len(periodLayout(common)) {
			common = b.Grain
		}
	}
	target := p.Query.Periods[c.Code]
	if target == "" {
		target = common
	}
	if len(periodLayout(target)) > len(periodLayout(common)) {
		label := map[string]string{"year": "年", "month": "月", "day": "日"}[common]
		return fmt.Errorf("%s最细只能按%s统计，请调整时间粒度", c.Name, label)
	}
	layout := periodLayout(target)
	for _, value := range p.Query.Where[c.Code] {
		if _, err := time.Parse(layout, value); err != nil {
			return fmt.Errorf("%s的%w，请按 %s 输入", c.Name, invalidPeriodFilter, map[string]string{"year": "YYYY", "month": "YYYY-MM", "day": "YYYY-MM-DD"}[target])
		}
	}
	p.timeKeys[c.Code] = target
	return nil
}

// 先按来源精度核对公历日期。仅截取目标年份会把 2026-13 计入 2026。
// 月和年补齐首日。日来源可以是日期时间，因此只检查日期部分。
func (w warehouse) invalidDate(column, grain string) string {
	iso := periodColumn(column, grain)
	suffix := "2006-01-01"[len(periodLayout(grain)):]
	if suffix != "" {
		iso = "CONCAT(" + iso + ",'" + suffix + "')"
	}
	normalized := w.asCode("DATE(" + iso + ")")
	if w.local {
		normalized = "DATE(" + iso + ", '+0 days')"
	}
	return "COALESCE(" + normalized + ",'') <> " + iso
}

func (p compiled) groupPeriod(key string) string {
	if period := p.timeKeys[key]; period != "" {
		return period
	}
	return p.Query.Periods[key]
}
