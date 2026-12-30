/**
 * [INPUT]: 平台角色、PDS 授权快照及编译时固定的查询模型和标签目录。
 * [OUTPUT]: 判断模块入口、共享业务接口、模型、字段与行范围。校验授权策略，按集合比对有效范围。
 * [POS]: 统一身份层负责授权。发布接口按全局或本人发布资格放行。PDG 在事务内核对提交人、审批结果与环境。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"pda-open-engine/shared/samples"
)

var tagCodes = func() map[string]bool {
	var rows [][]string
	if err := json.Unmarshal(samples.Tags, &rows); err != nil {
		panic(err)
	}
	codes := map[string]bool{}
	for _, row := range rows {
		codes[row[1]] = true
	}
	return codes
}()

type RowScope struct {
	Field  string   `json:"field"`
	Values []string `json:"values"`
}

// 未指定字段范围表示可读已授权模型的全部字段。行过滤先于投影与聚合。
type DataAccess struct {
	AllModels bool                `json:"allModels"`
	Models    []string            `json:"models"`
	Fields    map[string][]string `json:"fields"`
	Rows      map[string]RowScope `json:"rows"`
	AllTags   bool                `json:"allTags"`
	Tags      []string            `json:"tags"`
	Export    bool                `json:"export"`
	DLC       bool                `json:"dlc"`
}

func (d DataAccess) Model(table string) bool {
	return d.AllModels || slices.Contains(d.Models, table)
}

func (d DataAccess) Field(table, field string) bool {
	if !d.Model(table) {
		return false
	}
	cols, limited := d.Fields[table]
	// SQLite 对 COUNT(*) 等仅访问行数的查询使用空列名。
	return field == "" || !limited || slices.Contains(cols, field)
}

func (a Account) HasModule(id string) bool { return slices.Contains(a.Modules, id) }

// PDS 功能独立鉴权。运维审批不授予任何上线权限。
func (a Account) allows(module, rest, method string) bool {
	read := method == http.MethodGet || method == http.MethodHead
	if module == "pdk" {
		return false
	}
	if module == "pdq" && (rest == "queries" || strings.HasPrefix(rest, "queries/")) && rest != "queries/options" && !a.HasFeature("query") {
		return false
	}
	if module == "pdg" {
		dev := a.HasModule("PDG")
		releases := a.HasFeature("approveRelease") || a.HasFeature("publish")
		owner := dev && a.HasFeature("pack")
		switch {
		case rest == "environments":
			return read && (dev || releases)
		case rest == "task-policy":
			return read && dev || a.HasFeature("system")
		case rest == "audit":
			return a.HasFeature("audit")
		case method == http.MethodPost && (rest == "releases" || rest == "releases/compare" || rest == "releases/preview"):
			return owner
		case rest == "releases" || strings.HasPrefix(rest, "releases/"):
			if read {
				return owner || releases
			}
			if strings.HasSuffix(rest, "/withdraw") {
				return owner || releases
			}
			if strings.HasSuffix(rest, "/deploy") {
				return a.HasFeature("publish") || a.HasFeature("publishOwn")
			}
			return a.HasFeature("approveRelease")
		}
	}
	return a.HasModule(strings.ToUpper(module))
}

var fieldsByModel = func() map[string][]string {
	var tables map[string]struct{ Fields [][]string }
	if json.Unmarshal(samples.PDQ, &tables) != nil {
		return nil
	}
	fields := make(map[string][]string, len(tables))
	for name, table := range tables {
		for _, field := range table.Fields {
			if len(field) > 0 {
				fields[name] = append(fields[name], field[0])
			}
		}
	}
	return fields
}()

func unique(values []string, allowed func(string) bool) bool {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if seen[value] || !allowed(value) {
			return false
		}
		seen[value] = true
	}
	return true
}

func (d DataAccess) validate() error {
	if (d.AllModels && len(d.Models) > 0) || !unique(d.Models, func(m string) bool { return len(fieldsByModel[m]) > 0 }) {
		return errors.New("模型不存在、重复或与全部模型互斥")
	}
	for model, fields := range d.Fields {
		if !d.Model(model) || len(fields) == 0 || !unique(fields, func(f string) bool { return slices.Contains(fieldsByModel[model], f) }) {
			return errors.New("请为已授权的模型选择有效且不重复的字段")
		}
	}
	for model, rule := range d.Rows {
		if !d.Model(model) || !slices.Contains(fieldsByModel[model], rule.Field) || len(rule.Values) == 0 || len(rule.Values) > 100 ||
			!unique(rule.Values, func(v string) bool { return len(v) > 0 && len(v) <= 256 && strings.TrimSpace(v) == v }) {
			return errors.New("行范围需要已授权的模型、有效字段和 1 至 100 个不重复的值")
		}
	}
	if (d.AllTags && len(d.Tags) > 0) || !unique(d.Tags, func(code string) bool { return tagCodes[code] }) {
		return errors.New("标签编码无效、重复或与全部标签互斥")
	}
	return nil
}

type accessPolicy struct {
	Roles    []string    `json:"roles"`
	Modules  []string    `json:"modules"`
	Features []string    `json:"features"`
	Data     *DataAccess `json:"data"`
}

// 校验已排除重复项。勾选顺序、空列表与空映射的序列化差异不产生新版本。
func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if slices.Equal(a, b) {
		return true
	}
	for _, v := range a {
		if !slices.Contains(b, v) {
			return false
		}
	}
	return true
}

func (p accessPolicy) matches(u Account) bool {
	a, b := p.Data, u.Data
	return slices.Equal(p.Roles, u.Roles) && sameSet(p.Modules, u.Modules) && sameSet(p.Features, u.Features) &&
		a.AllModels == b.AllModels && sameSet(a.Models, b.Models) && a.AllTags == b.AllTags && sameSet(a.Tags, b.Tags) &&
		a.Export == b.Export && a.DLC == b.DLC && maps.EqualFunc(a.Fields, b.Fields, sameSet) &&
		maps.EqualFunc(a.Rows, b.Rows, func(x, y RowScope) bool {
			return x.Field == y.Field && sameSet(x.Values, y.Values)
		})
}
