# auth/
> L2 | Parent: ../AGENTS.md

identity_test.go 验证跨服务登录、授权联系人、建号与授权持久化、模块访问、授权版本冲突、审批角色候选人、身份隔离、会话失效和网关边界。隔离 MySQL 用例核验跨服务登录与并发授权。

requests_test.go 验证八类角色、开发本人发布与授权回收、审批队列隔离、授权范围、撤回、驳回、回收和临时运维到期。核对相同授权不变更版本、旧账号上限、授权记录、动态联系人和导出。

[PROTOCOL]: Update this header on change, then check AGENTS.md
