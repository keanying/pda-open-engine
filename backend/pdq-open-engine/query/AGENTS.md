# query/
> L2 | Parent: ../AGENTS.md

local.go 按行权限加载样例。SQLite 授权器逐次核对模型与字段，按固定数据表、函数和资源上限执行。
queries.go 固定提交时的权限。按环境和会话保存终态、取消与快照。DLC 绑定配置的运行端。
query_api.go 按环境、账号、会话和授权版本隔离状态、取消、导出及分页。单独校验 DLC 环境和权限。

[PROTOCOL]: Update this header on change, then check AGENTS.md
