/**
 * [INPUT]: common.Service 定义服务契约。metrics 提供授权指标路由。
 * [OUTPUT]: Service 提供数据服务的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdd

import (
	"net/http"
	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/metrics"
)

func Service() common.Service {
	return common.Service{Register: func(mux *http.ServeMux, _ *data.Clients) { metrics.RegisterPDD(mux) }, ID: "pdd", Name: "数据服务"}
}
