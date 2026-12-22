/**
 * [INPUT]: server.Service 定义服务契约。
 * [OUTPUT]: Service 提供知识服务的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdk

import "github.com/keanying/pda-open-engine/pda-open-engine-app/server"

func Service() server.Service {
	return server.Service{ID: "pdk", Name: "知识服务"}
}
