/**
 * [INPUT]: pdg.Service 注册项目与开发工作区。
 * [OUTPUT]: 使用 services.pdg 下的独立端口和存储目录。
 * [POS]: 独立启动与 PDA 主入口共用服务定义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/backend/common-open-engine/server"
	pdg "github.com/keanying/pda-open-engine/backend/pdg-open-engine"
)

func main() {
	service := pdg.Service()
	server.Run(service.ID, nil, service)
}
