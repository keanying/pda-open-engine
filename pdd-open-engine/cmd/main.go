/**
 * [INPUT]: pdd-open-engine 提供业务定义。
 * [OUTPUT]: 启动独立 HTTP 服务。
 * [POS]: 复用主入口的 server 包，仅挂载数据服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/pdk-open-engine-app/server"
	pdd "github.com/keanying/pda-open-engine/pdd-open-engine"
)

func main() {
	service := pdd.Service()
	server.Run(service.ID, nil, service)
}
