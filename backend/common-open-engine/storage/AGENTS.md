# storage/
> L2 | Parent: ../AGENTS.md

database.go 选择业务库方言与事务。共享连接池由数据客户端关闭。
migrate.go 串行执行嵌入的 MySQL 版本脚本。校验版本与内容摘要。
ddl/ 按版本保存业务库初始化与变更脚本。

[PROTOCOL]: Update this header on change, then check AGENTS.md
