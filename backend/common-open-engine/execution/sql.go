/**
 * [INPUT]: SQL 原文。ReadToken 保留转义、行注释、块注释和参数边界。
 * [OUTPUT]: Statement 去掉文件注释并限制单条语句。只读模式限制查询入口与写入词。
 * [POS]: PDQ 排版与两模块提交共用词法。只读身份和数据库授权仍由执行端限制。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Token struct {
	Text                       string
	Word, Comment, LineComment bool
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

func ReadToken(s string) (Token, error) {
	var t Token
	if s == "" {
		return t, errors.New("SQL 为空")
	}
	switch {
	case strings.HasPrefix(s, "--") || (s[0] == '#' && !strings.HasPrefix(s, "#{")):
		t.Comment, t.LineComment = true, true
		end := strings.IndexAny(s, "\r\n")
		if end < 0 {
			end = len(s)
		}
		t.Text = s[:end]
	case strings.HasPrefix(s, "/*"):
		end := strings.Index(s[2:], "*/")
		if end < 0 {
			return t, errors.New("SQL 注释未闭合，已保留原文")
		}
		t.Text, t.Comment = s[:end+4], true
	case s[0] == '\'' || s[0] == '"' || s[0] == '`':
		end, err := quotedEnd(s)
		if err != nil {
			return t, err
		}
		t.Text = s[:end]
	case strings.HasPrefix(s, "${") || strings.HasPrefix(s, "#{"):
		end := strings.IndexByte(s, '}')
		if end < 0 {
			return t, errors.New("SQL 参数未闭合，已保留原文")
		}
		t.Text = s[:end+1]
	default:
		if word := identifier.FindString(s); word != "" {
			if len(word) < len(s) && s[len(word)] == '\'' && (strings.HasPrefix(word, "_") || len(word) == 1 && strings.ContainsAny(word, "xXbBnNeE")) {
				end, err := quotedEnd(s[len(word):])
				if err != nil {
					return t, err
				}
				t.Text = s[:len(word)+end]
			} else {
				t.Word, t.Text = true, word
			}
		} else if n := number.FindString(s); n != "" {
			t.Text = n
		} else if p := parameter.FindString(s); p != "" {
			t.Text = p
		} else if op := operator.FindString(s); op != "" {
			t.Text = op
		} else {
			_, n := utf8.DecodeRuneInString(s)
			t.Text = s[:n]
		}
	}
	return t, nil
}

var writes = regexp.MustCompile("(?i)^(INSERT|UPDATE|DELETE|DROP|CREATE|ALTER|TRUNCATE|MERGE|REPLACE|UPSERT|GRANT|REVOKE|LOAD|CALL|EXEC|EXECUTE|COPY|INTO|OVERWRITE|ATTACH|DETACH|PRAGMA|EXPORT|IMPORT|INSTALL|SET|USE|VACUUM|UNLOAD|TRANSFORM|REFLECT|JAVA_METHOD|LOAD_EXTENSION)$")

func Statement(sql string, readOnly bool) (string, error) {
	if len(sql) > 512<<10 || strings.ContainsRune(sql, 0) || !utf8.ValidString(sql) {
		return "", errors.New("SQL 编码无效或超过 512 KB")
	}
	var b strings.Builder
	ended := false
	first := true
	for len(sql) > 0 {
		rest := strings.TrimLeftFunc(sql, unicode.IsSpace)
		if rest == "" {
			break
		}
		b.WriteString(sql[:len(sql)-len(rest)])
		t, err := ReadToken(rest)
		if err != nil {
			return "", err
		}
		sql = rest[len(t.Text):]
		if t.Comment {
			if strings.HasPrefix(t.Text, "/*!") {
				return "", errors.New("不支持可执行注释")
			}
			b.WriteByte(' ')
			continue
		}
		if ended {
			return "", errors.New("每次只允许执行一条 SQL")
		}
		if t.Text == ";" {
			ended = true
			continue
		}
		if readOnly {
			word := strings.ToUpper(t.Text)
			if first && word != "SELECT" && word != "WITH" {
				return "", errors.New("即席查询只允许 SELECT 或 WITH 查询")
			}
			if t.Word && writes.MatchString(t.Text) && !(word == "REPLACE" && strings.HasPrefix(strings.TrimSpace(sql), "(")) {
				return "", errors.New("即席查询禁止写入、外部命令或修改环境")
			}
		}
		first = false
		b.WriteString(t.Text)
	}
	if first {
		return "", errors.New("请输入 SQL 正文")
	}
	return strings.TrimSpace(b.String()), nil
}
