# server/
> L2 | Parent: ../AGENTS.md

server.go 解析 YAML。Run 按模块需要调用 OpenStorage。监听成功后 Start 启动执行服务。退出时取消上下文并 Wait。Register 接收共享的 common.Clients。连接检查不启动 HTTP 服务。
server_test.go 验证模块隔离、前缀、客户端共享和前端配置边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
