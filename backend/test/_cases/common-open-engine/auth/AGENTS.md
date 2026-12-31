# auth/
> L2 | Parent: ../AGENTS.md

environments_test.go 在 SQLite、同实例和跨实例 MySQL 验证全站登录、角色变更、环境授权和申请隔离。核对旧申请分流与无效请求头。
records_test.go 按实例核对个人记录与环境隔离。覆盖账号和模块隔离、集合版本、冲突回滚、重启恢复及非法字段拦截。
identity_test.go 验证跨服务登录、授权联系人、建号与授权持久化、模块访问、授权版本冲突、审批角色候选人、身份隔离、会话失效和网关边界。隔离 MySQL 用例核验跨服务登录与并发授权。

requests_test.go 验证八类角色、开发本人发布与授权回收、审批队列隔离、授权范围、撤回、驳回、回收和指定环境的临时运维到期。核对相同授权不变更版本、旧账号上限、授权记录、动态联系人和导出。

[PROTOCOL]: Update this header on change, then check AGENTS.md
