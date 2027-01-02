/**
 * [INPUT]: 平台只读词法、参数声明和当前调用人的可读模型。
 * [OUTPUT]: PDQ 和 PDD 共用单条 SELECT、非递归 WITH 和只读常量查询。全外连接保留单侧分组。逐表限制行列。PDQ 拒绝后按目录复核申请目标和排序来源。
 * [POS]: 不向数据库转发 SQL 原文。只输出校验过的标识符、运算符和绑定槽位。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"pda-open-engine/backend/common-open-engine/execution"
)

type parser struct {
	tokens    []string
	i         int
	err       error
	scope     Scope
	bindings  map[string]slot
	inspect   bool
	ctes      map[string][]string
	tables    map[string]Model
	filtering bool
	refs      []columnRef
	plan      Plan
	probe     *accessProbe
}
type columnRef struct{ model, field string }

type accessProbe struct {
	lookup  func(string) []string
	aliases map[string]string
	model   string
	fields  []string
}

// 仅在原编译因授权失败时复核。完整语句须通过语法和列归属检查，不构造可执行表来源。
func MissingAccess(sql string, scope Scope, lookup func(string) []string) (string, []string) {
	check := &accessProbe{lookup: lookup}
	p := parser{scope: scope, probe: check}
	if _, err := p.parseSQL(sql); err != nil {
		return "", nil
	}
	return check.model, check.fields
}

func (a *accessProbe) record(model, field string) {
	if a.model == "" {
		a.model = model
	}
	if model == a.model && field != "" && !slices.Contains(a.fields, field) {
		a.fields = append(a.fields, field)
	}
}

var slotName = regexp.MustCompile("^:[A-Za-z_][A-Za-z_0-9]*((\\[\\])?\\.[A-Za-z_][A-Za-z_0-9]*)*")

func tokenize(raw string) ([]string, error) {
	sql, err := execution.Statement(raw, true)
	if err != nil {
		return nil, err
	}
	var tokens []string
	for sql != "" {
		token, err := execution.ReadToken(sql)
		if err != nil {
			return nil, err
		}
		value := token.Text
		if strings.HasPrefix(value, ":") {
			value = slotName.FindString(sql)
			if value == "" {
				return nil, errors.New("请检查 SQL 参数名")
			}
		}
		tokens = append(tokens, value)
		if len(tokens) > 2048 {
			return nil, errors.New("SQL 过长，请拆分查询")
		}
		sql = strings.TrimLeftFunc(sql[len(value):], unicode.IsSpace)
	}
	return tokens, nil
}

func (p *parser) peek() string {
	if p.err != nil || p.i >= len(p.tokens) {
		return ""
	}
	return p.tokens[p.i]
}
func (p *parser) pop() string {
	s := p.peek()
	if s != "" {
		p.i++
	}
	return s
}
func (p *parser) take(word string) bool {
	if !strings.EqualFold(p.peek(), word) {
		return false
	}
	p.i++
	return true
}
func (p *parser) fail(msg string) {
	if p.err == nil {
		p.err = fmt.Errorf("SQL 第 %d 个词附近，%s", p.i+1, msg)
	}
}
func (p *parser) need(word string) {
	if !p.take(word) {
		p.fail("需要 " + word)
	}
}
func (p *parser) name() string {
	name := p.pop()
	if len(name) >= 2 && name[0] == '`' && name[len(name)-1] == '`' {
		name = name[1 : len(name)-1]
	}
	if !namePattern.MatchString(name) {
		p.fail("需要合法的表、列或别名")
	}
	return name
}
func (p *parser) alias(fallback string) string {
	if p.take("AS") {
		return p.name()
	}
	if slices.Contains([]string{"FROM", "WHERE", "GROUP", "LEFT", "INNER", "JOIN", "ON", "ORDER", "HAVING", "LIMIT", "RIGHT", "CROSS", "UNION", "FULL", "OFFSET"}, strings.ToUpper(p.peek())) {
		return fallback
	}
	if namePattern.MatchString(p.peek()) || strings.HasPrefix(p.peek(), "`") {
		return p.name()
	}
	return fallback
}

func compileSQL(spec Spec, scope Scope, args Args) (Plan, error) {
	p := parser{scope: scope, inspect: args == nil, bindings: slots(spec.Params, args)}
	return p.parseSQL(spec.Source.SQL)
}

func (p *parser) parseSQL(raw string) (Plan, error) {
	tokens, err := tokenize(raw)
	if err != nil {
		return Plan{}, err
	}
	p.tokens, p.ctes = tokens, map[string][]string{}
	var ctes []string
	if p.take("WITH") {
		for {
			id := p.name()
			if len(ctes) >= 6 || p.ctes[id] != nil {
				p.fail("公用表表达式过多或名称重复")
			}
			p.need("AS")
			p.need("(")
			statement, cols := p.selectSQL(true)
			p.need(")")
			if p.err != nil {
				return Plan{}, p.err
			}
			for _, f := range cols {
				p.ctes[id] = append(p.ctes[id], f.Name)
			}
			ctes = append(ctes, quote(id)+" AS ("+statement+")")
			if !p.take(",") {
				break
			}
		}
	}
	statement, columns := p.selectSQL(false)
	if p.peek() != "" {
		p.fail("仅支持只读 SELECT、明确关联条件、分组和排序")
	}
	if p.err != nil {
		return Plan{}, p.err
	}
	if len(ctes) > 0 {
		statement = "WITH " + strings.Join(ctes, ",") + " " + statement
	}
	p.plan.SQL, p.plan.Columns = statement, columns
	return p.plan, nil
}

func (p *parser) selectSQL(nested bool) (string, []Field) {
	p.tables = map[string]Model{}
	if p.probe != nil {
		p.probe.aliases = map[string]string{}
	}
	p.refs = nil
	p.need("SELECT")
	prefix := "SELECT "
	if p.take("DISTINCT") {
		prefix += "DISTINCT "
	}
	var columns []Field
	var selections []string
	seen := map[string]bool{}
	add := func(name, expr string) {
		if name == "" || seen[strings.ToLower(name)] || len(columns) >= 128 {
			p.fail("表达式请使用 AS 指定唯一列名，最多返回 128 列")
			return
		}
		seen[strings.ToLower(name)] = true
		columns = append(columns, Field{name, "SQL"})
		selections = append(selections, expr+" AS "+quote(name))
	}
	star := p.take("*")
	if !star {
		for {
			v := p.expr(1, 0)
			if v.omit {
				p.fail("返回表达式缺少参数")
			}
			name := p.alias(v.name)
			if name == "" {
				name = "column_" + strconv.Itoa(len(columns)+1)
			}
			add(name, v.text)
			if !p.take(",") {
				break
			}
		}
	}
	// 常量查询仍须通过表达式白名单。任何字段引用都必须落在已授权模型上。
	from := ""
	if p.take("FROM") {
		from = " FROM " + p.source()
	} else if star || len(p.refs) > 0 {
		p.fail("请选择来源模型")
	}
	if star {
		for alias, table := range p.tables {
			for _, col := range table.Fields {
				add(col, reference(alias, col))
			}
		}
	}
	for p.err == nil && from != "" {
		kind := " INNER JOIN "
		if p.take("LEFT") {
			p.take("OUTER")
			p.need("JOIN")
			kind = " LEFT JOIN "
		} else if p.take("FULL") {
			p.take("OUTER")
			p.need("JOIN")
			kind = " FULL OUTER JOIN "
		} else if p.take("INNER") {
			p.need("JOIN")
		} else if !p.take("JOIN") {
			break
		}
		if star {
			p.fail("关联查询请明确返回列")
		}
		from += kind + p.source()
		p.need("ON")
		on := p.expr(1, 0)
		if on.omit {
			p.fail("关联条件不允许省略")
		}
		from += " ON " + on.text
	}
	sql := prefix + strings.Join(selections, ",") + from
	if p.take("WHERE") {
		if condition := p.filterExpr(); !condition.omit {
			sql += " WHERE " + condition.text
		}
	}
	if p.take("GROUP") {
		p.need("BY")
		var keys []string
		for {
			key := p.expr(1, 0)
			if key.omit {
				p.fail("分组不能省略")
			}
			keys = append(keys, key.text)
			if !p.take(",") {
				break
			}
		}
		sql += " GROUP BY " + strings.Join(keys, ",")
	}
	if p.take("HAVING") {
		if condition := p.filterExpr(); !condition.omit {
			sql += " HAVING " + condition.text
		}
	}
	var order []string
	if p.take("ORDER") {
		p.need("BY")
		for {
			key := p.name()
			if p.take(".") {
				alias := key
				key = p.name()
				if p.probe != nil && !slices.Contains(p.tables[alias].catalog(), key) {
					p.fail("排序的表别名或字段无效")
				}
			}
			if !slices.ContainsFunc(columns, func(f Field) bool { return f.Name == key }) {
				p.fail("排序须指定查询返回的列名或别名")
			}
			term := quote(key)
			if p.take("DESC") {
				term += " DESC"
			} else {
				p.take("ASC")
			}
			order = append(order, term)
			if !p.take(",") {
				break
			}
		}
	}
	limited := p.take("LIMIT")
	if limited {
		n, err := strconv.Atoi(p.pop())
		if err != nil || n < 1 || n > 1000000 {
			p.fail("LIMIT 请使用 1 至 1000000 的整数")
		}
		sql += " ORDER BY " + stableOrder(order, columns) + " LIMIT " + strconv.Itoa(n)
	}
	if !nested {
		p.plan.Order = order
	}
	if p.err == nil {
		for _, ref := range p.refs {
			matches := 0
			for alias, table := range p.tables {
				if (ref.model == "" || alias == ref.model) && slices.Contains(table.catalog(), ref.field) {
					if p.probe != nil {
						model := p.probe.aliases[alias]
						if model != "" && !slices.Contains(p.scope.Models[model].Fields, ref.field) {
							p.probe.record(model, ref.field)
						}
					} else if !slices.Contains(table.Fields, ref.field) {
						p.err = ErrScope
						return "", nil
					}
					matches++
				}
			}
			if matches == 0 {
				p.err = ErrScope
				break
			}
			if matches > 1 {
				p.fail("关联字段同名，请使用表别名限定")
				break
			}
		}
	}
	return sql, columns
}

func (p *parser) source() string {
	name := p.name()
	alias := p.alias(name)
	if p.err != nil {
		return ""
	}
	if _, exists := p.tables[alias]; len(p.tables) >= 9 || exists {
		p.fail("表别名重复或关联超过 8 个模型")
		return ""
	}
	if fields, ok := p.ctes[name]; ok {
		p.tables[alias] = Model{Fields: fields}
		return quote(name) + " AS " + quote(alias)
	}
	if p.probe != nil {
		meta, ok := p.scope.Models[name]
		if !ok {
			meta.Fields = p.probe.lookup(name)
			if len(meta.Fields) == 0 {
				p.err = ErrScope
				return ""
			}
			p.probe.record(name, "")
		}
		p.probe.aliases[alias] = name
		p.tables[alias] = meta
		return ""
	}
	table, err := p.plan.table(p.scope, name, alias)
	if err != nil {
		p.err = err
		return ""
	}
	p.tables[alias] = p.scope.Models[name]
	return table
}
