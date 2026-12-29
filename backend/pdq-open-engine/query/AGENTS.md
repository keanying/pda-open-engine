# query/
> L2 | Parent: ../AGENTS.md

local.go 按行权限加载样例。SQLite 授权器逐次核对模型与字段，按固定数据表、函数和资源上限执行。
queries.go 固定提交时的权限。解析参数并记录实例和耗时。按会话保存终态、取消与快照。失败历史不重新执行。
query_api.go 单独校验 DLC 授权。只从本人有效快照向 PDS 申请导出。以账号、会话和授权版本隔离提交、取消及分页。记录请求号与查询标识。仅在服务端消费 DLC 任务 ID。

[PROTOCOL]: Update this header on change, then check AGENTS.md
