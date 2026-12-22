/**
 * [INPUT]: pdq-open-engine 提供业务定义。
 * [OUTPUT]: 启动独立 HTTP 服务。
 * [POS]: 复用主入口的 server 包，仅挂载即席分析。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/pda-open-engine-app/server"
	pdq "github.com/keanying/pda-open-engine/pdq-open-engine"
)

func main() {
	service := pdq.Service()
	server.Run(service.ID, nil, service)
}
