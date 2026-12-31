# storage/
> L2 | Parent: ../AGENTS.md

database.go In 同时选择连接池和 SQL 库名。Root 返回公共库。CacheScope 区分实例与绑定。连接池由数据客户端关闭。
transaction.go Tx.In 选择公共事务、独立只读快照或 XA 写分支。禁止单库事务隐式换连接。
coordinator.go 用公共库命名锁串行协调跨实例写入。持久化提交决定，核对环境回执。启动、鉴权和写入前按需恢复。
migrate.go 在目标连接校验默认库。按库串行执行公共库或环境库版本脚本。校验版本与内容摘要。
ddl/ 按版本保存业务库初始化与变更脚本。
environments.go 校验实际实例标识、库名与双向绑定。CheckInstances 只读检查。OpenInstances 先恢复再迁移，最后绑定。
import.go 首次绑定时按环境分发旧数据。同连接执行跨库复制。独立连接逐行传输。未标环境的旧授权仅进开发库。

[PROTOCOL]: Update this header on change, then check AGENTS.md
