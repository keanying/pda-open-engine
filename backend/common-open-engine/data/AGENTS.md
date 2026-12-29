# data/
> L2 | Parent: ../AGENTS.md

config.go 按变量解析地址、账号、库名和 Kafka 节点列表。校验 mysql 和 sqlite 选项。
clients.go 创建客户端时读取密码。统一释放四个客户端。MySQLLoginError 解释登录拒绝，隐藏密码与自定义变量名。

[PROTOCOL]: Update this header on change, then check AGENTS.md
