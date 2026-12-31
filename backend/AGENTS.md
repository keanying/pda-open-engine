# backend/
> L2 | Parent: ../AGENTS.md

test/ 集中放置 Go 测试、包路径映射和临时库辅助包。
common-open-engine/ 公共服务契约、启动变量、同一实例的公共库与环境库、分库迁移、统一身份、环境授权及个人业务记录、日志、执行器和 HTTP 宿主。
pda-open-engine-app/ 挂载五个模块和前端产物。
pdd-open-engine/ 数据服务。
pdt-open-engine/ 标签中心。
pdq-open-engine/ SQL 编辑辅助与只读查询。
pdk-open-engine/ 知识服务。
pdg-open-engine/ 数据开发、调度、相邻环境对比、上线和运维。

后端与测试共用根目录 go.mod。内部包从 `pda-open-engine/backend/...` 导入。共享样例从 `pda-open-engine/shared/samples` 导入。
业务包通过 common.Service 描述生命周期。独立入口与主入口调用公共 server.Run。
业务包不导入主应用。客户端与服务端只共享协议与脱敏样例。

[PROTOCOL]: Update this header on change, then check AGENTS.md
