/**
 * [INPUT]: 已校验的参数树、实际值与调用方提供的允许字段。
 * [OUTPUT]: BindFilter 保留嵌套条件的 AND 与 OR。SQL 在读取前绑定每个模型的实际列。
 * [POS]: 模型和标签共用参数语义。筛选值进入驱动绑定，不进入 SQL 文本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"errors"
	"slices"
	"strings"
)

// 先固定参数顺序，再把同一筛选树应用到每个来源的分组表达式。
type Filter struct {
	root predicate
	args []any
}

type predicate struct {
	field string
	op    string
	parts []predicate
}

func (f Filter) SQL(columns map[string]string) (string, []any) {
	return f.root.render(columns), f.args
}

func (p predicate) render(columns map[string]string) string {
	if p.field != "" {
		return columns[p.field] + " " + p.op
	}
	if len(p.parts) == 0 {
		return ""
	}
	terms := make([]string, 0, len(p.parts))
	for _, part := range p.parts {
		terms = append(terms, part.render(columns))
	}
	if len(terms) == 1 {
		return terms[0]
	}
	return "(" + strings.Join(terms, p.op) + ")"
}

// check 对未传值的字段也执行，防止参数映射指向未授权的列。
func BindFilter(params []Param, values Args, check func(field string, values []any) error) (Filter, error) {
	var q Plan
	var walk func([]Param, Args) (predicate, error)
	walk = func(items []Param, data Args) (predicate, error) {
		group := predicate{op: " AND "}
		for _, p := range items {
			v := data[p.Name]
			if p.object() {
				children, ok := v.([]any)
				if !ok {
					children = []any{v}
				}
				either := predicate{op: " OR "}
				for _, item := range children {
					object, _ := item.(Args)
					part, err := walk(p.Children, object)
					if err != nil {
						return predicate{}, err
					}
					if len(part.parts) > 0 {
						either.parts = append(either.parts, part)
					}
				}
				if len(either.parts) > 0 {
					group.parts = append(group.parts, either)
				}
				continue
			}
			if p.Field == "" {
				continue
			}
			values, array := v.([]any)
			if v != nil && !array {
				values = []any{v}
			}
			if err := check(p.Field, values); err != nil {
				return predicate{}, err
			}
			if len(values) == 0 {
				continue
			}
			if len(q.Args)+len(values) > 4096 {
				return predicate{}, errors.New("筛选值超过 4096 个，请减少数组元素")
			}
			op := p.Op
			if op == "" {
				op = "="
			}
			if !slices.Contains(comparisons, op) {
				return predicate{}, errors.New("参数运算符无效")
			}
			if array {
				var binds []string
				for _, value := range values {
					binds = append(binds, q.bind(value))
				}
				op = "IN"
				if p.Op == "!=" {
					op = "NOT IN"
				}
				op += " (" + strings.Join(binds, ",") + ")"
			} else {
				op += " " + q.bind(v)
			}
			group.parts = append(group.parts, predicate{field: p.Field, op: op})
		}
		return group, nil
	}
	root, err := walk(params, values)
	return Filter{root: root, args: q.Args}, err
}
