/**
 * [INPUT]: 已冻结的任务、工作流参数与逻辑触发时间。
 * [OUTPUT]: 展开时间偏移、固定时间和旧业务日表达式。按 SQL 词法区分字面量与数值。
 * [POS]: PDG 编排和 PDQ 查询共用取值。重试不改变业务日。日志不回显普通参数值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Parameter struct {
	Name, Type, Unit, Format string
	Relative                 bool
	Value                    any
}

var paramName = regexp.MustCompile(`^[A-Za-z_][a-zA-Z0-9_.]*$`)

func ValidNames(rows []Parameter) bool {
	seen := map[string]bool{}
	for _, p := range rows {
		if len(p.Name) > 128 || seen[p.Name] || !paramName.MatchString(p.Name) {
			return false
		}
		seen[p.Name] = true
	}
	return true
}

var offsets = regexp.MustCompile(`(?i)^T([+-]\d+)?$`)
var dates = regexp.MustCompile(`^\$\[(yyyyMMdd|yyyy-MM-dd)([+-]\d+)?\]$`)
var placeholder = regexp.MustCompile(`\$\{([A-Za-z_][\w.]*)\}`)
var decimal = regexp.MustCompile(`^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?$`)
var layouts = map[string]map[string]string{
	"date":           {"yyyy-MM-dd": "2006-01-02", "yyyyMMdd": "20060102", "yyyy/MM/dd": "2006/01/02", "yyyy-MM": "2006-01", "yyyyMM": "200601"},
	"time":           {"HH:mm:ss": "15:04:05", "HH:mm": "15:04", "HHmmss": "150405", "HHmm": "1504"},
	"datetime-local": {"yyyy-MM-dd HH:mm:ss": "2006-01-02 15:04:05", "yyyyMMddHHmmss": "20060102150405", "yyyy-MM-dd HH:mm": "2006-01-02 15:04", "yyyy/MM/dd HH:mm:ss": "2006/01/02 15:04:05"},
}

type variable struct {
	value            string
	scalar, relative bool
}

type Variables map[string]variable

// 日志只显示派生时间。普通文本、固定值和凭据均不回显。
func (v Variables) Dates() string {
	var items []string
	for name, p := range v {
		if p.relative {
			items = append(items, name+"="+p.value)
		}
	}
	sort.Strings(items)
	if len(items) > 10 {
		items = append(items[:10], "…")
	}
	return strings.Join(items, " · ")
}

func offsetTime(now time.Time, amount, unit string) (time.Time, error) {
	n := 0
	if amount != "" {
		v, err := strconv.Atoi(amount)
		if err != nil || v > 10000000 || v < -10000000 {
			return now, errors.New("时间偏移超出范围")
		}
		n = v
	}
	y, m, d := now.Date()
	h, min, sec := now.Clock()
	switch unit {
	case "month":
		last := time.Date(y, m+time.Month(n)+1, 0, 0, 0, 0, 0, now.Location())
		y, m = last.Year(), last.Month()
		if d > last.Day() {
			d = last.Day()
		}
	case "day":
		d += n
	case "week":
		d += 7 * n
	case "hour":
		h += n
	case "minute":
		min += n
	case "second":
		sec += n
	default:
		return now, errors.New("无效时间单位")
	}
	t := time.Date(y, m, d, h, min, sec, 0, now.Location())
	if t.Year() < 1 || t.Year() > 9999 {
		return now, errors.New("日期超出范围")
	}
	return t, nil
}

func resolve(p Parameter, at time.Time) (string, error) {
	raw := ""
	switch p.Value.(type) {
	case nil:
	case string, bool, json.Number, int, int64, float64:
		raw = fmt.Sprint(p.Value)
	default:
		return "", errors.New("参数值须为文本、数字或布尔值")
	}
	if p.Type == "expression" {
		if m := dates.FindStringSubmatch(raw); m != nil {
			t, err := offsetTime(at, m[2], "day")
			return t.Format(layouts["date"][m[1]]), err
		}
		p.Type, p.Relative, p.Unit, p.Format = "date", true, "day", "yyyy-MM-dd"
	}
	switch p.Type {
	case "number":
		if !decimal.MatchString(raw) {
			return "", errors.New("需要数字")
		}
	case "boolean":
		if raw != "true" && raw != "false" {
			return "", errors.New("需要 true 或 false")
		}
	case "date", "time", "datetime-local":
		original := p.Format
		if p.Format == "" {
			p.Format = map[string]string{"date": "yyyy-MM-dd", "time": "HH:mm:ss", "datetime-local": "yyyy-MM-dd HH:mm:ss"}[p.Type]
		}
		layout := layouts[p.Type][p.Format]
		if layout == "" {
			return "", errors.New("无效时间格式")
		}
		if p.Relative {
			offset := offsets.FindStringSubmatch(strings.TrimSpace(raw))
			if offset == nil {
				return "", errors.New("需要 T、T+N 或 T-N")
			}
			if p.Unit == "" {
				p.Unit = "day"
				if p.Type == "time" {
					p.Unit = "hour"
				}
			}
			calendar := p.Unit == "day" || p.Unit == "week" || p.Unit == "month"
			if p.Type == "date" && !calendar || p.Type == "time" && calendar {
				return "", errors.New("时间单位和参数类型不匹配")
			}
			t, err := offsetTime(at, offset[1], p.Unit)
			return t.Format(layout), err
		}
		input := map[string]string{"date": "2006-01-02", "time": "15:04", "datetime-local": "2006-01-02T15:04"}[p.Type]
		if len(raw) == len(input)+3 && p.Type != "date" {
			input += ":05"
		}
		t, err := time.Parse(input, raw)
		if err != nil {
			return "", errors.New("日期时间无效")
		}
		if original == "" {
			return raw, nil
		}
		return t.Format(layout), nil
	case "string", "":
	default:
		return "", errors.New("未知参数类型")
	}
	return raw, nil
}

func ResolveParameters(at time.Time, groups ...[]Parameter) (Variables, error) {
	values := Variables{}
	for _, params := range groups {
		if !ValidNames(params) {
			return nil, errors.New("参数名无效或重复")
		}
		for _, p := range params {
			v, err := resolve(p, at)
			if err != nil {
				return nil, fmt.Errorf("参数 %s %w", p.Name, err)
			}
			values[p.Name] = variable{value: v, scalar: p.Type == "number" || p.Type == "boolean", relative: p.Type == "expression" || p.Relative && layouts[p.Type] != nil}
		}
	}
	return values, nil
}

func (values Variables) BindSQL(sql string) (string, error) {
	var b strings.Builder
	for sql != "" {
		rest := strings.TrimLeftFunc(sql, unicode.IsSpace)
		if rest == "" {
			break
		}
		b.WriteString(sql[:len(sql)-len(rest)])
		tok, err := ReadToken(rest)
		if err != nil {
			return "", err
		}
		sql = rest[len(tok.Text):]
		var issue error
		budget := (512 << 10) - b.Len()
		fragment := placeholder.ReplaceAllStringFunc(tok.Text, func(key string) string {
			if issue != nil {
				return ""
			}
			name := key[2 : len(key)-1]
			v, ok := values[name]
			if !ok {
				issue = fmt.Errorf("缺少任务参数 %s", name)
				return ""
			}
			budget -= len(v.value)
			if budget < 0 {
				issue = errors.New("替换后的 SQL 超过 512 KB")
				return ""
			}
			if strings.ContainsAny(v.value, "'\\;\x00\r\n") {
				issue = fmt.Errorf("参数 %s 包含不支持的字符", name)
				return ""
			}
			if strings.HasPrefix(tok.Text, "'") {
				return v.value
			}
			if key != tok.Text {
				issue = fmt.Errorf("参数 %s 仅支持值槽位", name)
				return ""
			}
			if v.scalar {
				return v.value
			}
			return "'" + v.value + "'"
		})
		if strings.Contains(fragment, "${") || strings.Contains(fragment, "#{") {
			return "", errors.New("SQL 含无效或未展开的参数")
		}
		if issue != nil {
			return "", issue
		}
		if b.Len()+len(fragment) > 512<<10 {
			return "", errors.New("替换后的 SQL 超过 512 KB")
		}
		b.WriteString(fragment)
	}
	return b.String(), nil
}
