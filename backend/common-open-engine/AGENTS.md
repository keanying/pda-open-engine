# common-open-engine/
> L2 | Parent: ../AGENTS.md

service.go 定义 Service 契约。OpenStorage 接收模块目录和共享业务库。
response.go 使用 WriteJSON 输出不缓存的 JSON。
auth/ 校验统一登录、角色与数据范围。按账号持久化授权版本、审批单和导出快照。
config/ 读取进程环境和单个变量文件。只解析后端指定的字段。
data/ 校验并共享 MySQL、StarRocks、Redis 和 Kafka 连接。
execution/ 共享 SQL、参数、DLC 与 Oceanus 执行器。
logging/ 统一 zerolog 级别、标准库转接、控制台与按日文件。
server/ 读取配置，完成业务库迁移后注册 HTTP。记录访问并控制进程退出。
storage/ 提供事务、MySQL 版本迁移与离线库适配。ddl/ 存放嵌入程序的 SQL。

[PROTOCOL]: Update this header on change, then check AGENTS.md
