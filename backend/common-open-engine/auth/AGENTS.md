# auth/
> L2 | Parent: ../AGENTS.md

identity.go 从启动变量读哈希和网关密钥。用服务端账号表验证登录与角色。会话持久化到业务库。Current 返回当前身份。访问日志复用已核验的登录账号。每次请求核对最新模块授权。登录后仅提供授权联系人姓名。业务接口用 RoleMembers 按角色读取账号标识和姓名。
accounts.go 按身份来源合并配置与新增账号。授权按版本追加。登录单独读取密码哈希。
account_api.go 仅管理员能读取全量账号、新增账号和修改权限。创建时仅开放首页与 PDQ。
permissions.go 校验角色、模块、模型、字段、行、标签与查询能力。按业务归属划分 PDG 与 PDS 接口。
sessions.go 按登录人列出和撤销个人会话。仅离线模式使用 sessions.db。

[PROTOCOL]: Update this header on change, then check AGENTS.md
