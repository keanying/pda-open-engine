/**
 * [INPUT]: 四个业务包、平台运行库和 Vue 构建产物。
 * [OUTPUT]: 启动统一 HTTP 服务。
 * [POS]: 主入口在同一进程挂载 API 和前端。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"github.com/keanying/pda-open-engine/internal/platform"
	pdd "github.com/keanying/pda-open-engine/pdd-open-engine"
	pdk "github.com/keanying/pda-open-engine/pdk-open-engine"
	pdq "github.com/keanying/pda-open-engine/pdq-open-engine"
	pdt "github.com/keanying/pda-open-engine/pdt-open-engine"
	web "github.com/keanying/pda-open-engine/web-open-engine"
)

func main() {
	platform.Run("app", web.Files(), pdd.Service(), pdt.Service(), pdq.Service(), pdk.Service())
}
