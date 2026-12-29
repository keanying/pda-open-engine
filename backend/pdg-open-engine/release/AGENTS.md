# release/
> L2 | Parent: ../AGENTS.md

bundle.go 递归收集子工作流和成员任务。保留空流程结构。生成含表标识的差异和目标合并结果。按合并后的依赖重新校验。
compare.go 复用打包判定，对比整个环境或一个对象。目标独有对象继续保留。
ticket.go 约束撤回、审批、驳回与上线的操作人、环境和状态。
verification.go 追溯根工作流。按运行图剔除空节点和重复上游。定义整体验证凭据。

[PROTOCOL]: Update this header on change, then check AGENTS.md
