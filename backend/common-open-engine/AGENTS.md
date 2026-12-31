# common-open-engine/
> L2 | Parent: ../AGENTS.md

service.go 定义 Service 契约。OpenStorage 接收模块目录和带环境路由的数据库连接。
response.go 使用 WriteJSON 输出不缓存的 JSON。
auth/ 共用会话、账号和基础角色。按环境保存业务授权版本、审批单和导出快照。
config/ 读取进程变量与变量文件。校验启用顺序、运行端和环境库名映射。
data/ 校验并共享 MySQL、StarRocks、Redis 和 Kafka 连接。
execution/ 共享 SQL、参数、DLC 与 Oceanus 执行器。
logging/ 统一 zerolog 级别、标准库转接、控制台与按日文件。
records/ 按环境和账号保存各业务模块的个人记录。以集合版本防止并发覆盖。
server/ 读取配置，完成业务库迁移后注册 HTTP。记录访问并控制进程退出。
storage/ 共用 MySQL 连接池和跨库事务。校验环境绑定，迁移旧单库。ddl/ 保存公共库和环境库脚本。

[PROTOCOL]: Update this header on change, then check AGENTS.md
