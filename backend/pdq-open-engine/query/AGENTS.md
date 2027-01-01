# query/
> L2 | Parent: ../AGENTS.md

local.go 本地只读内存库默认无表。SQLite 授权器逐次核对表和字段。缺权时仅返回目录内的申请目标，排除隐式伪列。
queries.go 按环境装配独立引擎、并发名额、时限和快照回收。提交时固定 StarRocks 来源或本地授权。只有缺权终态附加申请目标。取消只影响本环境。
query_api.go 先选择环境网关。按环境、账号、会话和授权版本隔离状态、取消、导出及分页。StarRocks 返回授权模型、分享标识与字段。单独校验 DLC 权限。

[PROTOCOL]: Update this header on change, then check AGENTS.md
