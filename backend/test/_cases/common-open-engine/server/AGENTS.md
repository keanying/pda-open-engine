# server/
> L2 | Parent: ../AGENTS.md

access_test.go 核对访问日志的级别、错误响应与敏感内容边界。
config_test.go 隔离本机变量。验证跨库配置、Redis 分库、PDQ 分环境选库、调度范围、停用环境、旧配置和离线启动。 拒绝重复或不完整的分析库凭据。
server_test.go 验证模块隔离、前缀、客户端共享和前端配置边界。
init_admin_test.go 核对空库默认值、首次设密、原配置保护和启动前拦截。

[PROTOCOL]: Update this header on change, then check AGENTS.md
