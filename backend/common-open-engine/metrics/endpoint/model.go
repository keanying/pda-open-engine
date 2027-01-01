/**
 * [INPUT]: 环境库名、PDS 已裁剪的模型字段、行限制和已校验的请求参数。
 * [OUTPUT]: Compile 生成普通 API 的只读查询，保留返回列来源与排序。
 * [POS]: 行过滤先于关联和聚合。模型模式与 SQL 模式共用受限子查询和参数绑定。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

type Model struct {
	Fields    []string
	AllFields []string
	RowField  string
	RowValues []string
}

// 已授权字段只决定可读性。重名字段的归属取决于模型目录。
func (m Model) catalog() []string {
	if m.AllFields != nil {
		return m.AllFields
	}
	return m.Fields
}

type Scope struct {
	Database string
	Models   map[string]Model
}

type Plan struct {
	SQL     string
	Args    []any
	Columns []Field
	Order   []string
}

func quote(s string) string { return "`" + s + "`" }

// 数字不经 float64 中转。显式转换保留 StarRocks 大整数和小数的精度。
func (q *Plan) bind(v any) string {
	switch x := v.(type) {
	case json.Number:
		if n, err := x.Int64(); err == nil {
			v = n
		} else {
			_, fraction, _ := strings.Cut(x.String(), ".")
			q.Args = append(q.Args, x.String())
			return "CAST(? AS DECIMAL(38," + strconv.Itoa(len(fraction)) + "))"
		}
	}
	q.Args = append(q.Args, v)
	return "?"
}

func (q *Plan) table(scope Scope, model, alias string) (string, error) {
	meta := scope.Models[model]
	if !namePattern.MatchString(scope.Database) || !namePattern.MatchString(model) || !namePattern.MatchString(alias) || len(meta.Fields) == 0 {
		return "", ErrScope
	}
	var names []string
	for _, name := range meta.Fields {
		if !namePattern.MatchString(name) {
			return "", ErrScope
		}
		names = append(names, quote(name))
	}
	source := "(SELECT " + strings.Join(names, ",") + " FROM " + quote(scope.Database) + "." + quote(model)
	if meta.RowField != "" {
		if !namePattern.MatchString(meta.RowField) || len(meta.RowValues) == 0 {
			return "", ErrScope
		}
		var values []string
		for _, value := range meta.RowValues {
			values = append(values, q.bind(value))
		}
		source += " WHERE " + quote(meta.RowField) + " IN (" + strings.Join(values, ",") + ")"
	}
	return source + ") AS " + quote(alias), nil
}

func Compile(spec Spec, scope Scope, args Args) (Plan, error) {
	if err := spec.Validate(); err != nil {
		return Plan{}, err
	}
	var plan Plan
	var err error
	switch spec.Source.Kind {
	case "sql":
		plan, err = compileSQL(spec, scope, args)
	case "model":
		plan, err = compileModel(spec, scope, args)
	default:
		err = errors.New("标签来源须使用已登记指标")
	}
	if err == nil && (len(plan.Args) > 4096 || len(plan.SQL) > 256<<10) {
		err = errors.New("条件过多，请减少数组元素或关联字段")
	}
	return plan, err
}

func compileModel(spec Spec, scope Scope, args Args) (Plan, error) {
	var q Plan
	src := spec.Source
	main := src.Models[0]
	from, err := q.table(scope, main, main)
	if err != nil {
		return q, err
	}
	models := []string{main}
	for _, join := range src.Joins {
		if slices.Contains(models, join.Model) || len(join.Conditions) == 0 || len(join.Conditions) > 16 {
			return q, errors.New("关联模型不能重复，请配置 1 至 16 对关联字段")
		}
		other, err := q.table(scope, join.Model, join.Model)
		if err != nil {
			return q, err
		}
		var on []string
		for _, condition := range join.Conditions {
			if !slices.Contains(scope.Models[main].Fields, condition.Left) || !slices.Contains(scope.Models[join.Model].Fields, condition.Right) {
				return q, ErrScope
			}
			on = append(on, reference(main, condition.Left)+" = "+reference(join.Model, condition.Right))
		}
		from += " LEFT JOIN " + other + " ON " + strings.Join(on, " AND ")
		models = append(models, join.Model)
	}
	fields := map[string]string{}
	var columns []string
	seen := map[string]bool{}
	for _, model := range models {
		meta := scope.Models[model]
		for _, name := range meta.catalog() {
			if seen[name] {
				continue
			}
			seen[name] = true
			if !slices.Contains(meta.Fields, name) {
				continue
			}
			fields[name] = reference(model, name)
			q.Columns = append(q.Columns, Field{name, model})
			columns = append(columns, fields[name]+" AS "+quote(name))
		}
	}
	filter, err := BindFilter(spec.Params, args, func(field string, _ []any) error {
		if fields[field] == "" {
			return ErrScope
		}
		return nil
	})
	if err != nil {
		return q, err
	}
	q.SQL = "SELECT " + strings.Join(columns, ",") + " FROM " + from
	where, binds := filter.SQL(fields)
	q.Args = append(q.Args, binds...)
	if where != "" {
		q.SQL += " WHERE " + where
	}
	return q, nil
}

func reference(model, name string) string { return quote(model) + "." + quote(name) }

// 页码和页长已经过整数范围校验。全列作为并列值的次序，翻页时保持相同排序。
func (q Plan) PageSQL(fields []Field, offset, size int) string {
	var projection, order []string
	for _, field := range fields {
		projection = append(projection, quote(field.Name))
	}
	order = append(order, q.Order...)
	for _, field := range q.Columns {
		order = append(order, quote(field.Name))
	}
	return "SELECT " + strings.Join(projection, ",") + ", COUNT(*) OVER () AS " + quote("_pda_total") + " FROM (" +
		q.SQL + ") AS api_data ORDER BY " + strings.Join(order, ",") + " LIMIT " + strconv.Itoa(size) + " OFFSET " + strconv.Itoa(offset)
}
