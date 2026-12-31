# server/
> L2 | Parent: ../AGENTS.md

command.go 解析 -config 和 -env 等启动参数。安装 zerolog 并选择探针、连接检查或常驻服务。
config.go 严格读取 YAML。绑定启用顺序、库名和独立连接。校验同地址的库名。兼容原 PDG 配置。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 按实例预检、恢复事务并迁移各库。为身份和业务模块注入路由。-check-data 只读核对连接和绑定。监听后启动调度。
access.go 按路由模板记录请求号、账号、环境、状态和耗时。

[PROTOCOL]: Update this header on change, then check AGENTS.md
