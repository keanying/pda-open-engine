# server/
> L2 | Parent: ../AGENTS.md

server.go 共享登录与客户端。按配置执行探针、检查连接或启动服务。监听成功后启动调度，退出时等待后台任务。
logging.go 初始化 logoru。控制台与按日文件同步输出。按路由模板记录请求和耗时。
logging_test.go 核对双写、跨日切换、错误响应与敏感内容边界。
server_test.go 验证模块隔离、前缀、客户端共享和前端配置边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
