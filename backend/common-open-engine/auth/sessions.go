/**
 * [INPUT]: MySQL 或本地演示会话库、已认证账号和当前会话摘要。日志使用 zerolog。
 * [OUTPUT]: 列出本账号的有效会话。按公开标识退出另一会话。
 * [POS]: PDS 只读自己的会话列表。企业身份的会话由网关维护。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	common "github.com/keanying/pda-open-engine/backend/common-open-engine"
	"github.com/rs/zerolog/log"
)

type activeSession struct {
	ID      string `json:"id"`
	Current bool   `json:"current"`
	Expires int64  `json:"expires"`
}

func (s *Identity) activeSessions(w http.ResponseWriter, r *http.Request, u Principal, rest string) {
	w.Header().Set("Cache-Control", "no-store")
	if s.config.Mode == "gateway" {
		http.Error(w, "企业会话由企业身份入口维护", 405)
		return
	}
	list := rest == "session/active"
	if list && r.Method != "GET" || !list && r.Method != "DELETE" {
		http.Error(w, "会话操作无效", 405)
		return
	}
	key := strings.TrimPrefix(rest, "session/active/")
	rows, err := s.db.QueryContext(r.Context(), s.db.SQL(
		"SELECT session_digest,expire_time FROM pda.src_opr_pds_session_f WHERE account_id=? AND provider_type=? AND expire_time>? ORDER BY expire_time DESC",
		"SELECT token,expires FROM main.sessions WHERE account=? AND provider=? AND expires>? ORDER BY expires DESC",
	), u.ID, s.config.Mode, time.Now().Unix())
	if err != nil {
		http.Error(w, "读取会话失败", 503)
		return
	}
	defer rows.Close()
	out := []activeSession{}
	var revoke string
	for rows.Next() {
		var row activeSession
		var token string
		if err := rows.Scan(&token, &row.Expires); err != nil {
			http.Error(w, "读取会话失败", 503)
			return
		}
		// 公开标识不能与 Cookie 或数据库键相互替代。
		digest := sha256.Sum256([]byte(token))
		row.ID = hex.EncodeToString(digest[:16])
		row.Expires *= 1000
		row.Current = token == u.Session
		if !list && key == row.ID {
			if row.Current {
				http.Error(w, "当前会话请通过顶部退出登录", 409)
				return
			}
			revoke = token
		}
		out = append(out, row)
	}
	if rows.Err() != nil {
		http.Error(w, "读取会话失败", 503)
		return
	}
	if list {
		common.WriteJSON(w, out)
		return
	}
	if revoke == "" {
		http.Error(w, "会话不存在或已退出", 404)
		return
	}
	if _, err = s.db.ExecContext(r.Context(), s.db.SQL(
		"DELETE FROM pda.src_opr_pds_session_f WHERE session_digest=? AND account_id=? AND provider_type=?",
		"DELETE FROM main.sessions WHERE token=? AND account=? AND provider=?",
	), revoke, u.ID, s.config.Mode); err != nil {
		http.Error(w, "退出会话失败", 503)
		return
	}
	log.Ctx(r.Context()).Info().Str("account", u.ID).Msg("PDA 退出其他会话")
	common.WriteJSON(w, map[string]bool{"revoked": true})
}
