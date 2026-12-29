# repository/
> L2 | Parent: ../AGENTS.md

open.go 连接共享业务库或本机离线库。校验案例并压缩元数据。
catalog.go 初始化工作区。按环境读取快照与摘要。串行写入索引、版本和审计。
legacy.go 首次将旧 metadata.db 和 runs.db 导入 MySQL。活跃租约或运行实例阻止迁移。
comparison.go 按库、环境、工作区和版本在 Redis 缓存五分钟摘要。排除脚本和配置。
leases.go 提供占锁摘要与租约的事务读写。
tickets.go 在业务库按源或目标环境查询单据。提交时冻结清单，之后只改状态和操作记录。
streams.go 读取历史工作区，持久化作业回执与审计。

[PROTOCOL]: Update this header on change, then check AGENTS.md
