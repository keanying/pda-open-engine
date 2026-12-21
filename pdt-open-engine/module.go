/**
 * [INPUT]: platform.Service 定义服务契约。
 * [OUTPUT]: Service 提供标签中心的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdt

import "github.com/keanying/pda-open-engine/internal/platform"

func Service() platform.Service {
	return platform.Service{ID: "pdt", Name: "标签中心"}
}
