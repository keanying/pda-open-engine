/**
 * [INPUT]: 普通 API 编辑器提交的路径、方法、来源与分层请求参数。
 * [OUTPUT]: Spec 固定请求与返回契约。Validate 校验路由和参数树。即席查询复用来源校验。
 * [POS]: 只保存相对 API 前缀的路径。服务端独立校验前端字段。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package endpoint

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	comparisons = []string{"=", "!=", ">", ">=", "<", "<="}
	namePattern = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]{0,127}$")
	pathPattern = regexp.MustCompile("^/v[0-9]+(/[a-zA-Z0-9_-]+)+$")
	ErrScope    = errors.New("来源模型或字段未授权，请核对当前环境的数据权限")
)

type Spec struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Method string  `json:"method"`
	Source Source  `json:"source"`
	Params []Param `json:"params"`
	Fields []Field `json:"fields"`
	Paging bool    `json:"paging"`
}

type Source struct {
	Kind       string            `json:"kind"`
	SQL        string            `json:"sql,omitempty"`
	Models     []string          `json:"models,omitempty"`
	Joins      []Join            `json:"joins,omitempty"`
	Tags       []string          `json:"tags,omitempty"`
	Dimensions []string          `json:"dimensions,omitempty"`
	Concepts   map[string]int64  `json:"concepts,omitempty"`
	Periods    map[string]string `json:"periods,omitempty"`
}

type Join struct {
	Model      string      `json:"model"`
	Conditions []Condition `json:"conditions"`
}
type Condition struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

type Field struct {
	Name string `json:"name"`
	From string `json:"from"`
}

type Param struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Nullable    bool    `json:"nullable"`
	Description string  `json:"desc,omitempty"`
	Field       string  `json:"field,omitempty"`
	Op          string  `json:"op,omitempty"`
	Item        string  `json:"itemType,omitempty"`
	Children    []Param `json:"children,omitempty"`
}

func (p Param) object() bool { return p.Type == "object" || p.Item == "object" }
func (p Param) childPrefix() string {
	if p.Type == "array" {
		return p.Name + "[]."
	}
	return p.Name + "."
}

func (s Spec) Validate() error {
	if !namePattern.MatchString(s.ID) || len(s.ID) > 96 || strings.TrimSpace(s.Name) == "" || len(s.Name) > 256 {
		return errors.New("请检查 API ID 和名称")
	}
	if !pathPattern.MatchString(s.Path) || len(s.Path) > 256 || (s.Method != "GET" && s.Method != "POST") {
		return errors.New("接口路径须为 /v1/业务名 等格式，方法须为 GET 或 POST")
	}
	return s.validateSource()
}

func (s Spec) validateSource() error {
	src := s.Source
	if src.Kind != "sql" && src.SQL != "" || src.Kind != "model" && len(src.Models)+len(src.Joins) > 0 ||
		src.Kind != "tag" && len(src.Tags)+len(src.Dimensions)+len(src.Concepts)+len(src.Periods) > 0 {
		return errors.New("请仅配置当前类型的数据来源")
	}
	switch s.Source.Kind {
	case "model":
		if len(s.Source.Models) != 1 || len(s.Source.Joins) > 8 {
			return errors.New("请选择一个主模型，最多关联 8 个模型")
		}
	case "sql":
		if strings.TrimSpace(s.Source.SQL) == "" || len(s.Source.SQL) > 32768 {
			return errors.New("只读 SQL 不能为空或超过 32 KiB")
		}
	case "tag":
		if len(s.Source.Tags) == 0 {
			return errors.New("请选择已登记的标签")
		}
	default:
		return errors.New("请选择模型、标签或自定义 SQL")
	}
	count := 0
	return s.validateParams(s.Params, "", 0, &count)
}

func (s Spec) validateParams(params []Param, prefix string, depth int, count *int) error {
	*count += len(params)
	if depth > 6 || *count > 128 {
		return errors.New("请求参数最多 128 项，嵌套不超过 6 层")
	}
	seen := map[string]bool{}
	for _, p := range params {
		path := prefix + p.Name
		if !namePattern.MatchString(p.Name) || seen[p.Name] || depth == 0 && slices.Contains([]string{"apiId", "page", "pageSize"}, p.Name) {
			return fmt.Errorf("参数 %s 名称无效或重复", path)
		}
		seen[p.Name] = true
		if !slices.Contains([]string{"string", "number", "bool", "object", "array"}, p.Type) || s.Method == "GET" && (p.Type == "array" || p.Type == "object") {
			return fmt.Errorf("参数 %s 类型无效，复杂参数请使用 POST", path)
		}
		if p.Type == "array" && !slices.Contains([]string{"string", "number", "bool", "object"}, p.Item) || p.Type != "array" && p.Item != "" {
			return fmt.Errorf("参数 %s 的元素类型无效", path)
		}
		if p.object() {
			if len(p.Children) == 0 || p.Field != "" {
				return fmt.Errorf("请给 %s 配置子参数，仅叶子参数支持映射", path)
			}
			if err := s.validateParams(p.Children, prefix+p.childPrefix(), depth+1, count); err != nil {
				return err
			}
			continue
		}
		if len(p.Children) > 0 || p.Field != "" && !namePattern.MatchString(p.Field) || p.Op != "" && !slices.Contains(comparisons, p.Op) ||
			p.Type == "array" && !slices.Contains([]string{"", "=", "!="}, p.Op) {
			return fmt.Errorf("请检查参数 %s 的字段映射与运算符", path)
		}
	}
	return nil
}

// 仅用重新解析的来源描述输出列。防止重名列在授权收窄时被另一个模型接替。
func Select(fields, available []Field) ([]Field, error) {
	if len(fields) == 0 || len(fields) > 128 {
		return nil, errors.New("请选择 1 至 128 个返回字段")
	}
	seen := map[string]bool{}
	selected := make([]Field, 0, len(fields))
	for _, f := range fields {
		if !namePattern.MatchString(f.Name) || seen[strings.ToLower(f.Name)] {
			return nil, errors.New("返回字段无效或重名，请设置不同别名")
		}
		i := slices.IndexFunc(available, func(col Field) bool { return f.Name == col.Name })
		if i < 0 || f.From != "" && f.From != available[i].From {
			return nil, ErrScope
		}
		seen[strings.ToLower(f.Name)] = true
		selected = append(selected, available[i])
	}
	return selected, nil
}
