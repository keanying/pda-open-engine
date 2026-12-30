# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 返回 common.Service。OpenStorage 接入共享业务库和程序包目录。
cmd/ 独立服务入口。
api/ 解码 HTTP 请求。验证身份、环境、编辑锁、上线锁和版本。核验运行记录，返回审批候选人。
domain/ 定义目录、任务、嵌套工作流、依赖、参数、调度和基线规则。运行按目标校验。
release/ 对比相邻环境，计算需整体验证的主流程和独立任务，冻结上线包、主流程锁定范围与运行凭据。合并关联调度与数据基线。
repository/ 迁移旧工作区。在业务库提交版本和审计。按上线单状态合并上线锁与编辑租约。仅差异摘要进入 Redis。
scheduler/ 按选区展开任务和工作流，跨过空节点保留依赖。调度实例并记录运行快照和独立节点日志。保留归档后的完整运行结果，供打包核验。
tools/ 从本机案例生成初始数据。不会随服务启动。

[PROTOCOL]: Update this header on change, then check AGENTS.md
