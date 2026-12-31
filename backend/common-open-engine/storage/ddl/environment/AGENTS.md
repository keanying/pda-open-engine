# environment/
> L2 | Parent: ../AGENTS.md

环境库沿用父目录 0000_history.sql 的记录格式。版本与公共库分开校验。

0001_access.sql 绑定平台和环境。保存账号授权版本与申请。
0002_development.sql 持久化开发工作区、版本、对象、租约和流作业。
0003_operations.sql 持久化实例、运行凭据、基线和调度去重记录。
0004_collections.sql 按模块和账号保存业务集合版本与每条记录。不承载审批和鉴权。
0005_inspection.sql 增加只读检索列。提取授权角色、申请对象、工作区版本、运行状态与发起人。
0006_instances.sql 保存与平台共享的绑定标识和最后一次跨实例提交回执。

[PROTOCOL]: Update this header on change, then check AGENTS.md
