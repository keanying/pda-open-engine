# data/
> L2 | Parent: ../AGENTS.md

config.go BindStages 绑定独立 MySQL 地址、账号、密码和库名。BindRedis 约束公共库与各环境逻辑库互斥。
clients.go 按实例创建 MySQL 池，按逻辑库创建 Redis 客户端。Check 分库检查，Close 统一释放。MySQLLoginError 隐去密码。StarRocks 保留日期原文并通过驱动绑定写入参数。

[PROTOCOL]: Update this header on change, then check AGENTS.md
