# repository/
> L2 | Parent: ../AGENTS.md

open.go 打开工作区，校验案例并压缩元数据。
catalog.go 建立 metadata.db，按环境迁移和读取分区。事务内写入索引、版本和审计。
leases.go 提供占锁摘要与租约的事务读写。
tickets.go 读写单据。提交时冻结清单，之后只改状态和操作记录。
streams.go 读取历史工作区，持久化作业回执与审计。

[PROTOCOL]: Update this header on change, then check AGENTS.md
