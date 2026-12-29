/**
 * [INPUT]: scanSQL 提供已区分注释、标识符和关键字的词序列。
 * [OUTPUT]: formatSQL 排版查询子句、投影列、关联条件和嵌套查询。
 * [POS]: PDQ 文本格式化。圆括号隔离排版状态。缺少配对符号时返回错误。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package editor

import (
	"errors"
	"strings"
)

// 每组括号独立记录查询层级。函数参数和窗口子句保留在表达式内。
type sqlLayout struct {
	base, indent                       int
	query, columns, condition, between bool
}

func (l *sqlLayout) clause(word, previous string) bool {
	if !l.query {
		return false
	}
	switch word {
	case "SELECT", "WITH", "FROM", "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT", "OFFSET", "FETCH",
		"UNION", "INTERSECT", "EXCEPT", "INNER", "LEFT", "RIGHT", "FULL", "CROSS", "JOIN":
		if word == "JOIN" {
			switch previous {
			case "LEFT", "RIGHT", "INNER", "OUTER", "FULL", "CROSS":
				return false
			}
		}
		l.indent = l.base
		l.columns = word == "SELECT"
		l.condition = word == "WHERE" || word == "HAVING"
		l.between = false
		return true
	case "ON", "USING":
		l.indent = l.base + 1
		l.condition, l.columns, l.between = true, false, false
		return true
	case "BETWEEN":
		l.between = true
	case "AND", "OR":
		if word == "AND" && l.between {
			l.between = false
			return false
		}
		if l.condition {
			l.indent = l.base + 1
			return true
		}
	}
	return false
}

func tight(prev, t sqlToken) bool {
	switch t.text {
	case ",", ";", ")", "]", ".", "::", "[":
		return true
	case "(":
		return prev.text == "(" || prev.word && prev.keyword == ""
	}
	switch prev.text {
	case "(", "[", ".", "::":
		return true
	}
	return false
}

func isSign(prev, t sqlToken) bool {
	if t.text != "-" && t.text != "+" {
		return false
	}
	switch prev.text {
	case "", "(", ",", "=", "<", ">", "<=", ">=", "<>", "!=", "*", "/", "+", "-", "%":
		return true
	}
	switch prev.keyword {
	case "SELECT", "WHEN", "THEN", "ELSE", "BETWEEN", "AND", "OR", "LIMIT", "OFFSET":
		return true
	}
	return false
}

func formatSQL(input string) (string, error) {
	tokens, err := scanSQL(input)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	stack := []sqlLayout{{query: true}}
	var prev sqlToken
	var newline, sign bool
	unmatched := errors.New("SQL 圆括号不匹配，已保留原文")
	for i, t := range tokens {
		var next sqlToken
		if i+1 < len(tokens) {
			next = tokens[i+1]
		}
		if t.text == ")" {
			if len(stack) == 1 {
				return "", unmatched
			}
			newline = newline || stack[len(stack)-1].query
			stack = stack[:len(stack)-1]
		}
		scope := &stack[len(stack)-1]
		if scope.clause(t.keyword, prev.keyword) || t.ownLine {
			newline = true
		}
		if out.Len() > 0 {
			switch {
			case newline:
				out.WriteByte('\n')
				out.WriteString(strings.Repeat("  ", scope.indent))
			case !tight(prev, t) && (!sign || t.text == "-" || t.text == "+"):
				out.WriteByte(' ')
			}
		}
		out.WriteString(t.text)
		// 保留 SELECT 后的行内提示。独立注释在再次排版时也保持独立。
		newline = t.lineComment || t.comment && (newline || prev.keyword == "SELECT")
		switch t.text {
		case "(":
			if len(stack) > 64 {
				return "", errors.New("SQL 嵌套超过 64 层，已保留原文")
			}
			// 子查询开头可能带注释。
			j := i + 1
			for j < len(tokens) && tokens[j].comment {
				j++
			}
			query := j < len(tokens) && (tokens[j].keyword == "SELECT" || tokens[j].keyword == "WITH")
			base := scope.indent
			if query {
				base++
				newline = true
			}
			stack = append(stack, sqlLayout{base: base, indent: base, query: query})
		case ";":
			*scope = sqlLayout{base: scope.base, indent: scope.base, query: scope.query}
			newline = true
		case ",":
			newline = scope.columns && (!next.comment || next.ownLine)
		case "SELECT":
			if t.keyword != "" && next.keyword != "DISTINCT" && next.keyword != "ALL" {
				scope.indent = scope.base + 1
				newline = !next.comment || next.ownLine
			}
		case "DISTINCT", "ALL":
			if prev.keyword == "SELECT" {
				scope.indent = scope.base + 1
				newline = true
			}
		}
		if out.Len() > 4<<20 {
			return "", errors.New("格式化结果过长，已保留原文")
		}
		sign = isSign(prev, t)
		prev = t
	}
	if len(stack) != 1 {
		return "", unmatched
	}
	return out.String(), nil
}
