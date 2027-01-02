/**
 * [INPUT]: conversation.go 已复核的指标依赖、当前层级、筛选和 PDQ 授权目录。
 * [OUTPUT]: 生成可编辑的只读 SQL。同模型、分组、映射和条件共用一次聚合。只输出业务模型名，不展开账号行范围。
 * [POS]: 与 statement.go 共用维度路径和聚合表达式。返回前交给 PDQ 编译器检查。实际运行仍重新鉴权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

type draftBuilder struct {
	sequence int
	scope    endpoint.Scope
	ctes     []string
	lookups  map[draftMapping]string
}

type draftMapping struct {
	Mapping
	hierarchy bool
}

func (b *draftBuilder) add(prefix, sql string) string {
	for {
		b.sequence++
		name := fmt.Sprintf("%s_%d", prefix, b.sequence)
		if _, exists := b.scope.Models[name]; exists {
			continue
		}
		name = quote(name)
		b.ctes = append(b.ctes, name+" AS (\n  "+strings.ReplaceAll(sql, "\n", "\n  ")+"\n)")
		return name
	}
}

func literal(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// 只有分组、来源和筛选完全一致的列才共用一份聚合。
type draftSource struct{ keys, clauses string }

func (s draftSource) selectSQL(defs []Definition, count string) string {
	var columns []string
	if s.keys != "" {
		columns = append(columns, s.keys)
	}
	for _, d := range defs {
		columns = append(columns, d.aggregateSQL()+" AS "+quote(d.Code))
	}
	if count != "" {
		columns = append(columns, "COUNT(*) AS "+count)
	}
	return "SELECT " + strings.Join(columns, ",\n       ") + "\n" + s.clauses
}

// 同一层级宽表可有多行指向同一上级。先归并映射，再关联事实表。
func (b *draftBuilder) source(p compiled, d Definition) draftSource {
	var joins, columns, keys, conditions []string
	lookup := func(raw string, m *Mapping, hierarchy bool) string {
		key := draftMapping{*m, hierarchy}
		name := b.lookups[key]
		if name == "" {
			from, to := quote(m.From), quote(m.To)
			unique := "COUNT(*) = 1"
			if hierarchy {
				unique = "COUNT(DISTINCT " + to + ") = 1"
			}
			name = b.add("dim", "SELECT "+from+" AS raw_key, MIN("+to+") AS mapped_key\nFROM "+quote(m.Model)+"\nGROUP BY "+from+"\nHAVING "+unique+" AND COUNT("+to+") = COUNT(*)")
			b.lookups[key] = name
		}
		alias := fmt.Sprintf("d%d", len(joins)+1)
		joins = append(joins, "LEFT JOIN "+name+" AS "+alias+" ON "+raw+" = "+alias+".raw_key")
		return alias + ".mapped_key"
	}
	fields := p.sourceFields(d, func(binding Binding) string {
		col := "src." + quote(binding.Field)
		if binding.Via != nil {
			return lookup(col, binding.Via, false)
		}
		return col
	}, func(raw string, m *Mapping) string { return lookup(raw, m, true) })
	for _, key := range p.Query.Group {
		col := periodColumn(fields[key], p.groupPeriod(key))
		keys = append(keys, col)
		columns = append(columns, col+" AS "+quote(key))
	}
	for _, f := range d.Filters {
		conditions = append(conditions, "src."+quote(f.Field)+" "+f.Op+" "+literal(f.Value))
	}
	for _, key := range slices.Sorted(maps.Keys(p.Query.Where)) {
		var values []string
		for _, v := range p.Query.Where[key] {
			values = append(values, literal(v))
		}
		conditions = append(conditions, periodColumn(fields[key], p.timeKeys[key])+" IN ("+strings.Join(values, ", ")+")")
	}
	lines := []string{"FROM " + quote(d.Model) + " AS src"}
	lines = append(lines, joins...)
	if len(conditions) > 0 {
		lines = append(lines, "WHERE "+strings.Join(conditions, "\n  AND "))
	}
	if len(keys) > 0 {
		lines = append(lines, "GROUP BY "+strings.Join(keys, ", "))
	}
	return draftSource{strings.Join(columns, ",\n       "), strings.Join(lines, "\n")}
}

type draftValue struct {
	sql, absent string
}

func formulaSQL(f *Formula, left, right draftValue) draftValue {
	a, b := left.sql, right.sql
	absent := ""
	if left.absent != "" {
		absent = "(" + left.absent + " AND " + right.absent + ")"
	}
	if f.ZeroMissing {
		a = "IF(" + left.absent + ", 0, " + a + ")"
		b = "IF(" + right.absent + ", 0, " + b + ")"
	}
	if f.Op == "/" {
		b = "NULLIF(" + b + ", 0)"
	}
	value := "(" + a + " " + f.Op + " " + b + ")"
	if f.ZeroMissing {
		value = "IF(" + absent + ", NULL, " + value + ")"
	}
	return draftValue{value, absent}
}

func (b *draftBuilder) combine(p compiled) (string, error) {
	var sources, columns []string
	values := map[string]draftValue{}
	keys := map[string]string{}
	fill := slices.ContainsFunc(p.order, func(k string) bool {
		f := p.Definitions[k].Formula
		return f != nil && f.ZeroMissing
	})
	var inputs []draftSource
	grouped := map[draftSource][]Definition{}
	for _, code := range p.order {
		d := p.Definitions[code]
		if d.Formula != nil {
			continue
		}
		source := b.source(p, d)
		if grouped[source] == nil {
			inputs = append(inputs, source)
		}
		grouped[source] = append(grouped[source], d)
	}
	count := ""
	if fill {
		count = "_source_rows"
		for slices.Contains(p.order, count) || slices.Contains(p.Query.Group, count) {
			count += "_"
		}
		count = quote(count)
	}
	for _, source := range inputs {
		name := b.add("agg", source.selectSQL(grouped[source], count))
		for _, d := range grouped[source] {
			value := draftValue{sql: name + "." + quote(d.Code)}
			if fill {
				value.absent = name + "." + count + " IS NULL"
				if d.Aggregate != "COUNT" && d.Aggregate != "COUNT_DISTINCT" {
					value.absent = "COALESCE(" + name + "." + count + ", 0) = 0"
				}
			}
			values[d.Code] = value
		}
		var on []string
		for _, k := range p.Query.Group {
			next := name + "." + quote(k)
			if prior := keys[k]; prior != "" {
				on = append(on, prior+" = "+next)
				next = "COALESCE(" + prior + ", " + next + ")"
			}
			keys[k] = next
		}
		switch {
		case len(sources) == 0:
			sources = append(sources, "FROM "+name)
		case len(on) == 0:
			sources = append(sources, "JOIN "+name+" ON 1 = 1")
		default:
			sources = append(sources, "FULL OUTER JOIN "+name+" ON "+strings.Join(on, " AND "))
		}
	}
	for _, code := range p.order {
		if f := p.Definitions[code].Formula; f != nil {
			// 依赖图有复用时限制展开量。单条语句还需通过 PDQ 的词数上限。
			v := formulaSQL(f, values[f.Left], values[f.Right])
			if len(v.sql)+len(v.absent) > 32<<10 {
				return "", errors.New("指标公式展开过长")
			}
			values[code] = v
		}
	}
	for _, k := range p.Query.Group {
		columns = append(columns, keys[k]+" AS "+quote(k))
	}
	for _, k := range p.Query.Metrics {
		value := values[k].sql
		if f := p.Definitions[k].Formula; f != nil && f.Op == "/" {
			value = "ROUND(" + value + ", 10)"
		}
		columns = append(columns, value+" AS "+quote(k))
	}
	return "SELECT " + strings.Join(columns, ",\n       ") + "\n" + strings.Join(sources, "\n"), nil
}

func (p compiled) draftSQL(scope endpoint.Scope) (string, error) {
	b := draftBuilder{scope: scope, lookups: map[draftMapping]string{}}
	var sql string
	if len(p.order) == 1 {
		d := p.Definitions[p.order[0]]
		sql = b.source(p, d).selectSQL([]Definition{d}, "")
	} else {
		var err error
		sql, err = b.combine(p)
		if err != nil {
			return "", err
		}
	}
	if len(b.ctes) > 0 {
		sql = "WITH " + strings.Join(b.ctes, ",\n") + "\n" + sql
	}
	if len(p.Query.Group) > 0 {
		var names []string
		for _, k := range p.Query.Group {
			names = append(names, quote(k))
		}
		sql += "\nORDER BY " + strings.Join(names, ", ")
	}
	if _, err := endpoint.CompileStatement(sql, scope); err != nil {
		return "", err
	}
	return sql, nil
}
