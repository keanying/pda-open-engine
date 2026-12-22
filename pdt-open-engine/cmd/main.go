/**
 * [INPUT]: pdt-open-engine 提供业务定义。
 * [OUTPUT]: 启动独立 HTTP 服务。
 * [POS]: 复用主入口的 server 包，仅挂载标签中心。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/pda-open-engine-app/server"
	pdt "github.com/keanying/pda-open-engine/pdt-open-engine"
)

func main() {
	service := pdt.Service()
	server.Run(service.ID, nil, service)
}
