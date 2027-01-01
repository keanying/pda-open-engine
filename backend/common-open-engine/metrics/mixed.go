/**
 * [INPUT]: PDQ 选定的模型字段、已授权的指标依赖、已确认概念和 StarRocks 实际列。
 * [OUTPUT]: 按请求顺序追加临时聚合。层级只引入最细授权起点。核对来源、行范围和列类型。仅临时聚合支持显式 COUNT(*)。
 * [POS]: 只扩充本次编译结果。临时列不写入标签目录，不能作为公式依赖。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"pda-open-engine/backend/common-open-engine/auth"
)

type modelMeasure struct {
	Model     string `json:"model"`
	Field     string `json:"field"`
	Aggregate string `json:"aggregate"`
}

func (d Definition) countsRows() bool {
	return d.Aggregate == "COUNT" && d.Field == "*"
}

// COUNT(*) 仍要求模型至少有一列可见。用副本核验权限和结构，查询时保留 *。
func (d Definition) measureInput(c auth.Catalog, u auth.Account, columns map[string]modelColumn) Definition {
	if d.countsRows() {
		d.Field = ""
		for _, field := range c.Models[d.Model].Fields {
			if validField(c, u, d.Model, field) && (columns == nil || columns[field].Type != "") {
				d.Field = field
				break
			}
		}
	}
	return d
}

// 同表沿用已登记指标的维度别名。跨表只认当前版本的概念绑定。
func (p compiled) measureDefinition(code string, m modelMeasure) Definition {
	d := Definition{Code: code, Model: m.Model, Field: m.Field, Aggregate: m.Aggregate, Dimensions: map[string]string{}}
	for _, name := range p.order {
		tag := p.Definitions[name]
		if tag.Model != m.Model {
			continue
		}
		for key, field := range tag.Dimensions {
			if _, mapped := p.Query.Concepts[key]; mapped || p.levelIndex(key) >= 0 {
				continue
			}
			if slices.Contains(p.Query.Group, key) || p.Query.Where[key] != nil {
				d.Dimensions[key] = field
			}
		}
		break
	}
	for key := range p.Query.Concepts {
		for _, b := range p.Concepts[key].Bindings {
			if b.Model == m.Model && !hasDimension(d, b.Field) {
				d.Dimensions[key] = b.Field
			}
		}
	}
	return d
}

// 上级由确认的链路推导。只加入一个授权起点，公共粒度与映射仍由 bindHierarchy 核验。
func (p compiled) addMeasureOrigin(c auth.Catalog, u auth.Account, d *Definition) error {
	var blocked error
	for _, level := range p.Hierarchy.Levels {
		concept := p.Concepts[level.Code]
		for _, b := range concept.Bindings {
			if b.Model != d.Model {
				continue
			}
			concept.Bindings = []Binding{b}
			if err := checkConcept(c, u, concept); err == denied {
				blocked = err
				continue
			} else if err != nil {
				return err
			}
			if !hasDimension(*d, b.Field) {
				d.Dimensions[level.Code] = b.Field
			}
			return nil
		}
	}
	return blocked
}

func (p *compiled) addMeasures(c auth.Catalog, u auth.Account, source Plan) error {
	if !u.HasFeature("query") {
		return denied
	}
	p.Query.Metrics = slices.Clone(p.Query.Metrics)
	next := 1
	for _, m := range source.measures {
		var code string
		for {
			code = fmt.Sprintf("measure_%d", next)
			next++
			if _, saved := source.Definitions[code]; !saved && c.Tags[code] == "" && p.Concepts[code].Code == "" &&
				!slices.Contains(p.Query.Group, code) && p.Query.Where[code] == nil {
				break
			}
		}
		d := p.measureDefinition(code, m)
		if p.Hierarchy != nil {
			if err := p.addMeasureOrigin(c, u, &d); err != nil {
				return err
			}
		}
		if err := checkSource(c, u, d.measureInput(c, u, nil)); err != nil {
			return err
		}
		if err := p.addScope(c, u, d.Model); err != nil {
			return err
		}
		p.Definitions[code] = d
		p.order = append(p.order, code)
		p.Query.Metrics = append(p.Query.Metrics, code)
	}
	return nil
}

// 未登记的物理表也可即席查询。只向数仓核对已获授权的模型，不依赖采集快照。
func (r request) checkMeasures(p compiled, start int) error {
	if !r.catalog.StarRocks {
		return unavailable
	}
	codes := p.Query.Metrics[start:]
	models := map[string]bool{}
	for _, code := range codes {
		models[p.Definitions[code].Model] = true
	}
	columns, err := withSlot(r.Context(), r.environment, func(ctx context.Context) (map[string]map[string]modelColumn, error) {
		return r.warehouse.columns(ctx, slices.Sorted(maps.Keys(models)))
	})
	if err != nil {
		return err
	}
	for _, code := range codes {
		d := p.Definitions[code]
		actual := columns[d.Model]
		if _, err := inputSchema(d.measureInput(r.catalog, r.user, actual), slices.Collect(maps.Values(actual))); err != nil {
			return err
		}
	}
	return nil
}
