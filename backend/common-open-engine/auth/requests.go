/**
 * [INPUT]: 角色能力、当前授权版本、环境授权目录和审批记录。
 * [OUTPUT]: 定义数据、运维与导出申请。已有模型仅追加缺失字段，保留原行范围。
 * [POS]: 领域规则不读写数据库。登录与审批接口使用同一份规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

const dayMillis int64 = 86400000

// 查询失败时只提供本人可申请的目标。错误原因不进入申请参数。
type MissingAccess struct {
	Kind   string   `json:"kind"`
	Asset  string   `json:"asset"`
	Fields []string `json:"fields,omitempty"`
	Cause  error    `json:"-"`
}

func (e *MissingAccess) Error() string { return e.Cause.Error() }
func (e *MissingAccess) Unwrap() error { return e.Cause }

type RequestInput struct {
	Kind   string    `json:"kind"`
	Asset  string    `json:"asset"`
	Fields []string  `json:"fields,omitempty"`
	Row    *RowScope `json:"row,omitempty"`
	Days   int       `json:"days"`
	Reason string    `json:"reason"`
}

type decision struct {
	Action  string `json:"action"`
	Actor   string `json:"actor"`
	Name    string `json:"name"`
	Comment string `json:"comment,omitempty"`
	Time    int64  `json:"time"`
}

type application struct {
	RequestInput
	FieldOnly     bool       `json:"fieldOnly,omitempty"`
	ID            string     `json:"id"`
	Owner         string     `json:"owner"`
	Name          string     `json:"name"`
	Revision      int64      `json:"revision"`
	State         string     `json:"state"`
	Created       int64      `json:"created"`
	Until         int64      `json:"until"`
	Trail         []decision `json:"trail"`
	Format        string     `json:"format,omitempty"`
	Total         int        `json:"total,omitempty"`
	SnapshotScope string     `json:"snapshotScope,omitempty"`
	Role          string     `json:"role"`
}

func (p RequestInput) valid(u Account, stages []string, catalog Catalog) error {
	if strings.TrimSpace(p.Reason) == "" || utf8.RuneCountInString(p.Reason) > 500 {
		return errors.New("请填写用途，最多 500 字")
	}
	if p.Kind != "model" && (p.Row != nil || len(p.Fields) > 0) {
		return errors.New("只有模型可指定字段或行范围")
	}
	if p.Kind == "ops" {
		if len(stages) < 2 || !slices.Contains(stages[1:], p.Asset) || !u.HasFeature("requestOps") || !u.HasModule("PDG") || u.CanOperate(p.Asset) {
			return errors.New("只能申请尚未授权的受控环境")
		}
		if p.Days != 1 && p.Days != 7 {
			return errors.New("运维权限限 1 天或 7 天")
		}
		return nil
	}
	if p.Days != 7 && p.Days != 30 && p.Days != 90 {
		return errors.New("授权期限请选择 7、30 或 90 天")
	}
	if !u.HasModule("PDT") && !u.HasModule("PDQ") && !u.HasModule("PDA") {
		return errors.New("请先联系管理员开通业务模块")
	}
	switch p.Kind {
	case "model":
		if u.Data.Model(p.Asset) && (p.Row != nil || slices.ContainsFunc(p.Fields, func(field string) bool { return u.Data.Field(p.Asset, field) })) {
			return errors.New("已有模型只可申请未授权字段，不能更改行范围")
		}
		data := DataAccess{Models: []string{p.Asset}, Fields: map[string][]string{p.Asset: p.Fields}}
		if p.Row != nil {
			data.Rows = map[string]RowScope{p.Asset: *p.Row}
		}
		return data.validate(catalog)
	case "tag":
		if u.Data.AllTags || slices.Contains(u.Data.Tags, p.Asset) {
			return errors.New("已获得该标签权限")
		}
		return (DataAccess{Tags: []string{p.Asset}}).validate(catalog)
	default:
		return errors.New("无效申请类型。导出须从已完成的查询发起")
	}
}

func (a application) reviewer() string {
	if a.Kind == "ops" {
		return "approveOps"
	}
	return "review"
}

func (a application) status(u Account, now int64) string {
	if a.State != "pending" && a.State != "approved" {
		return a.State
	}
	if a.Until > 0 && a.Until <= now {
		return "expired"
	}
	if u.ID == "" || a.Revision != u.Revision || !slices.Contains(u.Roles, a.Role) {
		return "invalid"
	}
	if a.Kind == "export" && (a.SnapshotScope != u.Scope || !u.HasModule("PDQ") || !u.Data.Export || !u.HasFeature("query")) {
		return "invalid"
	}
	return a.State
}

func (a application) actions(u Account, state string) []string {
	own := a.Owner == u.ID
	if state == "pending" {
		if own {
			return []string{"withdraw"}
		}
		if u.HasFeature(a.reviewer()) {
			return []string{"approve", "reject"}
		}
	}
	if state == "approved" {
		if own && a.Kind == "export" {
			return []string{"download"}
		}
		if !own && u.HasFeature(a.reviewer()) {
			return []string{"revoke"}
		}
	}
	return []string{}
}

// 永久授权不吸收临时权限。到期或回收后，原查询快照同时失效。
func applyGrants(u Account, grants []application, now int64) Account {
	if u.ID == "" {
		return u
	}
	data := *u.Data
	data.Models = slices.Clone(data.Models)
	data.Tags = slices.Clone(data.Tags)
	data.Fields = maps.Clone(data.Fields)
	data.Rows = maps.Clone(data.Rows)
	if data.Fields == nil {
		data.Fields = map[string][]string{}
	}
	if data.Rows == nil {
		data.Rows = map[string]RowScope{}
	}
	u.Data = &data
	var ids []string
	for _, a := range grants {
		if a.Kind == "export" || a.Owner != u.ID || a.status(u, now) != "approved" {
			continue
		}
		switch a.Kind {
		case "model":
			if a.FieldOnly {
				fields, limited := data.Fields[a.Asset]
				if !data.Model(a.Asset) || !limited || a.Row != nil {
					continue
				}
				data.Fields[a.Asset] = append(slices.Clone(fields), a.Fields...)
			} else if data.Model(a.Asset) {
				continue
			} else {
				data.Models = append(data.Models, a.Asset)
				data.Fields[a.Asset] = a.Fields
				if a.Row != nil {
					data.Rows[a.Asset] = *a.Row
				}
			}
		case "tag":
			data.Tags = append(data.Tags, a.Asset)
		case "ops":
			u.OperationStages = append(u.OperationStages, a.Asset)
		default:
			continue
		}
		if u.Expires == 0 || a.Until < u.Expires {
			u.Expires = a.Until
		}
		ids = append(ids, a.ID)
	}
	raw, _ := json.Marshal([]any{u.ID, u.Revision, u.Roles, u.Modules, u.Features, ids})
	sum := sha256.Sum256(raw)
	u.Scope = hex.EncodeToString(sum[:16])
	return u
}
