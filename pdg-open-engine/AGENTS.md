# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

主入口和独立进程共用 Service。数据目录由配置文件指定。开发、查询、运维分别检查版本。

- module.go 按环境解析工作区。分区写入时核对账号、版本与编辑令牌。
- catalog.go 一次导入原 JSON 或样例。在 metadata.db 事务中维护分区、索引和版本。
- locks.go 独占任务和工作流。核对占锁人和时间后抢锁。提交时校验令牌和固定类型。调度改动检查原目标和新目标的占锁。
- collaboration_test.go 验证迁移、双实例、抢锁、调度互斥、只读与类型约束。
- dependencies.go 校验任务与工作流依赖。连接上游末节点和下游起点。
- bundle.go 收集上游、关联任务和目录。预演合并并生成逐项差异。
- releases.go 按角色和环境受理单据。冻结版本并原子发布。保留每步操作记录。
- releases_test.go 核对依赖、差异、审批隔离、版本冲突、程序包与发布快照。
- streams.go 为已提交的 Flink 任务提供校验、启停与查态。保存云回执。
- streams_test.go 核对操作互斥、待核对状态、重启和只读权限。
- validation.go 校验开发目录的五层上限与父级。校验参数和工作流依赖。保存时检查调度和基线引用、告警规则与查询结构。
- plan.go 展开工作流和任务上游。冻结版本、参数与运行范围。检查 DLC 执行条件。
- schedule.go 按时区解释五段 Cron。在运行环境按整分钟派发计划。
- journal.go 用同机 runs.db 去重，保存实例、心跳与停止指令。活动实例优先。裁剪旧日志时保留当日基线摘要。运行数据不改运维版本。
- runner.go 调度就绪节点，记录实例、重试、停止和超时。仅在 DLC 模式提交合规 SQL。
- run_api.go 按环境、角色、锁和版本校验手动运行。提供实例、基线摘要与停止入口。
- runner_test.go 以临时目录验证双实例、分支失败、停机、失联、调度时区、基线保留与执行模式。
- jars.go 限制上传目录。按当前环境的任务引用下载。上线时核对本地 JAR 的 SHA-256。
- import_sample.py 只读打开案例库。向新目录输出 seed.json。拒绝覆盖已迁移目录。
- service_test.go 在临时目录验证精简样例、目录深度、旧记录兼容、冲突、重启、工作流、基线规则和程序包隔离。
- cmd/ 由 main.go 启动独立服务。
- sample/ 提供一个门店日报工作流和一个独立实时任务。详见 sample/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
