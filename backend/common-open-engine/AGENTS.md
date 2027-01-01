# common-open-engine/
> L2 | Parent: ../AGENTS.md

service.go 定义 Service 契约。OpenStorage 接收模块目录、环境连接和旧文件导入开关。BindMetrics 将按环境触发的回调传给 PDG。
response.go 使用 WriteJSON 输出不缓存的 JSON。
agent/ 通过 Eino 编排分环境模型与受控草稿。业务包提供授权目录和校验函数。
auth/ 共用会话、账号和基础角色。按环境保存业务授权版本、审批单和导出快照。
config/ 读取进程变量与变量文件。校验环境顺序、运行端、库名和独立连接引用。
data/ 按实例选择 MySQL 池，按环境选择 Redis 逻辑库。公共连接统一检查与关闭。
execution/ 共享 SQL 与参数解析。按启用环境解析 PDG、PDQ、DLC 与 Oceanus 执行配置。
logging/ 统一 zerolog 级别、标准库转接、控制台与按日文件。
records/ 按环境和账号保存各业务模块的个人记录。以集合版本防止并发覆盖。
server/ 读取配置，完成业务库迁移后注册 HTTP。记录访问并控制进程退出。
storage/ 按环境选择连接和库名。部署时核对绑定并迁移旧库。跨实例写入使用公共库决策和 XA 分支。ddl/ 分开保存两套脚本。

metrics/ 校验授权指标、完整粒度、发布快照与调度批次。
[PROTOCOL]: Update this header on change, then check AGENTS.md
