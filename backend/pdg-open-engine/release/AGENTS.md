# release/
> L2 | Parent: ../AGENTS.md

bundle.go 生成上线范围、含表标识的差异和目标合并结果。按合并后的依赖重新校验。
compare.go 复用打包判定，对比整个环境或一个对象。目标独有对象继续保留。
compare_test.go 验证目标独有项、摘要字段和明细范围。
ticket.go 约束撤回、审批、驳回与上线的操作人、环境和状态。
ticket_test.go 核对角色分离、操作环境和失败后单据状态。

[PROTOCOL]: Update this header on change, then check AGENTS.md
