# src/pages/pds/
> L2 | Parent: ../AGENTS.md

review.vue 用 Records 展示权限审核。
releases.vue 按操作环境查询上线单。按状态、单号、提交人、当前处理人和变更说明筛选。分页后打开详情。
taskPolicy.vue 核对新建任务开关差异。按版本提交全局配置。
auth.vue 读取当前登录来源、角色与会话。允许撤销本账号的其他会话。
users.vue 按平台身份展示本人或全部账号，支持搜索和角色筛选。
roles.vue 说明平台角色权限、作用范围与本人角色。
levels.vue 用 DataList 展示 PDS 的数据分级。
modelAccess.vue 用 DataList 展示 PDS 的模型权限。
fieldAccess.vue 用 DataList 展示 PDS 的字段权限，脱敏字段标出能否申请明文。
rowAccess.vue 用 DataList 展示 PDS 的行级权限。
tagAccess.vue 用 DataList 展示 PDS 的标签权限。
apply.vue 渲染 PDS 的权限申请；勾选明文时选字段（F4 不可选）并限期 7 / 30 日，侧栏展示审批链和当前账号最近的申请。
revoke.vue 用 Records 查看授权、到期及撤销记录。排除导出和待审批申请。
masking.vue 用 DataList 展示 PDS 的字段脱敏，等级列标出能否申请明文。
credentials.vue 用 DataList 展示 PDS 的应用认证。
audit.vue 查询真实操作审计。按账号、动作筛选并用游标翻页。
alerts.vue 用 DataList 展示 PDS 的安全告警。

[PROTOCOL]: Update this header on change, then check AGENTS.md
