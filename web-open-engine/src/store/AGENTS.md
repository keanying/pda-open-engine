# src/store/
> L2 | Parent: ../AGENTS.md

endpointIndex.js 按 ID 划分普通 API 编辑行与线上行。资产检索与下游引用共用。
endpoints.js 按环境读取普通 API 目录。核验开发权限。同步本人订阅和密钥状态。
inbox.js 合并本人申请和基线通知。告警按版本标读。消息定位实例或基线。顶栏、工作台和消息中心共用。
identity.js 记录会话、环境、账号和授权联系人。比较临时授权是否只增加查询范围。isShared 只用于标识可见条目。核验模块、页面、创建 API、数据范围与导出。导出记录随 PDQ 开放。按共享模板区分八类角色，按功能生成 PDS 菜单。区分本人上线申请和团队上线单访问权。按账号和环境隔离本地业务记录，切换前触发保存。
environment.js 优先使用链接中的环境。未指定时按账号恢复标签页偏好。停用环境拒绝进入。切换前复核身份并保存工作区，切换后清除旧运维定位。
pdgEnvironment.js 复用全站环境。按环境和授权计算开发、运维和打包目标。
records.js 按版本加载账号与环境的业务集合。空集合不会回退本机记录。成批提交，冲突时保留草稿。
health.js 并发检查运行时清单中的模块。workspaceError 汇入 PDG 工作区加载错误。
queries.js 查询目录从空集合开始。新建时写文件头。按文件保存 SQL 和对话。重命名保留历史，跨窗口冲突另存副本。
editorSave.js 合并连续输入。处理保存快捷键、页面切换、窗口失焦、离开和失败重试。
scriptDraft.js 按账号和入口复用本地 SQL 草稿键。apiDraftSource 优先取查询编号，缺省时取转入原文。恢复时核对接口修订号。保存前拒绝覆盖新修订的草稿。提交或放弃时只清除本次草稿。
sqlFile.js 为 PDQ 和 PDG 生成 # 注释。保留 Shell 解释器声明。分离文件头和正文，定位手填字段，计算变更列宽。fileView 为查询历史提取只读预览。
workspace.js 复用 navigation 跳转并接收跨页意图。将 PDA 模型编码、文件编号或 PDT 指标问数意图交给 PDQ。按 API ID 定位跨页草稿。传入 PDQ 快照编号和模型选列。暂存跨页搜索、授权、目录和接口草稿。当前环境的 API 目录以服务端记录为准。
ledger.js 按账号和环境读写列表。未开启集合接口时保留本机存储。
catalog.js 登记后合并新标签名。接收当前环境的模型、字段和标签元数据。空目录不生成表或数据行。

[PROTOCOL]: Update this header on change, then check AGENTS.md
