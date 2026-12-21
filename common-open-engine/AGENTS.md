# common-open-engine/
> L2 | Parent: ../AGENTS.md

config.go 定义 data 配置并校验地址与池容量。
clients.go 构建进程共享的四个客户端，提供连接检查和释放方法。
clients_test.go 验证配置校验、连接池设置和资源释放。
response.go 提供 WriteJSON，统一响应类型和缓存策略。

[PROTOCOL]: Update this header on change, then check AGENTS.md
