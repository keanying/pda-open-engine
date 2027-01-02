# src/pages/pds/
> L2 | Parent: ../AGENTS.md

review.vue 按角色切换本人申请、数据与导出审批、运维审批。
releases.vue 为审批人和发布人按当前环境展示团队上线单。提交时间使用来源时区。按状态、单号、提交人、当前处理人和变更说明筛选。分页后打开详情。
taskPolicy.vue 超级管理员核对新建任务开关差异。按版本提交全局配置。
auth.vue 读取当前登录来源、角色与会话。允许撤销本账号的其他会话。
users.vue 管理员按姓名与角色筛选、新增账号和配置授权。高权限角色由超级管理员分配。
moduleAccess.vue 设置账号可访问的模块、业务角色与查询能力。
roles.vue 展示角色上限。按账号收回或恢复功能。
levels.vue 按等级、类型和搜索条件列出当前环境授权目录与模型来源。区分空目录与筛选无结果。
modelAccess.vue 配置可查询模型。
fieldAccess.vue 限定已授权模型的可读字段。
rowAccess.vue 按单字段允许值限定可查询行。
tagAccess.vue 按编码授权可见标签。
apply.vue 与即席查询复用模型范围表单。区分空目录和已获权。为本人申请模型字段与行、标签或当前环境的临时运维权限。
revoke.vue 查看和回收申请授权。固定授权跳转账号目录。
masking.vue 仅展示当前环境目录标注的脱敏字段，不推测遮盖方式。
credentials.vue 复用 PDD 环境密钥。显示本人订阅的普通 API 数。可查看状态、轮换和撤销。
audit.vue 查询真实操作审计。开发操作与查询审批按游标翻页。点击编号追查申请与下载。授权变更按版本查阅。指标与服务页签按游标查询调用与操作摘要。
alerts.vue 根据账号与申请显示待核查的授权和单据。

[PROTOCOL]: Update this header on change, then check AGENTS.md
