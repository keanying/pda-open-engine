# repository/
> L2 | Parent: ../AGENTS.md

open.go 已入库工作区优先。显式迁移时接收旧数据和压缩元数据。
catalog.go 新库只建空工作区。import_legacy 开启后才查找本机历史文件。公共库初始化行串行化写入。工作区和版本按环境路由。ActiveOperations 与 ActiveSummary 共用工作区选择顺序，均跳过开发代码和查询内容。
legacy.go 显式迁移时将旧 metadata.db 和 runs.db 导入 MySQL。保留任务配置版本和上线运行摘要。活跃租约或运行实例阻止迁移。
comparison.go 仅在源环境 Redis 缓存五分钟摘要。键区分实例、绑定、环境和两侧开发与运维版本。拒绝含配置明细的值。
leases.go 在工作区所属的连接读写任务租约。合并平台上线锁与本地任务租约。
release_locks.go 按环境和工作区从有效单据读取上线锁。缺少清单时按来源快照还原。
tickets.go 按源或目标环境读团队单据。按来源环境与提交人查本人单据。冻结清单和范围。审批更新状态与核验记录。
streams.go 在目标环境读取历史工作区与作业回执。写入回执时将审计提交至公共库。
task_policy.go 读取全局配置。在同一事务追加版本和审计。
audit.go 按当前环境与全局操作、游标和账号筛选。仅配置变更返回明细。

[PROTOCOL]: Update this header on change, then check AGENTS.md
