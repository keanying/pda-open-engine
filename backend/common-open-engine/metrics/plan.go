/**
 * [INPUT]: 环境目录、PDS 当前账号、已保存的指标、PDQ 临时聚合、关系层级和周期规则。
 * [OUTPUT]: 校验指标依赖后再加入临时聚合。统一核验来源、筛选和单位。普通接口的动态筛选只在本次调用生效。
 * [POS]: PDT、PDQ 与 PDD 共用。不同模型只有已确认的本体映射可对齐。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

var (
	identifier  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
	denied      = errors.New("指标或依赖超出当前授权范围")
	conflict    = errors.New("版本已变更，请刷新后重试")
	unavailable = errors.New("数据源未配置或查询暂不可用")
	notReady    = errors.New("当前权限和口径下尚无完整批次，请先刷新")
)

const maxGroups = 10000
const maxMetrics = 32
const maxFilterFields = 24
const maxFilterBytes = 512

type Filter struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

type Formula struct {
	Left        string `json:"left"`
	Op          string `json:"op"`
	Right       string `json:"right"`
	ZeroMissing bool   `json:"zeroMissing,omitempty"`
}

type Definition struct {
	Name          string            `json:"name,omitempty"`
	Description   string            `json:"description,omitempty"`
	ModelRevision int64             `json:"modelRevision,omitempty"`
	Schema        map[string]string `json:"schema,omitempty"`
	Unit          string            `json:"unit,omitempty"`
	Code          string            `json:"code"`
	Model         string            `json:"model,omitempty"`
	Field         string            `json:"field,omitempty"`
	Aggregate     string            `json:"aggregate,omitempty"`
	Dimensions    map[string]string `json:"dimensions,omitempty"`
	Filters       []Filter          `json:"filters,omitempty"`
	Formula       *Formula          `json:"formula,omitempty"`
}

type Query struct {
	Hierarchy *HierarchyRef       `json:"hierarchy,omitempty"`
	Concepts  map[string]int64    `json:"concepts,omitempty"`
	Versions  map[string]int64    `json:"versions,omitempty"`
	Metrics   []string            `json:"metrics"`
	Group     []string            `json:"group"`
	Periods   map[string]string   `json:"periods,omitempty"`
	Where     map[string][]string `json:"where,omitempty"`
}

type Plan struct {
	Hierarchy   *Hierarchy            `json:"hierarchy,omitempty"`
	Concepts    map[string]Concept    `json:"concepts,omitempty"`
	Query       Query                 `json:"query"`
	Definitions map[string]Definition `json:"definitions"`
	measures    []modelMeasure
}

type compiled struct {
	Plan
	routes      map[string]route
	levelFields map[[2]string]bool
	finest      int
	bindings    map[string]map[string]Binding
	timeKeys    map[string]string
	units       map[string]string
	order       []string
	scope       map[string]auth.RowScope
	dynamic     endpoint.Filter
}

func validField(c auth.Catalog, u auth.Account, model, field string) bool {
	return identifier.MatchString(field) && slices.Contains(c.Models[model].Fields, field) && u.Data.Field(model, field)
}

func checkDefinition(c auth.Catalog, u auth.Account, d Definition) error {
	if !identifier.MatchString(d.Code) || c.Tags[d.Code] == "" || u.Data == nil || (!u.Data.AllTags && !slices.Contains(u.Data.Tags, d.Code)) {
		return denied
	}
	if f := d.Formula; f != nil {
		if d.Unit != "" || d.Model != "" || d.Field != "" || d.Aggregate != "" || len(d.Dimensions)+len(d.Filters) != 0 ||
			(f.ZeroMissing && f.Op != "+" && f.Op != "-") || !slices.Contains([]string{"+", "-", "*", "/"}, f.Op) || !identifier.MatchString(f.Left) || !identifier.MatchString(f.Right) {
			return errors.New("组合标签需指定两个指标和一个四则运算符")
		}
		return nil
	}
	return checkSource(c, u, d)
}

func checkSource(c auth.Catalog, u auth.Account, d Definition) error {
	if !identifier.MatchString(d.Model) || !validField(c, u, d.Model, d.Field) {
		return denied
	}
	if !slices.Contains([]string{"SUM", "COUNT", "COUNT_DISTINCT", "AVG", "MAX", "MIN"}, d.Aggregate) {
		return errors.New("聚合函数不受支持")
	}
	if len(d.Dimensions) > 24 || len(d.Filters) > 24 {
		return errors.New("单个指标最多 24 个维度和 24 条条件")
	}
	seen := map[string]bool{}
	for name, field := range d.Dimensions {
		if !identifier.MatchString(name) || seen[field] {
			return errors.New("维度别名无效或同一字段重复映射")
		}
		if !validField(c, u, d.Model, field) {
			return denied
		}
		seen[field] = true
	}
	for _, f := range d.Filters {
		if !validField(c, u, d.Model, f.Field) {
			return denied
		}
		if len(f.Value) > maxFilterBytes || !slices.Contains([]string{"=", "!=", ">", ">=", "<", "<="}, f.Op) {
			return errors.New("筛选条件不合法")
		}
	}
	return nil
}

func validateFilter(values []string) error {
	if len(values) == 0 || len(values) > 100 {
		return errors.New("每个筛选字段需提供 1 至 100 个值")
	}
	for _, v := range values {
		if len(v) > maxFilterBytes {
			return errors.New("筛选值超过 512 字节")
		}
	}
	return nil
}

// 只有全部依赖均通过权限检查后，才允许 PDT 展示可修复的单位问题。
type unitProblem struct{ error }

func compile(c auth.Catalog, u auth.Account, p Plan) (compiled, error) {
	out := compiled{Plan: Plan{Hierarchy: p.Hierarchy, Concepts: p.Concepts, Query: p.Query, Definitions: map[string]Definition{}}, scope: map[string]auth.RowScope{}}
	q := p.Query
	if len(q.Metrics) == 0 || len(q.Metrics) > maxMetrics || len(q.Group) > 12 || len(q.Where) > maxFilterFields {
		return out, errors.New("请选择 1 至 32 个指标，最多 12 个分组和 24 个筛选字段")
	}
	used := map[string]bool{}
	for _, name := range append(slices.Clone(q.Group), q.Metrics...) {
		if used[name] || !identifier.MatchString(name) {
			return out, errors.New("输出字段名无效或重复")
		}
		used[name] = true
	}
	for k, v := range q.Periods {
		if !slices.Contains(q.Group, k) || periodLayout(v) == "" {
			return out, errors.New("时间粒度只支持已选分组的日、月或年")
		}
	}
	for k, values := range q.Where {
		if !identifier.MatchString(k) {
			return out, errors.New("筛选字段名无效")
		}
		if err := validateFilter(values); err != nil {
			return out, err
		}
	}
	var path []string
	var visit func(string) error
	visit = func(code string) error {
		if slices.Contains(path, code) {
			return fmt.Errorf("标签循环引用 %s", strings.Join(append(path, code), " → "))
		}
		if _, ok := out.Definitions[code]; ok {
			return nil
		}
		if len(path)+len(out.Definitions)+len(p.measures) >= maxMetrics {
			return errors.New("展开后最多 32 个指标")
		}
		d, ok := p.Definitions[code]
		if !ok || code != d.Code {
			return errors.New("请确认所有引用的标签已登记且可用")
		}
		if slices.Contains(q.Group, code) {
			return errors.New("分组维度名与依赖指标编码重复，请调整维度名")
		}
		if err := checkDefinition(c, u, d); err != nil {
			return err
		}
		if f := d.Formula; f != nil {
			path = append(path, code)
			if err := visit(f.Left); err != nil {
				return err
			}
			if err := visit(f.Right); err != nil {
				return err
			}
			path = path[:len(path)-1]
		} else {
			if err := out.addScope(c, u, d.Model); err != nil {
				return err
			}
		}
		out.Definitions[code] = d
		out.order = append(out.order, code)
		return nil
	}
	for _, code := range q.Metrics {
		if err := visit(code); err != nil {
			return out, err
		}
	}
	if len(p.measures) > 0 {
		if err := out.addMeasures(c, u, p); err != nil {
			return out, err
		}
	}
	if err := out.bind(c, u); err != nil {
		return out, err
	}
	if err := out.deriveUnits(); err != nil {
		return out, unitProblem{err}
	}
	return out, nil
}
