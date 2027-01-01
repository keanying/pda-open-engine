# pdq-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 挂载 SQL 编辑、查询、指标组合及任务结果。由宿主启停查询。
cmd/ 独立 HTTP 服务入口。
editor/ 只解析 SQL 文本，提供词表和排版。
query/ 各环境独立选择本地、StarRocks 或 DLC。本地执行器无预置业务表，按会话和授权版本返回快照。

[PROTOCOL]: Update this header on change, then check AGENTS.md
