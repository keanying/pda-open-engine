# environment/
> L2 | Parent: ../AGENTS.md

环境库沿用父目录 0000_history.sql 的记录格式。版本与公共库分开校验。

0001_access.sql 绑定平台和环境。保存账号授权版本与申请。
0002_development.sql 持久化开发工作区、版本、对象、租约和流作业。
0003_operations.sql 持久化实例、运行凭据、基线和调度去重记录。
0004_collections.sql 按模块和账号保存业务集合版本与每条记录。不承载审批和鉴权。
0005_inspection.sql 增加只读检索列。提取授权角色、申请对象、工作区版本、运行状态与发起人。
0006_instances.sql 保存与平台共享的绑定标识和最后一次跨实例提交回执。
0007_dispatch_indexes.sql 对齐运行历史、排队、失联回收、基线摘要、过期清理和有效授权复核。

0008_metrics.sql 按环境存指标、任务、发布版本、订阅、密钥摘要、批次和审计。
0009_data_audit.sql 分环境存查询、授权申请、处理和下载摘要。按账号和关联编号定位流水。
0010_baseline_notices.sql 保存负责人每日基线消息。用告警版本校验已读回执。
[PROTOCOL]: Update this header on change, then check AGENTS.md
