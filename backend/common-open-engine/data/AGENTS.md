# data/
> L2 | Parent: ../AGENTS.md

config.go BindStages 绑定独立 MySQL 地址和账号。BindWarehouse 校验专用分析库账号与密码引用。BindRedis 限定各环境逻辑库互斥。
clients.go 按环境选择 MySQL、Redis 和 StarRocks 连接。Check 分库检查，Close 统一释放。MySQLLoginError 隐去密码。StarRocks 保留日期原文并通过驱动绑定写入参数。

[PROTOCOL]: Update this header on change, then check AGENTS.md
