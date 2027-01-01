/**
 * [INPUT]: common.Service 定义服务契约。metrics 共享账号、授权目录、版本和分析库。
 * [OUTPUT]: Service 挂载普通 API 与指标 API 的管理和调用入口。
 * [POS]: 主入口和独立入口共享业务路由。仅复用 editor 文本工具，不挂载 PDQ 查询。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdd

import (
	"net/http"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/metrics"
	"pda-open-engine/backend/pdq-open-engine/editor"
)

func Service() common.Service {
	return common.Service{Register: func(mux *http.ServeMux, _ *data.Clients) {
		metrics.RegisterPDD(mux)
		metrics.RegisterEndpoints(mux)
		editor.Register(mux)
	}, ID: "pdd", Name: "数据服务"}
}
