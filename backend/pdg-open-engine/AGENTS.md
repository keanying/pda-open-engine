# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 返回 common.Service。向工作区传递环境连接、程序包目录和旧文件导入开关。
cmd/ 独立服务入口。
api/ 解码 HTTP 请求。验证身份、环境、编辑锁、上线锁和版本。核验运行记录，返回审批候选人。
domain/ 定义目录、任务、嵌套工作流、依赖、参数、调度和基线规则。运行按目标校验。
release/ 对比相邻环境，计算需整体验证的主流程和独立任务，冻结上线包、主流程锁定范围与运行凭据。合并关联调度与基线，保留目标自建规则。
repository/ 新库初始化空工作区。显式启用时迁移旧文件。在环境库提交版本。共享事务写入上线单和审计。差异摘要只进入源环境 Redis。
scheduler/ 每个启用环境独立调度。按选区展开任务和工作流，跨过空节点保留依赖。调度实例并记录运行快照和独立节点日志。保留归档后的完整运行结果，供打包核验。
tools/ 从本机案例生成初始数据。不会随服务启动。

[PROTOCOL]: Update this header on change, then check AGENTS.md
