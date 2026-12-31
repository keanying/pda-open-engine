# storage/
> L2 | Parent: ../AGENTS.md

database.go 在同一事务中按环境选择库名。共享连接池由数据客户端关闭。
migrate.go 按库串行执行公共库或环境库版本脚本。校验版本与内容摘要。
ddl/ 按版本保存业务库初始化与变更脚本。
environments.go 为启动和连接检查只读核对库名与双向绑定。使用一份连接池挂载已启用的业务库。
import.go 首次绑定时分发旧数据。未指定环境的历史数据授权只进入开发库。

[PROTOCOL]: Update this header on change, then check AGENTS.md
