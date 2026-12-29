# approval/
> L2 | Parent: ../AGENTS.md

ApprovalFlow.vue 审批流程抽屉：当前账号、有效期与申请信息、数据等级与审批规则、纵向节点（已完成、处理中、驳回、撤回、未执行）。
ApprovalRule.vue 权限申请页、导出页侧栏：按等级和是否明文显示本次审批链与 F1～F4 规则对照。
Records.vue 下载前核对账号导出权限。以表格展示申请状态、处理意见和批准后的下载，分页贴底；点击申请名称打开 ApprovalFlow；按审批链逐级通过，状态下显示当前节点，任一级驳回即结束。已通过的权限申请显示到期日并可续期（重新审批，从原到期日顺延）。记录按账号保存。回收只列有效、待生效、已过期或撤销的权限。导出获批七日内可下载，下载前复核明文授权。

[PROTOCOL]: Update this header on change, then check AGENTS.md
