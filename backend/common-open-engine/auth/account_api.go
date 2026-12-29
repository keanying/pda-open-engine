/**
 * [INPUT]: 已登录的平台管理员、同源 JSON 请求与账号存储层。
 * [OUTPUT]: 提供账号清单、新建账号和带版本校验的授权修改。
 * [POS]: 统一会话下的 PDS 管理接口。创建时固定最小权限，授权必须单独提交。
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
	"golang.org/x/crypto/bcrypt"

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

func (s *Identity) accounts(w http.ResponseWriter, r *http.Request, who Principal, rest string) {
	w.Header().Set("Cache-Control", "no-store")
	if !who.Can("admin") || !who.HasModule("PDS") {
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
	if u.ID == who.ID || slices.Contains(u.Roles, "admin") {
		http.Error(w, "平台管理员权限由身份配置维护", 403)
		return
	}
	if form.Revision == nil || *form.Revision != u.Revision {
		accountError(w, r, errConflict)
		return
	}
	if err := form.validate(u); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	u.Roles, u.Modules, u.Data = form.Roles, form.Modules, form.Data
	u.Revision++
	if err := s.savePolicy(r.Context(), who.ID, u, false, nil); err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(r.Context()).Info().Str("actor", who.ID).Str("account", id).Int64("revision", u.Revision).Msg("PDS 更新账号授权")
	common.WriteJSON(w, u)
}

func (s *Identity) createAccount(w http.ResponseWriter, r *http.Request, who Principal) {
	var form struct{ ID, Name, Password string }
	if !readAccountRequest(w, r, &form) {
		return
	}
	id, name := strings.TrimSpace(form.ID), strings.TrimSpace(form.Name)
	if !accountID.MatchString(id) || id == "." || id == ".." || name == "" || utf8.RuneCountInString(name) > 64 || strings.ContainsAny(name, "\r\n\x00") {
		http.Error(w, "账号限 1 至 96 个英文、数字或 ._@- 字符，姓名限 1 至 64 个字", 400)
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
		if utf8.RuneCountInString(strings.TrimSpace(form.Password)) < 8 || len(form.Password) > 72 {
			http.Error(w, "初始密码至少 8 个字符，最多 72 个字节", 400)
			return
		}
		hash, err = bcrypt.GenerateFromPassword([]byte(form.Password), bcrypt.DefaultCost)
		if err != nil {
			accountError(w, r, err)
			return
		}
	} else if form.Password != "" {
		http.Error(w, "当前登录方式无需设置密码", 400)
		return
	}
	u := Account{ID: id, Name: name, Managed: true, Revision: 1, Roles: []string{"viewer"}, Modules: []string{"PDQ"}, Data: &DataAccess{Models: []string{}, Tags: []string{}}}
	if err := s.savePolicy(r.Context(), who.ID, u, true, hash); err != nil {
		accountError(w, r, err)
		return
	}
	log.Ctx(r.Context()).Info().Str("actor", who.ID).Str("account", id).Msg("PDS 新增账号")
	common.WriteJSON(w, u)
}
