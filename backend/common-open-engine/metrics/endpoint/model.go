/**
 * [INPUT]: 环境库名、PDS 已裁剪的模型字段、行限制和已校验的请求参数。
 * [OUTPUT]: CompileModel 为 PDT 编译单表预览。Compile 与 CompileStatement 按输出列排序。计划只登记通过校验的物理来源供 PDQ 审计。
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
	Models  []string `json:"-"`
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
	if !slices.Contains(q.Models, model) {
		q.Models = append(q.Models, model)
	}
	return source + ") AS " + quote(alias), nil
}

func Compile(spec Spec, scope Scope, args Args) (Plan, error) {
	if err := spec.Validate(); err != nil {
		return Plan{}, err
	}
	return compileSource(spec, scope, args)
}

// CompileModel 只读一张已授权的物理表，不接收调用方的 SQL、参数或关联。
func CompileModel(code string, scope Scope) (Plan, error) {
	spec := Spec{Source: Source{Kind: "model", Models: []string{code}}}
	return compileSource(spec, scope, Args{})
}

// CompileStatement 与 API 共用 SQL 边界。即席分析没有 API 参数或发布元数据。
func CompileStatement(sql string, scope Scope) (Plan, error) {
	spec := Spec{Source: Source{Kind: "sql", SQL: sql}}
	if err := spec.validateSource(); err != nil {
		return Plan{}, err
	}
	return compileSource(spec, scope, Args{})
}

func compileSource(spec Spec, scope Scope, args Args) (Plan, error) {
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
	return q.page(fields, offset, size, true)
}

// PreviewSQL 只多取一行判断截断，避免为快照强制全量计数。
func (q Plan) PreviewSQL(limit int) string {
	return q.page(q.Columns, 0, limit+1, false)
}

// 显式排序优先。只用输出列补齐顺序，避免受未选择列或调用方额外授权影响。
// 语句内的 LIMIT 也必须先补齐顺序，确保并列行被截取时，预览与调用选择同一组记录。
func stableOrder(order []string, fields []Field) string {
	terms := slices.Clone(order)
	seen := make(map[string]bool, len(order))
	for _, term := range order {
		seen[strings.TrimSuffix(term, " DESC")] = true
	}
	for _, field := range fields {
		if key := quote(field.Name); !seen[key] {
			terms = append(terms, key)
		}
	}
	return strings.Join(terms, ",")
}

func (q Plan) page(fields []Field, offset, size int, count bool) string {
	var projection []string
	for _, field := range fields {
		projection = append(projection, quote(field.Name))
	}
	if count {
		projection = append(projection, "COUNT(*) OVER () AS "+quote("_pda_total"))
	}
	return "SELECT " + strings.Join(projection, ",") + " FROM (" +
		q.SQL + ") AS api_data ORDER BY " + stableOrder(q.Order, fields) + " LIMIT " + strconv.Itoa(size) + " OFFSET " + strconv.Itoa(offset)
}
