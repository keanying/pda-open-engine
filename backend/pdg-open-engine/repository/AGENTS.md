# repository/
> L2 | Parent: ../AGENTS.md

open.go 连接共享业务库或本机离线库。校验案例并压缩元数据。
catalog.go 初始化工作区。按环境读取快照与摘要。串行写入索引、版本和审计。
legacy.go 首次将旧 metadata.db 和 runs.db 导入 MySQL。保留已有任务配置版本和上线运行摘要。活跃租约或运行实例阻止迁移。
comparison.go 按库、环境、工作区和版本在 Redis 缓存五分钟摘要。排除脚本和配置。缓存键区分两侧工作区版本和运维版本。
leases.go 按对象索引过滤旧工作流租约。合并任务编辑锁和上线锁。租约操作只写普通锁。
release_locks.go 按环境和工作区从有效单据读取上线锁。缺少清单时按来源快照还原。
tickets.go 按源或目标环境读团队单据。按提交账号跨环境查本人单据。提交时冻结清单和锁定范围。审批更新状态与核验记录。
streams.go 读取历史工作区，持久化作业回执与审计。
task_policy.go 读取全局配置。在同一事务追加版本和审计。
audit.go 按流水游标和账号查询。仅配置变更返回明细。

[PROTOCOL]: Update this header on change, then check AGENTS.md
