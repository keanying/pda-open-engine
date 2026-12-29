/**
 * [INPUT]: execution.ReadToken 读取原文。sql_catalog.go 提供 sqlKeywords、sqlFunctions。
 * [OUTPUT]: scanSQL 分离单词、运算符、参数、字面量和注释。标记可规范大小写的词。
 * [POS]: 格式化前保留每个词的原文。字符串和注释内部不参与排版。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package editor

import (
	"strings"
	"unicode"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
)

type sqlToken struct {
	text                                string
	keyword                             string
	word, comment, lineComment, ownLine bool
}

func scanSQL(s string) ([]sqlToken, error) {
	var tokens []sqlToken
	for len(s) > 0 {
		tail := strings.TrimLeftFunc(s, unicode.IsSpace)
		if len(tail) == 0 {
			break
		}
		raw, err := execution.ReadToken(tail)
		t := sqlToken{text: raw.Text, word: raw.Word, comment: raw.Comment, lineComment: raw.LineComment}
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
