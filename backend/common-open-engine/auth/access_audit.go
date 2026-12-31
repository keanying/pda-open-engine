/**
 * [INPUT]: 统一身份、按版本追加的授权快照与操作者筛选条件。
 * [OUTPUT]: 按时间倒序返回当前环境库相邻授权的差异。兼容全局分配的不连续版本，不返回行值。
 * [POS]: PDS 只读授权审计。与 PDG 的开发操作流水分开查询。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	common "pda-open-engine/backend/common-open-engine"
)

type accessRecord struct {
	Account  string   `json:"account"`
	Actor    string   `json:"actor"`
	At       int64    `json:"at"`
	Revision int64    `json:"revision"`
	Roles    []string `json:"roles"`
	Modules  []string `json:"modules"`
	Features []string `json:"features"`
	Changes  []string `json:"changes"`
	Scope    []string `json:"scope"`
}

// 行值也是业务数据。只保留过滤字段、值数量和是否变更。
func scopeList(data *DataAccess) []string {
	result := []string{}
	if data == nil {
		return result
	}
	if data.AllModels {
		result = append(result, "全部模型")
	}
	for _, model := range data.Models {
		result = append(result, "模型 "+model)
	}
	for model, fields := range data.Fields {
		result = append(result, "字段 "+model+" · "+strings.Join(fields, "、"))
	}
	for model, row := range data.Rows {
		result = append(result, fmt.Sprintf("行范围 %s.%s · %d 个值", model, row.Field, len(row.Values)))
	}
	if data.AllTags {
		result = append(result, "全部标签")
	}
	for _, tag := range data.Tags {
		result = append(result, "标签 "+tag)
	}
	if data.Export {
		result = append(result, "查询导出")
	}
	if data.DLC {
		result = append(result, "DLC 查询")
	}
	slices.Sort(result)
	return result
}

func policyChanges(old, cur accessPolicy) []string {
	changes := []string{}
	check := func(diff bool, label string) {
		if diff {
			changes = append(changes, label)
		}
	}
	check(!slices.Equal(old.Roles, cur.Roles), "角色")
	check(!slices.Equal(old.Modules, cur.Modules), "模块")
	check(!slices.Equal(old.Features, cur.Features), "功能")
	a, b := old.Data, cur.Data
	if a == nil || b == nil {
		return append(changes, "数据范围")
	}
	check(a.AllModels != b.AllModels || !slices.Equal(a.Models, b.Models), "模型")
	check(!maps.EqualFunc(a.Fields, b.Fields, slices.Equal[[]string]), "字段")
	check(!maps.EqualFunc(a.Rows, b.Rows, func(x, y RowScope) bool { return x.Field == y.Field && slices.Equal(x.Values, y.Values) }), "行范围")
	check(a.AllTags != b.AllTags || !slices.Equal(a.Tags, b.Tags), "标签")
	check(a.Export != b.Export, "导出")
	check(a.DLC != b.DLC, "DLC")
	return changes
}

func (s *Identity) accessAudit(w http.ResponseWriter, r *http.Request, u Account) {
	w.Header().Set("Cache-Control", "no-store")
	if !u.HasFeature("audit") {
		http.Error(w, "无权查看授权记录", 403)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "仅支持查询", 405)
		return
	}
	q := r.URL.Query()
	page := 1
	if q.Has("page") {
		page, _ = strconv.Atoi(q.Get("page"))
	}
	if page < 1 || page > 100000 {
		http.Error(w, "审计页码无效", 400)
		return
	}
	const size = 20
	query := `SELECT p.account_id,p.actor_id,p.updated_time,p.revision_no,p.policy_body,prev.policy_body
 FROM pda.src_opr_pds_access_f p
 LEFT JOIN pda.src_opr_pds_access_f prev ON prev.provider_type=p.provider_type AND prev.account_id=p.account_id AND prev.revision_no=(
 SELECT MAX(v.revision_no) FROM pda.src_opr_pds_access_f v
 WHERE v.provider_type=p.provider_type AND v.account_id=p.account_id AND v.revision_no<p.revision_no)
 WHERE p.provider_type=?`
	args := []any{s.config.Mode}
	for _, key := range []string{"actor", "account"} {
		val := strings.TrimSpace(q.Get(key))
		if val == "" {
			continue
		}
		if !accountID.MatchString(val) {
			http.Error(w, "请输入完整账号", 400)
			return
		}
		query += " AND p." + key + "_id=?"
		args = append(args, val)
	}
	query += " ORDER BY p.updated_time DESC,p.account_id,p.revision_no DESC LIMIT ? OFFSET ?"
	rows, err := s.policyDB.QueryContext(r.Context(), s.accountSQL(query), append(args, size+1, (page-1)*size)...)
	if err != nil {
		accountError(w, r, err)
		return
	}
	defer rows.Close()
	entries := []accessRecord{}
	next := false
	for rows.Next() {
		if len(entries) == size {
			next = true
			break
		}
		var rec accessRecord
		var body, prior []byte
		if err := rows.Scan(&rec.Account, &rec.Actor, &rec.At, &rec.Revision, &body, &prior); err != nil {
			accountError(w, r, err)
			return
		}
		var cur, old accessPolicy
		if err := json.Unmarshal(body, &cur); err != nil {
			accountError(w, r, err)
			return
		}
		rec.Roles, rec.Modules, rec.Features, rec.Scope = cur.Roles, cur.Modules, cur.Features, scopeList(cur.Data)
		rec.Changes = []string{"首次授权"}
		if len(prior) > 0 {
			if err := json.Unmarshal(prior, &old); err != nil {
				accountError(w, r, err)
				return
			}
			rec.Changes = policyChanges(old, cur)
		}
		entries = append(entries, rec)
	}
	if err := rows.Err(); err != nil {
		accountError(w, r, err)
		return
	}
	common.WriteJSON(w, map[string]any{"entries": entries, "next": next})
}
