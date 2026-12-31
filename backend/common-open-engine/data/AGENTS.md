# data/
> L2 | Parent: ../AGENTS.md

config.go 展开连接参数。BindStages 按环境绑定独立地址、账号、密码引用和库名，沿用公共池参数。
clients.go 为公共库和独立环境创建 MySQL 连接池。统一关闭连接与客户端。MySQLLoginError 解释登录拒绝，不回显密码。

[PROTOCOL]: Update this header on change, then check AGENTS.md
