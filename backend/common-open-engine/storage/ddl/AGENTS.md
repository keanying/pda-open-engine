# ddl/
> L2 | Parent: ../AGENTS.md

0000_history.sql 初始化迁移记录表。
0001_sessions.sql 保存登录会话摘要和过期时间。
0002_workspace.sql 创建工作区、版本、对象、租约、审批、审计与作业表。
0003_scheduler.sql 创建实例、基线摘要和调度去重表。
0004_release_indexes.sql 补齐按源与目标环境查询上线单的索引。
0005_task_policy.sql 新增全局新建任务配置版本与账号审计索引。
0006_run_check.sql 保存裁剪后的最近完整运行摘要，供打包核验。
0007_account_access.sql 分登录方式持久化平台账号与授权版本。
0008_permission_requests.sql 按登录方式保存权限单。独立索引限制同范围并发申请。
0009_platform.sql 绑定环境库。提取全局账号角色和上线单提交人。补充审批和审计索引。
0010_instances.sql 按绑定标识区分不同实例上的同名库。记录待恢复的跨实例事务决定。
environment/ 独立维护环境库授权、审计、工作区、个人业务记录和运行记录的版本序列。
0011_applicant_order.sql 按账号、来源环境、时间降序和单号升序建立本人上线单索引。
0012_data_audit.sql 兼容单库的申请与查询审计。分库部署只写入环境库同名表。
0013_baseline_notices.sql 兼容单库的基线收件箱。分库部署写入环境库。

[PROTOCOL]: Update this header on change, then check AGENTS.md
