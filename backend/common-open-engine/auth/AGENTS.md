# auth/
> L2 | Parent: ../AGENTS.md

identity.go 核验全站会话和环境授权。鉴权前核对跨实例提交。StageMembers 按目标环境读取处理人。挂载个人记录和申请接口。
environments.go 校验请求头。为每个环境绑定独立授权库，保留公共账号库。离线启动时恢复旧账号角色。
accounts.go 分两次批查环境授权和公共角色。建号与初始授权共同提交。变更基础角色时使旧授权失效，清理各环境导出快照。
access_audit.go 从当前环境库读取相邻授权版本。行范围只返回字段和数量。
account_api.go 登录后按环境提供授权目录和联系人。仅管理员可读账号清单和日常授权。超级管理员可分配高权限角色。相同授权不改版本。
roles.go 解析共用的八类角色模板。约束模块和操作上限，兼容旧角色快照。开发保留 PDG 和打包权限时可发布本人已获批的单。
permissions.go 依据当前环境授权目录校验模型、字段、行与标签。核验模块、查询与本人发布资格。
requests.go 校验模型、字段、行、标签、环境与期限。合并生效中的临时授权。
request_store.go 在目标环境连接上按申请人和授权版本隔离单据。按原目标分流离线旧单。唯一键防重复。按原状态更新。限频清理过期快照。
request_api.go 运维申请绑定当前环境。按本人、数据审批、运维审批和回收权限查询环境库中的单据。
export.go 从本人 PDQ 查询缓存截取所选列。审批记录不含行数据。
sessions.go 按登录人列出和撤销个人会话。仅离线模式使用 sessions.db。
catalog.go 校验环境模型、等级、字段和标签。过滤下架对象，失效行范围不得放宽为全表读取。
password.go 统一首次设密和 PDS 建号密码规则。启动前检查平台预置哈希。

[PROTOCOL]: Update this header on change, then check AGENTS.md
