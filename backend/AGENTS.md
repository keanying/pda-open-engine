# backend/
> L2 | Parent: ../AGENTS.md

test/ 集中放置 Go 测试、包路径映射和临时库辅助包。
common-open-engine/ 公共服务契约、配置与日志。按环境路由 MySQL 连接，迁移各库并协调跨实例事务。提供统一身份、环境授权、个人记录、执行器和 HTTP 宿主。
pda-open-engine-app/ 挂载五个模块和前端产物。
pdd-open-engine/ 数据服务。挂载普通和指标 API。复用 metrics 的数据授权、订阅、凭证与审计。
pdt-open-engine/ 标签中心。
pdq-open-engine/ SQL 编辑辅助与只读查询。PDD 和 PDT 仅引用 editor 文本工具。
pdk-open-engine/ 知识服务。
pdg-open-engine/ 数据开发、调度、相邻环境对比、上线和运维。

后端与测试共用根目录 go.mod。内部包从 `pda-open-engine/backend/...` 导入。仅测试从 `pda-open-engine/shared/samples` 导入样例。
业务包通过 common.Service 描述生命周期。独立入口与主入口调用公共 server.Run。
业务包不导入主应用。客户端与服务端共用角色定义。新库默认无业务记录。

[PROTOCOL]: Update this header on change, then check AGENTS.md
