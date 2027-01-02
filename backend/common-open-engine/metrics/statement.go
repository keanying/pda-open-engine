/**
 * [INPUT]: 已授权的模型、层级路径、概念绑定、行范围与分组条件。
 * [OUTPUT]: 实际计算与 PDQ 草稿共用维度路径和聚合方式。执行时按指标独立聚合，绑定行范围，检查映射和空值。按共同周期分组。
 * [POS]: 先按下级编码归并再逐层对齐。层级检查与查询复用同一份归属 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (w warehouse) asCode(col string) string {
	typ := "STRING"
	if w.local {
		typ = "TEXT"
	}
	return "CAST(" + col + " AS " + typ + ")"
}

func periodColumn(col, period string) string {
	if period == "" {
		return col
	}
	return fmt.Sprintf("SUBSTR(%s,1,%d)", col, len(periodLayout(period)))
}

func membership(col string, values []string, args *[]any) string {
	for _, v := range values {
		*args = append(*args, v)
	}
	return col + " IN (?" + strings.Repeat(",?", len(values)-1) + ")"
}

type sources struct {
	fields                   map[string]string
	joins, invalid, badDates []string
	args                     []any
}

// 概念异码对照要求唯一一行。层级宽表可重复同一对值，但同一下级只允许一个非空上级。
func (w warehouse) mappingSQL(p compiled, m *Mapping, hierarchy bool, args *[]any) string {
	from, to := w.asCode(quote(m.From)), w.asCode(quote(m.To))
	invalid := "COUNT(*) <> 1"
	if hierarchy {
		invalid = "COUNT(" + to + ") <> COUNT(*) OR MIN(" + to + ") <> MAX(" + to + ")"
	}
	query := "SELECT " + from + " AS raw_key, MIN(" + to + ") AS standard_key, COUNT(*) AS source_rows, CASE WHEN " + invalid + " THEN 1 ELSE 0 END AS bad_key FROM " + w.table(m.Model)
	if scope, ok := p.scope[m.Model]; ok {
		query += " WHERE " + membership(quote(scope.Field), scope.Values, args)
	}
	return query + " GROUP BY " + from
}

func (w warehouse) lookup(refs *sources, p compiled, raw string, m *Mapping, hierarchy bool) string {
	refs.invalid = append(refs.invalid, raw+" IS NULL OR TRIM("+raw+") = ''")
	alias := fmt.Sprintf("lk%d", len(refs.joins))
	inner := w.mappingSQL(p, m, hierarchy, &refs.args)
	refs.joins = append(refs.joins, " LEFT JOIN ("+inner+") "+alias+" ON "+raw+"="+alias+".raw_key")
	refs.invalid = append(refs.invalid, alias+".bad_key <> 0")
	return alias + ".standard_key"
}

func (w warehouse) binding(refs *sources, p compiled, b Binding) string {
	col := w.asCode("src." + quote(b.Field))
	if b.Via != nil {
		col = w.lookup(refs, p, col, b.Via, false)
	}
	refs.invalid = append(refs.invalid, col+" IS NULL OR TRIM("+col+") = ''")
	return col
}

func (w warehouse) sources(p compiled, d Definition) sources {
	var refs sources
	refs.fields = p.sourceFields(d, func(b Binding) string {
		col := w.binding(&refs, p, b)
		if b.Grain != "" {
			refs.badDates = append(refs.badDates, w.invalidDate(col, b.Grain))
		}
		return col
	}, func(raw string, m *Mapping) string {
		col := w.lookup(&refs, p, raw, m, true)
		refs.invalid = append(refs.invalid, col+" IS NULL OR TRIM("+col+") = ''")
		return col
	})
	return refs
}

func (p compiled) sourceFields(d Definition, bind func(Binding) string, step func(string, *Mapping) string) map[string]string {
	fields := map[string]string{}
	if r, ok := p.routes[d.Code]; ok {
		col := bind(r.binding)
		for _, level := range p.Hierarchy.Levels[r.start:] {
			fields[level.Code] = col
			if level.Via != nil {
				col = step(col, level.Via)
			}
		}
	}
	keys := append(slices.Clone(p.Query.Group), slices.Sorted(maps.Keys(p.Query.Where))...)
	for _, key := range keys {
		if fields[key] != "" {
			continue
		}
		if b, ok := p.bindings[key][d.Model]; ok {
			fields[key] = bind(b)
		} else {
			fields[key] = "src." + quote(d.Dimensions[key])
		}
	}
	return fields
}

func (d Definition) aggregateSQL() string {
	if d.countsRows() {
		return "COUNT(*)"
	}
	if d.Aggregate == "COUNT_DISTINCT" {
		return "COUNT(DISTINCT src." + quote(d.Field) + ")"
	}
	return d.Aggregate + "(src." + quote(d.Field) + ")"
}

func (w warehouse) statement(p compiled, d Definition) (string, []any) {
	q := p.Query
	refs := w.sources(p, d)
	args := refs.args
	var clauses, keys, filters []string
	groupFields := map[string]string{}
	for _, key := range q.Group {
		groupFields[key] = periodColumn(refs.fields[key], p.groupPeriod(key))
		keys = append(keys, groupFields[key])
	}
	if scope, ok := p.scope[d.Model]; ok {
		clauses = append(clauses, membership("src."+quote(scope.Field), scope.Values, &args))
	}
	for _, f := range d.Filters {
		clauses = append(clauses, "src."+quote(f.Field)+" "+f.Op+" ?")
		args = append(args, f.Value)
	}
	for _, k := range slices.Sorted(maps.Keys(q.Where)) {
		filters = append(filters, membership(periodColumn(refs.fields[k], p.timeKeys[k]), q.Where[k], &args))
	}
	if dynamic, values := p.dynamic.SQL(groupFields); dynamic != "" {
		filters = append(filters, dynamic)
		args = append(args, values...)
	}
	invalid := strings.Join(refs.invalid, " OR ")
	badDate := strings.Join(refs.badDates, " OR ")
	if len(filters) > 0 {
		condition := strings.Join(filters, " AND ")
		// 如果映射失败，不能由映射后的筛选把错误行悄悄丢弃。
		if invalid != "" {
			condition = "((" + condition + ") OR (" + strings.Join(append(refs.invalid, refs.badDates...), " OR ") + "))"
		}
		clauses = append(clauses, condition)
	}
	agg := d.aggregateSQL()
	check := "0"
	if invalid != "" {
		check = "MAX(CASE WHEN " + invalid + " THEN 1"
		if badDate != "" {
			check += " WHEN " + badDate + " THEN 2"
		}
		check += " ELSE 0 END)"
	}
	text := "SELECT " + strings.Join(append(slices.Clone(keys), agg, check, "COUNT(*)"), ",") + " FROM " + w.table(d.Model) + " src" + strings.Join(refs.joins, "")
	if len(clauses) > 0 {
		text += " WHERE " + strings.Join(clauses, " AND ")
	}
	if len(keys) > 0 {
		text += " GROUP BY " + strings.Join(keys, ",")
	}
	return fmt.Sprintf("%s LIMIT %d", text, maxGroups+1), args
}
