/**
 * [INPUT]: common.Service 定义服务契约。metrics 提供授权指标路由。
 * [OUTPUT]: 挂载物理模型采集、预览和 AI 标签草稿。Service 提供标签中心的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。仅复用 editor 文本工具，不挂载 PDQ 查询。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdt

import (
	"net/http"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/metrics"
	"pda-open-engine/backend/pdq-open-engine/editor"
)

func Service() common.Service {
	return common.Service{Register: func(mux *http.ServeMux, _ *data.Clients) {
		metrics.RegisterPDT(mux)
		editor.Register(mux)
	}, ID: "pdt", Name: "标签中心"}
}
