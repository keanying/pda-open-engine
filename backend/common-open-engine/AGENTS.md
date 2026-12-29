# common-open-engine/
> L2 | Parent: ../AGENTS.md

service.go 定义 Service 模块契约。把模块装配与 HTTP 启动分开。
response.go 使用 WriteJSON 输出不缓存的 JSON。
auth/ 解析平台会话、企业网关和角色。
data/ 校验并共享 MySQL、StarRocks、Redis 和 Kafka 连接。
execution/ 共享 SQL、参数、DLC 与 Oceanus 执行器。
logging/ 统一 zerolog 级别、标准库转接、控制台与按日文件。
server/ 读取配置、注册 HTTP、记录访问并控制进程退出。

[PROTOCOL]: Update this header on change, then check AGENTS.md
