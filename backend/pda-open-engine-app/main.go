/**
 * [INPUT]: 五个业务包、公共 server 包和 Vue 构建产物。
 * [OUTPUT]: 启动统一 HTTP 服务。
 * [POS]: 主入口在同一进程挂载 API 和前端。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/backend/common-open-engine/server"
	"github.com/keanying/pda-open-engine/backend/pda-open-engine-app/web"
	pdd "github.com/keanying/pda-open-engine/backend/pdd-open-engine"
	pdg "github.com/keanying/pda-open-engine/backend/pdg-open-engine"
	pdk "github.com/keanying/pda-open-engine/backend/pdk-open-engine"
	pdq "github.com/keanying/pda-open-engine/backend/pdq-open-engine"
	pdt "github.com/keanying/pda-open-engine/backend/pdt-open-engine"
)

func main() {
	server.Run("app", web.Files(), pdd.Service(), pdt.Service(), pdq.Service(), pdk.Service(), pdg.Service())
}
