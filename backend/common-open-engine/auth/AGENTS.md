# auth/
> L2 | Parent: ../AGENTS.md

identity.go 从启动变量读哈希和网关密钥。用服务端账号表验证登录与角色。会话持久化到业务库。Current 返回当前身份。访问日志复用已核验的登录账号。每次请求核对最新模块授权。登录后仅提供授权联系人姓名。业务接口用 RoleMembers 按角色读取账号标识和姓名。
accounts.go 按身份来源合并配置与新增账号。授权按版本追加。登录单独读取密码哈希。
access_audit.go 按授权版本展示变更项。行范围只返回字段和数量。
account_api.go 返回当前授权联系人。仅管理员能读取全量账号、新增账号和修改权限。创建时按单角色授权。只有超级管理员可分配高权限角色。保存相同策略时保留版本。
roles.go 解析共用的八类角色模板。约束模块和操作上限，兼容旧角色快照。开发保留 PDG 和打包权限时可发布本人已获批的单。
permissions.go 校验模型、字段、行、共享标签编码与查询能力。按业务归属划分 PDG 与 PDS 接口。上线单接口区分本人发布和全局发布。按集合比较授权范围。
requests.go 校验模型、字段、行、标签、环境与期限。合并生效中的临时授权。
request_store.go 申请人和授权版本隔离。唯一键防重复。按原状态更新。限频清理过期快照。
request_api.go 依据本人、数据审批、运维审批和回收范围查询与处理单据。
export.go 从本人 PDQ 查询缓存截取所选列。审批记录不含行数据。
sessions.go 按登录人列出和撤销个人会话。仅离线模式使用 sessions.db。

[PROTOCOL]: Update this header on change, then check AGENTS.md
