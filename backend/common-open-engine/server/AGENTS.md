# server/
> L2 | Parent: ../AGENTS.md

command.go 解析 -config 和 -env 等启动参数。安装 zerolog 并选择探针、连接检查或常驻服务。
config.go 严格读取 YAML。为连接、平台身份、独立服务与执行器绑定同一套环境配置。兼容原 PDG 配置。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 启动前检查同实例库名并迁移。登录与业务共用池。-check-data 只读检查连接和绑定。监听后启动调度。
access.go 按路由模板记录请求号、账号、环境、状态和耗时。

[PROTOCOL]: Update this header on change, then check AGENTS.md
