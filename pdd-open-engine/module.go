/**
 * [INPUT]: server.Service 定义服务契约。
 * [OUTPUT]: Service 提供数据服务的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdd

import "github.com/keanying/pda-open-engine/pdk-open-engine-app/server"

func Service() server.Service {
	return server.Service{ID: "pdd", Name: "数据服务"}
}
