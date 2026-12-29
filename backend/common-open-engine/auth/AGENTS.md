# auth/
> L2 | Parent: ../AGENTS.md

identity.go 从启动变量读哈希和网关密钥。用服务端账号表验证登录与角色。会话持久化到业务库。Current 返回当前身份。访问日志复用已核验的登录账号。仅管理员可读完整账号目录。业务接口用 RoleMembers 按角色读取账号标识和姓名。
sessions.go 按登录人列出和撤销个人会话。仅离线模式使用 sessions.db。

[PROTOCOL]: Update this header on change, then check AGENTS.md
