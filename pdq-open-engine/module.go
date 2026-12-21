/**
 * [INPUT]: server.Service 定义服务契约。
 * [OUTPUT]: Service 提供即席分析的标识、名称和路由。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import "github.com/keanying/pda-open-engine/pdk-open-engine-app/server"

func Service() server.Service {
	return server.Service{ID: "pdq", Name: "即席分析"}
}
