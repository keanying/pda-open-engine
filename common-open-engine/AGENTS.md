# common-open-engine/
> L2 | Parent: ../AGENTS.md

config.go 定义 data 配置并校验地址与池容量。
clients.go 构建进程共享的四个客户端，提供连接检查和释放方法。
clients_test.go 验证配置校验、连接池设置和资源释放。
identity.go 统一识别演示、平台或企业网关身份。按账号表分配角色。
sessions.go 按登录人列出和撤销个人会话。共用本机 sessions.db。
identity_test.go 验证跨服务登录、会话失效、身份隔离和网关边界。
execution/ 共享执行配置、参数、DLC 查询与联调探针。封装 Oceanus 作业。详见 execution/AGENTS.md。
response.go 提供 WriteJSON，统一响应类型和缓存策略。

[PROTOCOL]: Update this header on change, then check AGENTS.md
