# server/
> L2 | Parent: ../AGENTS.md

command.go 解析 -config、-env 和探针参数。安装 zerolog。-check-dlc 使用 APP_ENV 对应的执行配置。
config.go 严格读取 YAML。先解析可用环境，再绑定 MySQL、Redis 和执行配置。兼容旧版 PDG 配置。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 预检连接、恢复跨实例事务并按库迁移。任一环境使用云执行时校验登录配置。监听成功后才启动调度。
access.go 按路由模板记录请求号、账号、环境、状态和耗时。

[PROTOCOL]: Update this header on change, then check AGENTS.md
