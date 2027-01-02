# auth/
> L2 | Parent: ../AGENTS.md

environments_test.go 在 SQLite、同实例和跨实例 MySQL 验证全站登录、角色变更、环境授权和申请隔离。核对旧申请分流与无效请求头。
records_test.go 验证个人记录按账号、模块和环境隔离。核对版本、冲突回滚和重启恢复。往返读写带层级、筛选和临时计数的对话。保存纯检索标志。拦截工具清单、结果行和未知嵌套字段。
identity_test.go 验证跨服务登录、授权联系人、单库并发审批与审计、建号与授权持久化、模块访问、授权版本冲突、审批角色候选人、身份隔离、会话失效和网关边界。隔离 MySQL 用例核验跨服务登录与并发授权。

data_audit_test.go 验证审批与审计同事务、自审拦截、分页隔离、回收清除快照与重新授权。
requests_test.go 验证授权目录空态、跨环境隔离、下架收权、八类角色、超级管理员旧快照与跨环境降级、本人发布、授权和导出。核对补列保留原行范围，拒绝旧授权版本的审批。覆盖撤回、驳回、回收、到期、旧账号和授权审计。

[PROTOCOL]: Update this header on change, then check AGENTS.md
