/**
 * [INPUT]: 已授权的模型、概念绑定、行范围与分组条件。
 * [OUTPUT]: 为每个物理指标生成带参数的独立聚合。额外检查映射缺失或重复。
 * [POS]: 跨编码只允许一个对照表。先按来源编码归并，避免扇出放大金额。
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

func membership(col string, values []string, args *[]any) string {
	for _, v := range values {
		*args = append(*args, v)
	}
	return col + " IN (?" + strings.Repeat(",?", len(values)-1) + ")"
}

type sources struct {
	fields         map[string]string
	joins, invalid []string
	args           []any
}

func (w warehouse) sources(p compiled, d Definition) sources {
	var refs = sources{fields: map[string]string{}}
	keys := append(slices.Clone(p.Query.Group), slices.Sorted(maps.Keys(p.Query.Where))...)
	for _, key := range keys {
		if refs.fields[key] != "" {
			continue
		}
		b, ok := p.bindings[key][d.Model]
		if !ok {
			refs.fields[key] = "src." + quote(d.Dimensions[key])
			continue
		}
		raw := w.asCode("src." + quote(b.Field))
		col := raw
		if m := b.Via; m != nil {
			refs.invalid = append(refs.invalid, raw+" IS NULL OR TRIM("+raw+") = ''")
			alias := fmt.Sprintf("lk%d", len(refs.joins))
			from := w.asCode(quote(m.From))
			to := w.asCode(quote(m.To))
			join := " LEFT JOIN (SELECT " + from + " AS raw_key,MIN(" + to + ") AS standard_key,COUNT(*) AS match_count FROM " + w.table(m.Model)
			if scope, ok := p.scope[m.Model]; ok {
				join += " WHERE " + membership(quote(scope.Field), scope.Values, &refs.args)
			}
			join += " GROUP BY " + from + ") " + alias + " ON " + raw + "=" + alias + ".raw_key"
			refs.joins = append(refs.joins, join)
			refs.invalid = append(refs.invalid, alias+".match_count <> 1")
			col = alias + ".standard_key"
		}
		refs.fields[key] = col
		refs.invalid = append(refs.invalid, col+" IS NULL OR TRIM("+col+") = ''")
	}
	return refs
}

func (w warehouse) statement(p compiled, d Definition) (string, []any) {
	q := p.Query
	refs := w.sources(p, d)
	args := refs.args
	var clauses, keys, filters []string
	for _, key := range q.Group {
		col := refs.fields[key]
		if period := q.Periods[key]; period != "" {
			size := map[string]int{"day": 10, "month": 7, "year": 4}[period]
			col = fmt.Sprintf("SUBSTR(%s,1,%d)", col, size)
		}
		keys = append(keys, col)
	}
	if scope, ok := p.scope[d.Model]; ok {
		clauses = append(clauses, membership("src."+quote(scope.Field), scope.Values, &args))
	}
	for _, f := range d.Filters {
		clauses = append(clauses, "src."+quote(f.Field)+" "+f.Op+" ?")
		args = append(args, f.Value)
	}
	for _, k := range slices.Sorted(maps.Keys(q.Where)) {
		filters = append(filters, membership(refs.fields[k], q.Where[k], &args))
	}
	invalid := strings.Join(refs.invalid, " OR ")
	if len(filters) > 0 {
		condition := strings.Join(filters, " AND ")
		// 如果映射失败，不能由映射后的筛选把错误行悄悄丢弃。
		if invalid != "" {
			condition = "((" + condition + ") OR (" + invalid + "))"
		}
		clauses = append(clauses, condition)
	}
	agg := d.Aggregate + "(src." + quote(d.Field) + ")"
	if d.Aggregate == "COUNT_DISTINCT" {
		agg = "COUNT(DISTINCT src." + quote(d.Field) + ")"
	}
	check := "0"
	if invalid != "" {
		check = "MAX(CASE WHEN " + invalid + " THEN 1 ELSE 0 END)"
	}
	text := "SELECT " + strings.Join(append(slices.Clone(keys), agg, check), ",") + " FROM " + w.table(d.Model) + " src" + strings.Join(refs.joins, "")
	if len(clauses) > 0 {
		text += " WHERE " + strings.Join(clauses, " AND ")
	}
	if len(keys) > 0 {
		text += " GROUP BY " + strings.Join(keys, ",")
	}
	return fmt.Sprintf("%s LIMIT %d", text, maxGroups+1), args
}
