# pds/
> L2 | Parent: ../AGENTS.md

ApprovalChain.vue 展示提交、审批和发布链路。标明当前处理人、环境和终止原因。
ReleaseDetail.vue 展示冻结内容、运行依据和操作历史。确认后按环境提交意见，向列表同步新状态。
GovernancePage.vue 仅预置演示账号可切换到提供的本地样例。
AccountDirectory.vue 为组织管理和权限页面提供账号检索与授权入口。
CreateAccount.vue 按登录方式采集账号、姓名和初始密码。只允许管理员建号。
AccessDialog.vue 编辑模块、角色、数据范围与查询能力。冲突时要求刷新。
access.js 生成独立权限草稿。规范化查询范围与授权版本。按行读取行级权限的允许值。
governance.js 说明角色范围和操作名称，按姓名、账号和角色筛选成员。
PolicyOptions.vue 提供任务类型和 SQL 引擎的单项与整组开关。只读账号仅查看状态。
tickets.js 将操作事件转换为审批步骤。支持按当前处理人筛选。根据账号角色、环境、审批人及状态限制可见动作。

[PROTOCOL]: Update this header on change, then check AGENTS.md
