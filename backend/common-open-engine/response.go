/**
 * [INPUT]: HTTP 响应写入器和可序列化的业务数据。日志使用 zerolog。
 * [OUTPUT]: WriteJSON 写入禁止缓存的 JSON 响应。
 * [POS]: 服务状态、运行时配置和业务路由共享此函数。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package common

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
)

func WriteJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Error().Err(err).Msg("写入 JSON 响应失败")
	}
}
