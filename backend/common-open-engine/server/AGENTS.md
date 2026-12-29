# server/
> L2 | Parent: ../AGENTS.md

command.go 解析启动参数。安装 zerolog 并选择探针、连接检查或常驻服务。
config.go 严格读取根配置。校验 API 路径和服务地址。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 监听前迁移 MySQL。共享业务库、登录与客户端。监听成功后启动调度，退出时等待后台任务。
access.go 按路由模板记录请求号、账号、状态和耗时。
access_test.go 核对访问日志的级别、错误响应与敏感内容边界。
server_test.go 验证模块隔离、前缀、客户端共享和前端配置边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
