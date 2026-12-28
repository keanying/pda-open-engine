/**
 * [INPUT]: SQL 原文及 sql_catalog.go 的 sqlKeywords、sqlFunctions。
 * [OUTPUT]: scanSQL 分离单词、运算符、参数、字面量和注释。标记可规范大小写的词。
 * [POS]: 格式化前保留每个词的原文。字符串和注释内部不参与排版。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type sqlToken struct {
	text                                string
	keyword                             string
	word, comment, lineComment, ownLine bool
}

var (
	identifier = regexp.MustCompile("^[\\pL_][\\pL\\pM\\pN_$]*")
	number     = regexp.MustCompile("(?i)^(?:0x[0-9a-f]+|(?:[0-9]+(?:\\.[0-9]*)?|\\.[0-9]+)(?:e[+-]?[0-9]+)?)")
	parameter  = regexp.MustCompile("^(:[a-zA-Z_]|@@?[a-zA-Z_]|\\$[a-zA-Z_0-9])[a-zA-Z_0-9]*")
	operator   = regexp.MustCompile("^(<=>|->>|::|:=|<>|!=|<=|>=|==|&&|\\|\\||<<|>>|->|=>)")
)

// 引号成对表示转义。兼容反斜线转义和反引号标识符。
func quotedEnd(text string) (int, error) {
	for i := 1; i < len(text); i++ {
		if text[i] == '\\' {
			i++
			continue
		}
		if text[i] != text[0] {
			continue
		}
		if i+1 < len(text) && text[i+1] == text[0] {
			i++
			continue
		}
		return i + 1, nil
	}
	return 0, errors.New("SQL 引号未闭合，已保留原文")
}

func readToken(s string) (sqlToken, error) {
	var t sqlToken
	switch {
	case strings.HasPrefix(s, "--") || (s[0] == '#' && !strings.HasPrefix(s, "#{")):
		t.comment, t.lineComment = true, true
		end := strings.IndexAny(s, "\r\n")
		if end < 0 {
			end = len(s)
		}
		t.text = s[:end]
	case strings.HasPrefix(s, "/*"):
		end := strings.Index(s[2:], "*/")
		if end < 0 {
			return t, errors.New("SQL 注释未闭合，已保留原文")
		}
		t.text, t.comment = s[:end+4], true
	case s[0] == '\'' || s[0] == '"' || s[0] == '`':
		end, err := quotedEnd(s)
		if err != nil {
			return t, err
		}
		t.text = s[:end]
	case strings.HasPrefix(s, "${") || strings.HasPrefix(s, "#{"):
		end := strings.IndexByte(s, '}')
		if end < 0 {
			return t, errors.New("SQL 参数未闭合，已保留原文")
		}
		t.text = s[:end+1]
	default:
		if word := identifier.FindString(s); word != "" {
			if len(word) < len(s) && s[len(word)] == '\'' && (strings.HasPrefix(word, "_") || len(word) == 1 && strings.ContainsAny(word, "xXbBnNeE")) {
				end, err := quotedEnd(s[len(word):])
				if err != nil {
					return t, err
				}
				t.text = s[:len(word)+end]
			} else {
				t.word, t.text = true, word
			}
		} else if n := number.FindString(s); n != "" {
			t.text = n
		} else if p := parameter.FindString(s); p != "" {
			t.text = p
		} else if op := operator.FindString(s); op != "" {
			t.text = op
		} else {
			_, n := utf8.DecodeRuneInString(s)
			t.text = s[:n]
		}
	}
	return t, nil
}

func scanSQL(s string) ([]sqlToken, error) {
	var tokens []sqlToken
	for len(s) > 0 {
		tail := strings.TrimLeftFunc(s, unicode.IsSpace)
		if len(tail) == 0 {
			break
		}
		t, err := readToken(tail)
		if err != nil {
			return nil, err
		}
		t.ownLine = t.comment && strings.ContainsAny(s[:len(s)-len(tail)], "\r\n")
		tokens = append(tokens, t)
		s = tail[len(t.text):]
	}
	// 限定名称和带引号的标识符保持原样。函数仅在调用时大写。
	for i, t := range tokens {
		if !t.word || i > 0 && tokens[i-1].text == "." {
			continue
		}
		next := ""
		if i+1 < len(tokens) {
			next = tokens[i+1].text
		}
		if next == "." {
			continue
		}
		name := strings.ToUpper(t.text)
		if sqlFunctions[name] && next == "(" {
			tokens[i].text = name
		} else if sqlKeywords[name] {
			tokens[i].text, tokens[i].keyword = name, name
		}
	}
	return tokens, nil
}
