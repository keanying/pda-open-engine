# auth/
> L2 | Parent: ../AGENTS.md

identity.go 核验全站会话和当前环境授权。登录返回启用顺序与联系人。StageMembers 按目标环境读取处理人。挂载个人记录和申请接口。
environments.go 校验请求头。为每个环境建立独立的授权视图。离线启动时恢复旧账号角色。
accounts.go 从公共库读取账号与基础角色。按环境追加授权版本。变更角色使其他环境的旧授权失效。
access_audit.go 在当前环境核对相邻授权版本。行范围只返回字段和数量。
account_api.go 返回当前授权联系人。仅管理员能读取全量账号、新增账号和修改权限。建号时全局分配基础角色。业务授权限当前环境。只有超级管理员可分配高权限角色。保存相同策略时保留版本。
roles.go 解析共用的八类角色模板。约束模块和操作上限，兼容旧角色快照。开发保留 PDG 和打包权限时可发布本人已获批的单。
permissions.go 校验模型、字段、行、共享标签编码与查询能力。按业务归属划分 PDG 与 PDS 接口。上线单接口区分本人发布和全局发布。按集合比较授权范围。
requests.go 校验模型、字段、行、标签、环境与期限。合并生效中的临时授权。
request_store.go 按环境、申请人和授权版本隔离。按原目标分流离线旧单。唯一键防重复。按原状态更新。限频清理过期快照。
request_api.go 运维申请绑定当前环境。依据本人、数据审批、运维审批和回收范围查询与处理单据。
export.go 从本人 PDQ 查询缓存截取所选列。审批记录不含行数据。
sessions.go 按登录人列出和撤销个人会话。仅离线模式使用 sessions.db。

[PROTOCOL]: Update this header on change, then check AGENTS.md
