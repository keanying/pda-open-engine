/**
 * [INPUT]: 已授权的物理指标、冻结的层级、各来源支持的最细概念和用户选择。
 * [OUTPUT]: 生成每个指标的上卷路径、公共粒度下限、可选层级和祖先范围。
 * [POS]: 编译时禁止把粗粒度事实拆给下级。实时查询和批次读取共用导航校验。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
)

type route struct {
	start   int
	binding Binding
}

var invalidView = errors.New("层级或下钻路径无效，请选择已开放的层级和上级编码")

func (p compiled) levelIndex(k string) int {
	if p.Hierarchy == nil {
		return -1
	}
	return p.Hierarchy.index(k)
}

func (p *compiled) bindHierarchy(c auth.Catalog, u auth.Account, all map[string]Concept) error {
	ref, h := p.Query.Hierarchy, p.Hierarchy
	if ref == nil {
		if h != nil {
			return invalidView
		}
		return nil
	}
	if h == nil || ref.Revision < 1 || h.Disabled || h.Code != ref.Code {
		return staleHierarchy
	}
	if err := h.validate(c, u); err != nil {
		return err
	}
	if len(h.Levels)+len(p.Query.Group) > 12 {
		return errors.New("层级与其他分组总数不能超过 12")
	}
	// 同一宽表可同时提供多级编码。所有已声明的层级字段均由层级选择器控制。
	p.levelFields = map[[2]string]bool{}
	mark := func(m *Mapping) {
		if m != nil {
			p.levelFields[[2]string{m.Model, m.From}] = true
			p.levelFields[[2]string{m.Model, m.To}] = true
		}
	}
	for _, l := range h.Levels {
		v, ok := all[l.Code]
		if !ok || v.Code != l.Code || v.Disabled || v.Kind == "time" {
			return staleConcept
		}
		_, dup := p.Query.Concepts[l.Code]
		if _, metric := p.Definitions[l.Code]; metric || dup || slices.Contains(p.Query.Group, l.Code) {
			return fmt.Errorf("层级 %s 与分组、指标或其他概念重复，请调整查询", l.Code)
		}
		mark(l.Via)
		for _, b := range v.Bindings {
			p.levelFields[[2]string{b.Model, b.Field}] = true
			mark(b.Via)
		}
		v.Bindings = nil
		p.Concepts[l.Code] = v
	}
	p.routes = map[string]route{}
	start := len(h.Levels)
	finest := 0
	for _, code := range p.order {
		d := p.Definitions[code]
		if d.Formula != nil {
			continue
		}
		r, err := h.origin(c, u, d, all)
		if err != nil {
			return err
		}
		p.routes[code] = r
		start = min(start, r.start)
		finest = max(finest, r.start)
		l := h.Levels[r.start]
		v := p.Concepts[l.Code]
		if !slices.ContainsFunc(v.Bindings, func(b Binding) bool { return b.Model == d.Model }) {
			v.Bindings = append(v.Bindings, r.binding)
			p.Concepts[l.Code] = v
		}
		if via := r.binding.Via; via != nil {
			if err := p.addScope(c, u, via.Model); err != nil {
				return err
			}
		}
	}
	// 各来源可以从不同粒度起步。对照表行范围也进入固定批次签名。
	for i := start; i < len(h.Levels)-1; i++ {
		if err := p.addScope(c, u, h.Levels[i].Via.Model); err != nil {
			return err
		}
	}
	if ref.Finest != "" {
		limit := h.index(ref.Finest)
		if limit < finest {
			return fmt.Errorf("所选指标最细只能到 %s，请调整下钻范围", all[h.Levels[finest].Code].Name)
		}
		finest = limit
	}
	if h.index(ref.Level) < finest {
		return fmt.Errorf("请调整默认层级，当前最细可到 %s", all[h.Levels[finest].Code].Name)
	}
	for code := range p.Query.Where {
		if i := h.index(code); i >= 0 && i < finest {
			return invalidView
		}
	}
	r := *ref
	r.Finest = h.Levels[finest].Code
	p.Query.Hierarchy = &r
	p.finest = finest
	return nil
}

func (h Hierarchy) origin(c auth.Catalog, u auth.Account, d Definition, all map[string]Concept) (route, error) {
	for i, l := range h.Levels {
		v := all[l.Code]
		for _, b := range v.Bindings {
			if b.Model != d.Model || !hasDimension(d, b.Field) {
				continue
			}
			v.Bindings = []Binding{b}
			if err := checkConcept(c, u, v); err != nil {
				return route{}, err
			}
			return route{i, b}, nil
		}
	}
	return route{}, fmt.Errorf("%s 未包含该层级的可用维度，请补充本体绑定或调整指标", d.Code)
}

type Navigation struct {
	Level string            `json:"level,omitempty"`
	Path  map[string]string `json:"path,omitempty"`
}
type LevelName struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type viewInfo struct {
	Navigation
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	Revision int64       `json:"revision"`
	Levels   []LevelName `json:"levels"`
	Up       string      `json:"up,omitempty"`
	Down     string      `json:"down,omitempty"`
}

func (p compiled) view(n Navigation) (*viewInfo, error) {
	ref, h := p.Query.Hierarchy, p.Hierarchy
	if ref == nil {
		if n.Level != "" || len(n.Path) > 0 {
			return nil, invalidView
		}
		return nil, nil
	}
	if n.Level == "" {
		n.Level = ref.Level
	}
	idx := h.index(n.Level)
	if idx < p.finest {
		return nil, invalidView
	}
	for code, val := range n.Path {
		if h.index(code) <= idx || strings.TrimSpace(val) == "" || len(val) > 1024 {
			return nil, invalidView
		}
		if fixed := p.Query.Where[code]; len(fixed) > 0 && !slices.Contains(fixed, val) {
			return nil, invalidView
		}
	}
	info := &viewInfo{Navigation: n, Code: h.Code, Name: h.Name, Revision: ref.Revision}
	for i := len(h.Levels) - 1; i >= p.finest; i-- {
		c := p.Concepts[h.Levels[i].Code]
		info.Levels = append(info.Levels, LevelName{c.Code, c.Name})
	}
	if idx+1 < len(h.Levels) {
		info.Up = h.Levels[idx+1].Code
	}
	if idx > p.finest {
		info.Down = h.Levels[idx-1].Code
	}
	return info, nil
}

// 每个输出键都带有祖先编码，以便批次按路径精确下钻。不能改变已冻结的条件。
func (p compiled) atLevel(i int, path map[string]string) compiled {
	levels := p.Hierarchy.Levels
	group := make([]string, 0, len(levels)-i+len(p.Query.Group))
	for j := len(levels) - 1; j >= i; j-- {
		group = append(group, levels[j].Code)
	}
	p.Query.Group = append(group, p.Query.Group...)
	if len(path) > 0 {
		filters := maps.Clone(p.Query.Where)
		if filters == nil {
			filters = map[string][]string{}
		}
		for k, v := range path {
			filters[k] = []string{v}
		}
		p.Query.Where = filters
	}
	return p
}
