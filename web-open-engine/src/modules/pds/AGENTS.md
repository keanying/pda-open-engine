# pds/
> L2 | Parent: ../AGENTS.md

AccessAudit.vue 按操作人和被授权账号查版本。展开授权结果，不展示行值。
ApprovalChain.vue 展示提交、审批和发布链路。标明当前处理人、环境和终止原因。
ReleaseDetail.vue 展示原包、补验依据及阻断原因。展示上线锁的生效范围和驳回自动解锁提示。审批单独确认。点发布按钮直接提交，无需填写发布意见。从源环境查看时也能向目标环境发布。操作冲突时刷新详情和列表状态。
GovernancePage.vue 仅预置演示账号可切换到提供的本地样例。
AccountDirectory.vue 从告警定位账号。按角色筛选或清除筛选。角色表分项换行，窄屏将功能放在模块下方。按授权版本提示是否更新。
CreateAccount.vue 按登录方式采集角色、账号、姓名和初始密码。只允许管理员建号。
AccessDialog.vue 按角色上限编辑模块、功能、数据范围与查询能力。冲突时要求刷新。
access.js 从字段说明解析脱敏与分级。生成含功能开关的独立权限草稿。规范化查询范围与授权版本。按行读取行级权限的允许值。
requests.js 按时间合并本人申请。按类型区分授权已通过与上线待发布。映射单据名称与行条件。对下载值做公式防护和 XML 转义。
RequestTable.vue 合并本人权限与上线申请，共用筛选和分页。上线申请打开 ReleaseDetail。数据、运维和回收队列各自读取。同步申请消息。按服务端操作清单确认审批或下载。
governance.js 从共享定义恢复角色默认值。为角色表和建号预览提供相同清单。约束可分配角色，筛选成员并识别授权与审批告警。
PolicyOptions.vue 提供任务类型和 SQL 引擎的单项与整组开关。只读账号仅查看状态。
tickets.js 将事件转为审批步骤。驳回保留意见并终止审批。按处理人筛选。按身份、当前候选人和环境判断发布入口。运行凭据决定能否通过或发布。

[PROTOCOL]: Update this header on change, then check AGENTS.md
