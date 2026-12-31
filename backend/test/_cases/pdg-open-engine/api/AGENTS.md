# api/
> L2 | Parent: ../AGENTS.md

collaboration_test.go 验证一次迁移、多实例共享画布、旧租约失效、版本冲突与任务抢锁互斥。
compare_test.go 核对权限、环境运行隔离、旧版本拒绝和打包差异。验证三环境配置流转、仅发布基线和并发冲突回滚。
governance_test.go 验证任务配置的权限、版本和审计。覆盖新建、试跑和存量任务。
nested_test.go 验证多层工作流的选区、冲突定位、空子工作流、顺序、参数、共享子流程的任务锁、周期和打包。
release_check_test.go 核对完整运行、空流程、旧单补验与撤回。候选人按最新授权去重。验证原包不符时拒绝审批，审批人重启后仍可发布原包。无调度的旧包不补入当前规则。
release_locks_test.go 覆盖主流程范围、共享画布防写、跨窗口和多实例、并发提交与发布、旧令牌、重叠旧单、撤回和三环境上线隔离。
releases_test.go 在 SQLite 和 MySQL 同实例与跨实例分库核对元数据、当前环境本人申请、本人发布和同名账号隔离。覆盖完整运行拦截、运维禁止发布、驳回自动解锁、跨环境依赖检查、快照和程序包。关联调度计入变更清单。
service_test.go 验证分区提交、重启、基线与旧工作区兼容。
streams_test.go 验证作业互斥、重启与只读权限。
runs_test.go 验证手动执行调度的发起人。覆盖拒绝伪造、他人停止和重读记录。验证节点自检、无关草稿隔离、空任务、选区、停止与版本边界。验证实例摘要与逐任务日志的返回范围。

[PROTOCOL]: Update this header on change, then check AGENTS.md
