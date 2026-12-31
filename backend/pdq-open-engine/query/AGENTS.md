# query/
> L2 | Parent: ../AGENTS.md

local.go 按行权限加载样例。SQLite 授权器逐次核对模型与字段，按固定数据表、函数和资源上限执行。
queries.go 按环境装配独立引擎、并发名额、时限和快照回收。提交时固定授权。取消只影响本环境。
query_api.go 先选择环境网关。按环境、账号、会话和授权版本隔离状态、取消、导出及分页。单独校验 DLC 权限。

[PROTOCOL]: Update this header on change, then check AGENTS.md
