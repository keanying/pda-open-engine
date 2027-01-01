/**
 * [INPUT]: 共用的初始密码校验、已登录的平台管理员、同源 JSON 请求与账号存储层。
 * [OUTPUT]: 按权限提供含新登记标签的环境授权目录、联系人及账号清单。建号和基础角色全站生效。按版本修改环境授权。
 * [POS]: 统一会话下的 PDS 管理接口。建号按单角色模板初始化。超级管理员固定全部数据，降级时防止误传原权限。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rs/zerolog/log"

	common "pda-open-engine/backend/common-open-engine"
)

func readAccountRequest(w http.ResponseWriter, r *http.Request, body any) bool {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	dec.DisallowUnknownFields()
	if typ != "application/json" || dec.Decode(body) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "请检查账号和权限参数", 400)
		return false
	}
	return true
}

func accountError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errConflict) {
		http.Error(w, errConflict.Error(), 409)
		return
	}
	log.Ctx(r.Context()).Error().Err(err).Msg("PDS 账号存储操作失败")
	http.Error(w, "账号存储暂不可用", 503)
}

// 仅向已登录用户展示仍能授权的联系人，不输出账号目录。
func (s *Identity) accessContacts(w http.ResponseWriter, r *http.Request, result map[string]any, u Account) bool {
	users, err := s.directory(r.Context())
	if err != nil {
		accountError(w, r, err)
		return false
	}
	names := []string{}
	for _, u := range users {
		if name := strings.TrimSpace(u.Name); u.HasFeature("grant") && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	result["accessContacts"] = names
	if u.HasFeature("grant") || u.HasModule("PDT") || u.HasModule("PDQ") || u.HasModule("PDA") {
		result["catalog"] = s.catalog(r.Context())
	}
	return true
}

func (s *Identity) accounts(w http.ResponseWriter, r *http.Request, who Principal, rest string) {
	w.Header().Set("Cache-Control", "no-store")
	if !who.Can("grant") {
		http.Error(w, "仅平台管理员可以维护账号和权限", 403)
		return
	}
	if rest == "session/accounts" {
		switch r.Method {
		case http.MethodGet:
			users, err := s.directory(r.Context())
			if err != nil {
				accountError(w, r, err)
				return
			}
			common.WriteJSON(w, users)
		case http.MethodPost:
			s.createAccount(w, r, who)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "不支持此操作", 405)
		}
		return
	}
	id := strings.TrimPrefix(rest, "session/accounts/")
	if !accountID.MatchString(id) {
		http.Error(w, "账号不存在", 404)
		return
	}
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", "PUT")
		http.Error(w, "请使用 PUT 更新授权", 405)
		return
	}
	var form struct {
		Revision *int64 `json:"revision"`
		accessPolicy
	}
	if !readAccountRequest(w, r, &form) {
		return
	}
	u, err := s.lookup(r.Context(), id)
	if err != nil {
		accountError(w, r, err)
		return
	}
	if u.ID == "" {
		http.Error(w, "账号不存在", 404)
		return
	}
	if !who.MayManage(u, "") {
		http.Error(w, "仅超级管理员可以维护高权限账号", 403)
		return
	}
	if form.Revision == nil || *form.Revision != u.Revision {
		accountError(w, r, errConflict)
		return
	}
	if len(form.Roles) == 1 && (!who.MayManage(u, form.Roles[0]) || u.ID == who.ID && !slices.Equal(form.Roles, u.Roles)) {
		http.Error(w, "不能给自己变更角色或分配高于管理范围的角色", 403)
		return
	}
	ceiling := u
	if !u.Managed {
		ceiling = s.users[id]
	}
	if err := form.validate(ceiling, s.catalog(r.Context())); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if slices.Contains(u.Roles, "superadmin") && !slices.Equal(form.Roles, u.Roles) &&
		form.Data.AllModels && form.Data.AllTags && form.Data.DLC && form.Data.Export {
		http.Error(w, "降级时不能沿用超级管理员的全部数据权限，请按需授权", 400)
		return
	}
	if form.matches(u) {
		common.WriteJSON(w, u)
		return
	}
	u.Roles, u.Modules, u.Features, u.Data = form.Roles, form.Modules, form.Features, form.Data
	u.Revision++
	if err := s.savePolicy(r.Context(), who.ID, &u, false, nil); err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(r.Context()).Info().Str("actor", who.ID).Str("account", id).Int64("revision", u.Revision).Msg("PDS 更新账号授权")
	common.WriteJSON(w, u)
}

func (s *Identity) createAccount(w http.ResponseWriter, r *http.Request, who Principal) {
	var form struct{ ID, Name, Password, Role string }
	if !readAccountRequest(w, r, &form) {
		return
	}
	id, name := strings.TrimSpace(form.ID), strings.TrimSpace(form.Name)
	if !accountID.MatchString(id) || id == "." || id == ".." || name == "" || utf8.RuneCountInString(name) > 64 || strings.ContainsAny(name, "\r\n\x00") {
		http.Error(w, "账号限 1 至 96 个英文、数字或 ._@- 字符，姓名限 1 至 64 个字", 400)
		return
	}
	if form.Role == "" {
		form.Role = "ordinary"
	}
	if _, ok := profiles[form.Role]; !ok {
		http.Error(w, "未知的平台角色", 400)
		return
	}
	if !who.MayManage(Account{}, form.Role) {
		http.Error(w, "仅超级管理员可以新增高权限账号", 403)
		return
	}
	existing, err := s.lookup(r.Context(), id)
	if err != nil {
		accountError(w, r, err)
		return
	}
	if existing.ID != "" {
		accountError(w, r, errConflict)
		return
	}
	var hash []byte
	if s.config.Mode == "platform" {
		hash, err = InitialPassword([]byte(form.Password))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else if form.Password != "" {
		http.Error(w, "当前登录方式无需设置密码", 400)
		return
	}
	u := configured(Account{ID: id, Name: name, Managed: true, Revision: 1, Roles: []string{form.Role}})
	if err := s.savePolicy(r.Context(), who.ID, &u, true, hash); err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(r.Context()).Info().Str("actor", who.ID).Str("account", id).Msg("PDS 新增账号")
	common.WriteJSON(w, u)
}
