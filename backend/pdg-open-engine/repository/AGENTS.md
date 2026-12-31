# repository/
> L2 | Parent: ../AGENTS.md

open.go 连接共享业务库或本机离线库。校验案例并压缩元数据。
catalog.go 按环境库读取工作区摘要与版本。共享事务更新当前环境和平台审计。首次导入保留旧库快照。
legacy.go 首次将旧 metadata.db 和 runs.db 导入 MySQL。保留已有任务配置版本和上线运行摘要。活跃租约或运行实例阻止迁移。
comparison.go 按库、环境、工作区和版本在 Redis 缓存五分钟摘要。排除脚本和配置。缓存键区分两侧工作区版本和运维版本。
leases.go 在所属环境过滤租约和已过期的任务锁。合并平台上线锁与本地任务租约。
release_locks.go 按环境和工作区从有效单据读取上线锁。缺少清单时按来源快照还原。
tickets.go 按源或目标环境读团队单据。按来源环境与提交人查本人单据。冻结清单和范围。审批更新状态与核验记录。
streams.go 按环境读取历史工作区并持久化作业回执。操作审计进入公共库。
task_policy.go 读取全局配置。在同一事务追加版本和审计。
audit.go 按当前环境与全局操作、游标和账号筛选。仅配置变更返回明细。

[PROTOCOL]: Update this header on change, then check AGENTS.md
