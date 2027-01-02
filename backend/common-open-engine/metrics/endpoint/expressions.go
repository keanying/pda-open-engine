/**
 * [INPUT]: sql.go 的词法流、参数声明与已校验的请求值。
 * [OUTPUT]: 按优先级生成受限表达式，将常量与参数写入驱动绑定列表。三参 IF 区分缺行和空值。
 * [POS]: 语法树只在布尔边界移除空筛选。数组仅允许在 IN 内展开。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

type expression struct {
	text string
	name string
	omit bool
}

var precedence = map[string]int{
	"OR": 1, "AND": 2,
	"=": 3, "!=": 3, "<>": 3, "<": 3, "<=": 3, ">": 3, ">=": 3, "IS": 3, "LIKE": 3, "IN": 3, "NOT": 3, "BETWEEN": 3,
	"+": 4, "-": 4, "*": 5, "/": 5, "%": 5,
}
var numeric = regexp.MustCompile("^[0-9]{1,38}([.][0-9]{1,38})?$")

func (p *parser) filterExpr() expression {
	p.filtering = true
	value := p.expr(1, 0)
	p.filtering = false
	return value
}

func (p *parser) slot(name string) slot {
	b, ok := p.bindings[name]
	if !ok {
		p.fail("请先声明参数 " + name)
	}
	if b.optional && !p.filtering {
		p.fail("可空参数仅支持 WHERE 和 HAVING 条件")
	}
	return b
}

func (p *parser) expr(minPrec, depth int) expression {
	if p.err != nil {
		return expression{}
	}
	if depth > 32 {
		p.fail("表达式嵌套过深")
		return expression{}
	}
	start := len(p.plan.Args)
	left := p.atom(depth)
	if left.omit {
		p.plan.Args = p.plan.Args[:start]
	}
	for p.err == nil {
		op := strings.ToUpper(p.peek())
		rank := precedence[op]
		if rank < minPrec {
			break
		}
		p.pop()
		negate := ""
		if op == "NOT" {
			op = strings.ToUpper(p.pop())
			if !slices.Contains([]string{"LIKE", "IN", "BETWEEN"}, op) {
				p.fail("NOT 后需要 LIKE、BETWEEN 或 IN")
				break
			}
			negate = "NOT "
		}
		var right expression
		switch op {
		case "IS":
			if p.take("NOT") {
				right.text = "NOT "
			}
			p.need("NULL")
			right.text += "NULL"
		case "IN":
			right = p.in(depth + 1)
		case "BETWEEN":
			low := p.expr(rank+1, depth+1)
			p.need("AND")
			high := p.expr(rank+1, depth+1)
			right = expression{text: low.text + " AND " + high.text, omit: low.omit || high.omit}
		default:
			right = p.expr(rank+1, depth+1)
		}
		if rank <= 2 {
			if left.omit {
				left = right
				continue
			}
			if right.omit {
				continue
			}
		}
		if right.omit || left.omit {
			p.plan.Args = p.plan.Args[:start]
			left = expression{omit: true}
			continue
		}
		left = expression{text: "(" + left.text + " " + negate + op + " " + right.text + ")"}
	}
	return left
}

func (p *parser) in(depth int) expression {
	p.need("(")
	var values []string
	if name, ok := strings.CutPrefix(p.peek(), ":"); ok && p.bindings[name].multi {
		p.pop()
		p.need(")")
		for _, v := range p.slot(name).values {
			values = append(values, p.plan.bind(v))
		}
		if len(values) == 0 {
			if p.inspect {
				return expression{text: "(NULL)"}
			}
			return expression{omit: true}
		}
	} else {
		for {
			v := p.expr(4, depth+1)
			if !v.omit {
				values = append(values, v.text)
			}
			if !p.take(",") {
				break
			}
		}
		p.need(")")
		if len(values) == 0 {
			return expression{omit: true}
		}
	}
	return expression{text: "(" + strings.Join(values, ",") + ")"}
}

func (p *parser) atom(depth int) expression {
	if p.take("(") {
		e := p.expr(1, depth+1)
		p.need(")")
		return e
	}
	if p.take("NOT") {
		e := p.expr(3, depth+1)
		return expression{text: "NOT (" + e.text + ")", omit: e.omit}
	}
	if p.take("-") {
		e := p.expr(6, depth+1)
		return expression{text: "-(" + e.text + ")", omit: e.omit}
	}
	text := p.peek()
	if name, ok := strings.CutPrefix(text, ":"); ok {
		p.pop()
		b := p.slot(name)
		if b.multi {
			p.fail("数组参数须单独放入 IN (...)")
		}
		if len(b.values) == 0 {
			if p.inspect {
				return expression{text: "NULL"}
			}
			return expression{omit: true}
		}
		return expression{text: p.plan.bind(b.values[0])}
	}
	if numeric.MatchString(text) {
		if len(strings.ReplaceAll(text, ".", "")) > 38 {
			p.fail("数字最多 38 位")
		}
		p.pop()
		return expression{text: p.plan.bind(json.Number(text))}
	}
	if strings.HasPrefix(text, "'") && strings.HasSuffix(text, "'") && len(text) >= 2 {
		if strings.Contains(text, "\\") {
			p.fail("字符串请用两个单引号转义，动态值请用参数")
		}
		p.pop()
		return expression{text: p.plan.bind(strings.ReplaceAll(text[1:len(text)-1], "''", "'"))}
	}
	if p.take("NULL") || p.take("TRUE") || p.take("FALSE") {
		return expression{text: strings.ToUpper(text)}
	}
	name := p.name()
	if p.take("(") {
		return p.function(strings.ToUpper(name), depth)
	}
	ref := columnRef{field: name}
	sql := quote(name)
	if p.take(".") {
		ref.model = name
		ref.field = p.name()
		sql = reference(name, ref.field)
	}
	p.refs = append(p.refs, ref)
	return expression{text: sql, name: ref.field}
}

func (p *parser) function(name string, depth int) expression {
	switch name {
	case "IF":
		condition := p.expr(1, depth+1)
		p.need(",")
		yes := p.expr(1, depth+1)
		p.need(",")
		no := p.expr(1, depth+1)
		p.need(")")
		return expression{text: "CASE WHEN " + condition.text + " THEN " + yes.text + " ELSE " + no.text + " END", omit: condition.omit || yes.omit || no.omit}
	case "COUNT", "SUM", "AVG", "MIN", "MAX", "ROUND", "ABS", "COALESCE", "IFNULL", "NULLIF", "LOWER", "UPPER", "LENGTH", "TRIM", "SUBSTR", "SUBSTRING", "CONCAT", "DATE", "DATE_FORMAT", "YEAR", "MONTH", "DAY":
	default:
		p.fail("不支持该函数，请使用常用聚合、日期或文本函数")
		return expression{}
	}
	if name == "COUNT" && p.take("*") {
		p.need(")")
		return expression{text: "COUNT(*)"}
	}
	prefix := ""
	if p.take("DISTINCT") {
		prefix = "DISTINCT "
	}
	var args []string
	missing := false
	for {
		part := p.expr(1, depth+1)
		missing = missing || part.omit
		args = append(args, part.text)
		if !p.take(",") {
			break
		}
	}
	p.need(")")
	return expression{text: name + "(" + prefix + strings.Join(args, ",") + ")", omit: missing}
}
