/**
 * [INPUT]: pdd-open-engine 提供业务定义。
 * [OUTPUT]: 启动独立 HTTP 服务。
 * [POS]: 复用平台运行库，仅挂载数据服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/internal/platform"
	pdd "github.com/keanying/pda-open-engine/pdd-open-engine"
)

func main() {
	service := pdd.Service()
	platform.Run(service.ID, nil, service)
}
