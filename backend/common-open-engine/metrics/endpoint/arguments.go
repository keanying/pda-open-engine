/**
 * [INPUT]: 正式调用和会话调试的原始 JSON 或 GET 参数。
 * [OUTPUT]: ReadObject 拒绝重复键。Arguments 校验标量、嵌套对象、数组和分页。
 * [POS]: 调试与正式调用共用同一入口。数字在绑定之前保持原文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type Args map[string]any

type Problem struct {
	Code int
	Msg  string
}

func wrong(path, expected string) *Problem {
	return &Problem{4002, fmt.Sprintf("参数 %s 应为 %s", path, expected)}
}
func missing(path string) *Problem { return &Problem{4001, "参数 " + path + " 不能为空"} }

var badObject = errors.New("请提交无重复键的 JSON 对象")
var decimalPattern = regexp.MustCompile("^-?[0-9]{1,38}([.][0-9]{1,38})?$")

func ReadObject(r io.Reader) (Args, error) {
	d := json.NewDecoder(r)
	d.UseNumber()
	v, err := readJSON(d, 0)
	args, ok := v.(Args)
	if err != nil || !ok || d.Decode(new(any)) != io.EOF {
		return nil, badObject
	}
	return args, nil
}

func readJSON(d *json.Decoder, depth int) (any, error) {
	if depth > 16 {
		return nil, badObject
	}
	token, err := d.Token()
	if err != nil {
		return nil, badObject
	}
	switch token {
	case json.Delim('{'):
		obj := Args{}
		for d.More() {
			key, err := d.Token()
			k, ok := key.(string)
			if _, exists := obj[k]; !ok || exists || err != nil || len(obj) >= 131 {
				return nil, badObject
			}
			v, err := readJSON(d, depth+1)
			if err != nil {
				return nil, err
			}
			obj[k] = v
		}
		_, err = d.Token()
		return obj, err
	case json.Delim('['):
		var values []any
		for d.More() {
			if len(values) >= 500 {
				return nil, errors.New("数组不能超过 500 项")
			}
			v, err := readJSON(d, depth+1)
			if err != nil {
				return nil, err
			}
			values = append(values, v)
		}
		_, err = d.Token()
		return values, err
	}
	return token, nil
}

type Input struct {
	Page   int
	Size   int
	Values Args
}

func (s Spec) Arguments(raw Args) (Input, *Problem) {
	in := Input{Page: 1, Size: 50}
	if raw["apiId"] == nil || raw["apiId"] == "" {
		return in, missing("apiId")
	}
	if raw["apiId"] != s.ID {
		return in, &Problem{4041, "API 不存在或未上线"}
	}
	delete(raw, "apiId")
	query := s.Method == "GET"
	if s.Paging {
		for _, item := range []struct {
			name string
			dest *int
			max  int
		}{{"page", &in.Page, 1000000}, {"pageSize", &in.Size, 500}} {
			v, ok := raw[item.name]
			if !ok {
				continue
			}
			delete(raw, item.name)
			str, number := v.(json.Number)
			if q, ok := v.(string); ok && query {
				str, number = json.Number(q), true
			}
			n, err := strconv.Atoi(string(str))
			if !number || err != nil || n < 1 || n > item.max {
				return in, wrong(item.name, fmt.Sprintf("1 至 %d 的整数", item.max))
			}
			*item.dest = n
		}
	}
	var problem *Problem
	in.Values, problem = checkArgs(s.Params, raw, query, "")
	return in, problem
}

func checkArgs(params []Param, raw Args, query bool, prefix string) (Args, *Problem) {
	out := Args{}
	for _, p := range params {
		v := raw[p.Name]
		delete(raw, p.Name)
		path := prefix + p.Name
		text, isText := v.(string)
		array, isArray := v.([]any)
		if v == nil || isText && (query || p.Type == "string") && strings.TrimSpace(text) == "" || p.Type == "array" && isArray && len(array) == 0 {
			if !p.Nullable {
				return nil, missing(path)
			}
			continue
		}
		if p.Type == "array" {
			if !isArray {
				return nil, wrong(path, p.Type)
			}
			values := make([]any, 0, len(array))
			for index, elem := range array {
				value, problem := scalar(p.Item, p.Children, elem, false, fmt.Sprintf("%s[%d]", path, index))
				if problem != nil {
					return nil, problem
				}
				values = append(values, value)
			}
			out[p.Name] = values
		} else {
			value, problem := scalar(p.Type, p.Children, v, query, path)
			if problem != nil {
				return nil, problem
			}
			out[p.Name] = value
		}
	}
	for key := range raw {
		return nil, &Problem{4002, "未声明的参数 " + prefix + key}
	}
	return out, nil
}

func scalar(kind string, children []Param, raw any, query bool, path string) (any, *Problem) {
	switch kind {
	case "object":
		if value, ok := raw.(Args); ok {
			return checkArgs(children, value, false, path+".")
		}
	case "string":
		if value, ok := raw.(string); ok && len(value) <= 8192 {
			return value, nil
		}
	case "bool":
		if _, ok := raw.(bool); ok {
			return raw, nil
		}
		if query && (raw == "true" || raw == "false") {
			return raw == "true", nil
		}
	case "number":
		value, ok := raw.(json.Number)
		if text, isText := raw.(string); isText && query {
			value, ok = json.Number(text), true
		}
		if ok && decimalPattern.MatchString(string(value)) && len(strings.NewReplacer("-", "", ".", "").Replace(string(value))) <= 38 {
			return value, nil
		}
	}
	return nil, wrong(path, kind)
}

// SQL 中的数组槽位展开成多个绑定值。对象数组下的字段按声明路径提取。
type slot struct {
	multi    bool
	optional bool
	values   []any
}

func slots(params []Param, values Args) map[string]slot {
	bindings := map[string]slot{}
	var visit func([]Param, Args, string, bool, bool)
	visit = func(items []Param, v Args, prefix string, many, optional bool) {
		for _, p := range items {
			value := v[p.Name]
			if p.object() {
				if p.Type == "array" {
					children, _ := value.([]any)
					if len(children) == 0 {
						visit(p.Children, nil, prefix+p.childPrefix(), true, optional || p.Nullable)
					}
					for _, c := range children {
						visit(p.Children, c.(Args), prefix+p.childPrefix(), true, optional || p.Nullable)
					}
				} else {
					child, _ := value.(Args)
					visit(p.Children, child, prefix+p.childPrefix(), many, optional || p.Nullable)
				}
				continue
			}
			key := prefix + p.Name
			b := bindings[key]
			b.multi = many || p.Type == "array"
			b.optional = optional || p.Nullable
			if value != nil {
				if p.Type == "array" {
					b.values = append(b.values, value.([]any)...)
				} else {
					b.values = append(b.values, value)
				}
			}
			bindings[key] = b
		}
	}
	visit(params, values, "", false, false)
	return bindings
}
