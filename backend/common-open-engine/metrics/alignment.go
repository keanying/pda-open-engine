/**
 * [INPUT]: 已展开的指标依赖、查询维度、概念版本与 PDS 行范围。
 * [OUTPUT]: 把每个概念解析到各来源的唯一字段。层级和已声明粒度的时间概念均按共同粒度约束查询。
 * [POS]: 生成 SQL 前完成语义校验。共享名称和相同数据域都不能授权跨表对齐。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
)

func (p *compiled) addScope(c auth.Catalog, u auth.Account, model string) error {
	if rule, ok := u.Data.Rows[model]; ok {
		if !identifier.MatchString(rule.Field) || !slices.Contains(c.Models[model].Fields, rule.Field) || len(rule.Values) == 0 {
			return denied
		}
		rule.Values = slices.Clone(rule.Values)
		slices.Sort(rule.Values)
		rule.Values = slices.Compact(rule.Values)
		p.scope[model] = rule
	}
	return nil
}

func (p compiled) rawField(key string) error {
	var origin string
	for _, code := range p.order {
		d := p.Definitions[code]
		if d.Formula != nil {
			continue
		}
		field := d.Dimensions[key]
		if field == "" {
			return fmt.Errorf("%s 不支持维度 %s，请调整分组或筛选", d.Code, key)
		}
		if p.levelFields[[2]string{d.Model, field}] {
			return fmt.Errorf("%s 已参与层级归属，请用层级编码进行分组和筛选", key)
		}
		if origin != "" && origin != d.Model+"."+field {
			return fmt.Errorf("%s 来自不同字段，请调整分组或在 PDT 确认本体映射", key)
		}
		origin = d.Model + "." + field
	}
	return nil
}

func (p *compiled) bind(c auth.Catalog, u auth.Account) error {
	q := p.Query
	// 每次只冻结查询实际使用的来源。无关模型不参与授权校验。
	required := map[string]bool{}
	for _, d := range p.Definitions {
		if d.Formula == nil {
			required[d.Model] = true
		}
	}
	all := p.Concepts
	p.Concepts = map[string]Concept{}
	if err := p.bindHierarchy(c, u, all); err != nil {
		return err
	}
	for _, k := range q.Group {
		if _, ok := q.Concepts[k]; !ok && p.levelIndex(k) < 0 {
			if err := p.rawField(k); err != nil {
				return err
			}
		}
	}
	for k := range q.Where {
		if _, ok := q.Concepts[k]; !ok && p.levelIndex(k) < 0 {
			if err := p.rawField(k); err != nil {
				return err
			}
		}
	}
	p.bindings = map[string]map[string]Binding{}
	p.timeKeys = map[string]string{}
	for key, version := range q.Concepts {
		concept, ok := all[key]
		if !ok || concept.Code != key || concept.Disabled || version <= 0 {
			return staleConcept
		}
		var used []Binding
		for _, b := range concept.Bindings {
			if required[b.Model] {
				used = append(used, b)
			}
		}
		if len(used) == 0 {
			return denied
		}
		concept.Bindings = used
		p.Concepts[key] = concept
		if err := checkConcept(c, u, concept); err != nil {
			return err
		}
		if q.Periods[key] != "" && concept.Kind != "time" {
			return fmt.Errorf("%s 不是时间概念，请使用原值分组", key)
		}
		byModel := map[string]Binding{}
		for _, b := range concept.Bindings {
			byModel[b.Model] = b
		}
		for _, d := range p.Definitions {
			if d.Formula != nil {
				continue
			}
			b, ok := byModel[d.Model]
			if !ok || !hasDimension(d, b.Field) {
				return fmt.Errorf("%s 未声明 %s 对应的字段，请调整分组或补充本体映射", d.Code, key)
			}
			if p.levelFields[[2]string{d.Model, b.Field}] {
				return fmt.Errorf("%s 重复使用层级来源，请调整分组或筛选", key)
			}
			if b.Via != nil {
				if err := p.addScope(c, u, b.Via.Model); err != nil {
					return err
				}
			}
		}
		if err := p.alignTime(concept); err != nil {
			return err
		}
		p.bindings[key] = byModel
	}
	return nil
}

func hasDimension(d Definition, field string) bool {
	for _, v := range d.Dimensions {
		if v == field {
			return true
		}
	}
	return false
}

func (p *compiled) deriveUnits() error {
	p.units = map[string]string{}
	for _, code := range p.order {
		d := p.Definitions[code]
		f := d.Formula
		if f == nil {
			if strings.TrimSpace(d.Unit) != d.Unit || len(d.Unit) > 48 {
				return errors.New("请核对指标单位")
			}
			p.units[code] = d.Unit
			continue
		}
		a, b := p.units[f.Left], p.units[f.Right]
		switch f.Op {
		case "+", "-":
			if a != b {
				return fmt.Errorf("%s 与 %s 单位不一致，请先统一口径", f.Left, f.Right)
			}
			p.units[code] = a
		case "*", "/":
			if a != "" && b != "" {
				if f.Op == "/" && a == b {
					p.units[code] = "比值"
				} else {
					p.units[code] = "(" + a + f.Op + b + ")"
				}
			}
		}
		if len(p.units[code]) > 256 {
			return errors.New("组合公式的单位表达式过长")
		}
	}
	return nil
}
