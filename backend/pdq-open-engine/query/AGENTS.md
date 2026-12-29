# query/
> L2 | Parent: ../AGENTS.md

local.go 为每次查询建立只读内存库，按固定数据表、函数和资源上限执行。
queries.go 解析参数并记录实例和耗时。按会话保存终态、取消与快照。失败历史不重新执行。
query_api.go 以平台身份和查询会话隔离提交、取消及分页。记录请求号与查询标识。仅在服务端消费 DLC 任务 ID。
queries_test.go 验证本地 SQL、参数绑定、取消、快照、隔离、截断与分页。

[PROTOCOL]: Update this header on change, then check AGENTS.md
