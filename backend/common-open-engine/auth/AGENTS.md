# auth/
> L2 | Parent: ../AGENTS.md

identity.go 用服务端账号表验证登录与角色。Current 返回当前身份。访问日志复用已核验的登录账号。
sessions.go 按登录人列出和撤销个人会话。共用本机 sessions.db。
identity_test.go 验证跨服务登录、身份隔离、会话失效和网关边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
