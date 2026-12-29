/**
 * [INPUT]: common.Service 定义服务契约。
 * [OUTPUT]: Service 提供标签中心的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdt

import common "github.com/keanying/pda-open-engine/backend/common-open-engine"

func Service() common.Service {
	return common.Service{ID: "pdt", Name: "标签中心"}
}
