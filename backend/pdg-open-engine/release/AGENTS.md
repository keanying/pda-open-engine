# release/
> L2 | Parent: ../AGENTS.md

bundle.go 递归收集子工作流和成员任务。保留空结构。校验合并后的依赖。补验时比对变更清单和合并结果。
compare.go 复用打包判定，对比整个环境或一个对象。目标独有对象继续保留。
ticket.go 约束撤回、审批、驳回与上线的操作人、环境和状态。禁止自审。审批后核验发布资格与目标环境审批事件。仅待审批和待发布时持有上线锁。审批通过时单独记录旧单的补验依据。
scope.go 复用画布和上游关系。按来源版本固定主流程、子流程和任务的上线锁范围。
verification.go 追溯根工作流。按运行图剔除空节点和重复上游。定义整体验证凭据。

[PROTOCOL]: Update this header on change, then check AGENTS.md
