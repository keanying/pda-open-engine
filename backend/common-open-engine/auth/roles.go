/**
 * [INPUT]: shared 的八类角色定义、环境授权目录及账号授权快照。
 * [OUTPUT]: 生成角色默认权限，校验功能和模块上限。超级管理员固定全量数据范围。按开发角色和打包授权推导本人发布资格。按环境判定运维资格。
 * [POS]: PDS 控制角色分配。PDG 按具体功能鉴权，普通授权按环境保存。超级管理员按角色恢复。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"errors"
	"slices"

	"pda-open-engine/shared"
)

type roleSpec struct {
	Modules  []string
	Features []string
	FullData bool
}

// 全量权限只覆盖当前环境目录。导出仍走审批，DLC 仍需环境启用。
func (spec roleSpec) dataAccess() *DataAccess {
	d := emptyData()
	if spec.FullData {
		d.AllModels, d.AllTags, d.Export, d.DLC = true, true, true, true
	}
	return d
}

var profiles = func() map[string]roleSpec {
	var rules struct{ Roles map[string]roleSpec }
	if err := json.Unmarshal(shared.Permissions, &rules); err != nil {
		panic(err)
	}
	return rules.Roles
}()

func privileged(role string) bool {
	return role == "superadmin" || role == "admin" || role == "ops"
}

// 兼容原来的只读、独立审批人与发布人。旧账号不因此获得账号管理权限。
func profile(roles []string) (string, roleSpec, bool) {
	if len(roles) == 1 {
		if spec, ok := profiles[roles[0]]; ok {
			return roles[0], spec, true
		}
		if roles[0] == "viewer" {
			return "ordinary", profiles["ordinary"], true
		}
	}
	if !unique(roles, func(string) bool { return true }) {
		return "", roleSpec{}, false
	}
	if len(roles) == 2 && slices.Contains(roles, "viewer") && slices.Contains(roles, "developer") {
		return "developer", profiles["developer"], true
	}
	var features []string
	for _, role := range roles {
		switch role {
		case "reviewer":
			features = append(features, "approveRelease")
		case "publisher":
			features = append(features, "publish", "operate")
		case "developer":
			features = append(features, "query", "develop", "pack")
		case "viewer":
		default:
			return "", roleSpec{}, false
		}
	}
	if len(features) == 0 {
		return "", roleSpec{}, false
	}
	return "admin", roleSpec{Modules: profiles["admin"].Modules, Features: features}, true
}

func (a Account) HasFeature(feature string) bool {
	features := a.Features
	if features == nil {
		_, spec, _ := profile(a.Roles)
		features = spec.Features
	}
	// 本人发布随开发账号的打包权限收回。该资格不授予全量上线单访问权。
	if feature == "publishOwn" {
		return slices.Contains(a.Roles, "developer") && a.HasModule("PDG") && slices.Contains(features, "pack")
	}
	return slices.Contains(features, feature)
}

// 只在受控环境使用临时运维权限，禁止据此编辑代码或处理上线单。
func (a Account) CanOperate(stage string) bool {
	return a.HasFeature("operate") || a.HasFeature("requestOps") && slices.Contains(a.OperationStages, stage)
}

func (a Account) MayManage(target Account, role string) bool {
	if !a.HasFeature("grant") {
		return false
	}
	if a.HasFeature("elevate") {
		return true
	}
	return target.ID != a.ID && (len(target.Roles) == 0 || !privileged(target.Roles[0])) && !privileged(role)
}

func (p *accessPolicy) validate(account Account, catalog Catalog) error {
	if len(p.Roles) != 1 {
		return errors.New("请选择一个平台角色")
	}
	role := p.Roles[0]
	spec, ok := profiles[role]
	if !ok {
		return errors.New("未知的平台角色")
	}
	if !account.Managed && !slices.Equal(p.Roles, account.Roles) {
		return errors.New("预置账号的角色由身份配置维护")
	}
	if p.Modules == nil || !unique(p.Modules, func(m string) bool { return slices.Contains(spec.Modules, m) }) {
		return errors.New("模块缺失、重复或超过角色范围")
	}
	if p.Features == nil {
		p.Features = slices.Clone(spec.Features)
	}
	if !unique(p.Features, func(k string) bool {
		return slices.Contains(spec.Features, k) && (account.Managed || account.Features == nil || slices.Contains(account.Features, k))
	}) {
		return errors.New("功能重复或超过角色范围")
	}
	if spec.FullData && (len(p.Features) != len(spec.Features) || len(p.Modules) != len(spec.Modules)) {
		return errors.New("超级管理员须保留完整管理权限")
	}
	if p.Data == nil {
		return errors.New("请提供数据权限")
	}
	if spec.FullData && (!p.Data.AllModels || !p.Data.AllTags || !p.Data.Export || !p.Data.DLC || len(p.Data.Fields)+len(p.Data.Rows) != 0) {
		return errors.New("超级管理员固定拥有全部数据权限，不能单独收窄")
	}
	if !slices.Contains(p.Modules, "PDQ") && (p.Data.Export || p.Data.DLC) {
		return errors.New("请先开放 PDQ 再授予导出或 DLC 权限")
	}
	if role == "ordinary" && (p.Data.AllTags || p.Data.AllModels || len(p.Data.Models) > 0 || len(p.Data.Tags) > 0) {
		return errors.New("普通角色仅可进入工作台，不能分配业务数据")
	}
	return p.Data.validate(catalog)
}

// 原授权快照缺少功能列表。迁移时仅保留与角色上限相交的权限。
func (p *accessPolicy) restore(u Account, catalog Catalog) error {
	// 历史快照可能只含管理功能。只按已核实的当前角色恢复，不能从旧角色继承。
	if _, spec, ok := profile(u.Roles); ok && spec.FullData && slices.Equal(u.Roles, p.Roles) {
		p.Modules, p.Features, p.Data = slices.Clone(spec.Modules), slices.Clone(spec.Features), spec.dataAccess()
	}
	if p.Features == nil {
		role, spec, ok := profile(p.Roles)
		if !ok || p.Data == nil {
			return errors.New("旧授权角色无效")
		}
		p.Roles = []string{role}
		p.Features = slices.Clone(spec.Features)
		if role != "superadmin" && !slices.Contains(p.Modules, "PDS") {
			p.Features = slices.DeleteFunc(p.Features, func(k string) bool { return k == "approveRelease" || k == "publish" })
		}
		p.Modules = slices.DeleteFunc(p.Modules, func(m string) bool { return !slices.Contains(spec.Modules, m) })
		if role == "ordinary" {
			p.Data = emptyData()
		}
		if !slices.Contains(p.Modules, "PDQ") {
			p.Data.Export = false
			p.Data.DLC = false
		}
	}
	if !u.Managed && u.Features != nil {
		p.Features = slices.DeleteFunc(p.Features, func(k string) bool { return !slices.Contains(u.Features, k) })
	}
	if p.Data != nil {
		catalog.restrict(p.Data)
	}
	return p.validate(u, catalog)
}

func emptyData() *DataAccess { return &DataAccess{Models: []string{}, Tags: []string{}} }
