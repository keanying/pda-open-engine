# server/
> L2 | Parent: ../AGENTS.md

command.go 解析 -config 和 -env 等启动参数。安装 zerolog 并选择探针、连接检查或常驻服务。
config.go 严格读取 YAML。为数据连接、执行器和账号绑定同一份启动变量。身份服务接收 PDG 环境顺序。校验 API 路径和服务地址。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 监听前迁移 MySQL。启动与连接检查共用 1045 诊断。共享业务库、登录与客户端。监听成功后启动调度，退出时等待后台任务。
access.go 按路由模板记录请求号、账号、状态和耗时。

[PROTOCOL]: Update this header on change, then check AGENTS.md
