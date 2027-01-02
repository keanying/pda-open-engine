# server/
> L2 | Parent: ../AGENTS.md

command.go 解析 -config、-env、-init-admin 和探针参数。常规启动安装 zerolog。
config.go 读取 YAML 中的服务地址、旧文件导入开关和登录配置。启动前单独绑定变量。按环境读取模型服务与指标来源，核对 PDQ 所需的分析库。 校验各环境专用分析账号。
router.go 按前缀挂载模块和健康检查。将匹配模板传给访问日志。主入口另提供浏览器配置和静态资源。
server.go 检查平台密码后预检连接、恢复跨实例事务并按库迁移。独立传递旧文件导入开关。监听成功后才启动调度。监听前绑定 Agent、指标运行环境、调用凭据和调度回调。 向指标服务传入按环境选池的函数。
access.go 按路由模板记录请求号、账号、环境、状态和耗时。
admin.go 首次设密时仅追加 admin 的哈希。拒绝覆盖进程或文件中的配置。

[PROTOCOL]: Update this header on change, then check AGENTS.md
