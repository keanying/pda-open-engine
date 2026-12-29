/**
 * [INPUT]: 平台角色、PDS 授权快照及编译时固定的查询模型目录。
 * [OUTPUT]: 判断模块入口、共享业务接口、模型、字段与行范围。校验管理员提交的策略。
 * [POS]: 统一身份层负责授权。PDG 的环境、操作角色和编辑锁继续独立校验。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"pda-open-engine/shared/samples"
)

var modules = []string{"PDA", "PDT", "PDQ", "PDD", "PDG", "PDS"}
var businessRoles = []string{"viewer", "developer", "reviewer", "publisher"}
var tagCode = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,95}$`)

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

// 上线单和任务配置由 PDG 托管。按页面归属授权，不能把整个 PDG 开给审批人。
func (a Account) allows(module, rest, method string) bool {
	if module == "pdk" {
		return !a.Managed
	}
	if module == "pdg" {
		read := method == http.MethodGet || method == http.MethodHead
		switch {
		case read && (rest == "environments" || rest == "task-policy"):
			return a.HasModule("PDG") || a.HasModule("PDS")
		case rest == "task-policy", rest == "audit":
			return a.HasModule("PDS")
		case method == http.MethodPost && (rest == "releases" || rest == "releases/compare" || rest == "releases/preview"):
			return a.HasModule("PDG")
		case rest == "releases" || strings.HasPrefix(rest, "releases/"):
			return a.HasModule("PDS")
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
	if (d.AllTags && len(d.Tags) > 0) || !unique(d.Tags, tagCode.MatchString) {
		return errors.New("标签编码无效、重复或与全部标签互斥")
	}
	return nil
}

type accessPolicy struct {
	Roles   []string    `json:"roles"`
	Modules []string    `json:"modules"`
	Data    *DataAccess `json:"data"`
}

func (p accessPolicy) validate(account Account) error {
	if p.Modules == nil || !unique(p.Modules, func(m string) bool { return slices.Contains(modules, m) }) {
		return errors.New("模块列表缺失、重复或包含未开放模块")
	}
	if len(p.Roles) == 0 || !unique(p.Roles, func(r string) bool { return slices.Contains(businessRoles, r) }) {
		return errors.New("请选择有效的业务角色，平台管理员只能由身份配置指定")
	}
	if !account.Managed && !slices.Equal(p.Roles, account.Roles) {
		return errors.New("预置账号的角色由身份配置维护")
	}
	if p.Data == nil {
		return errors.New("请提供数据权限")
	}
	return p.Data.validate()
}
