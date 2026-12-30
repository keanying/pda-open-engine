# src/store/
> L2 | Parent: ../AGENTS.md

inbox.js 同步本人申请与事件已读标识。顶栏、工作台和消息中心共用。
identity.js 记录会话、账号和授权联系人。提供模块、页面、数据范围与导出操作判断。导出记录随 PDQ 开放。按共享模板区分八类角色，按功能生成 PDS 菜单。区分本人上线申请和团队上线单访问权。隔离个人存储，切换前触发保存。
pdgEnvironment.js 保留可用环境、当前环境、当前文件与分环境运维权限。
health.js 并发检查运行时清单中的模块。workspaceError 汇入 PDG 工作区加载错误。
queries.js 为无业务数据的账号提供 SELECT 1。保存三级文件夹和查询任务。addTask 统一生成文件头。renameTask 只同步文件名。按账号和标签页记住当前文件。保存前读取最新列表，冲突时另存副本。
editorSave.js 合并连续输入。处理保存快捷键、页面切换、窗口失焦、离开和失败重试。
scriptDraft.js 按账号、接口、标签或新建入口区分本地 SQL 草稿。恢复表单后继续编辑，提交或放弃时清除。
sqlFile.js 为 PDQ 和 PDG 生成 # 注释。保留 Shell 解释器声明。分离文件头和正文，定位手填字段，计算变更列宽。fileView 为查询历史提取只读预览。
workspace.js 暂存订阅检索路径、告警跳转的账号和申请目标与跨页面选择，调用 mock.js 读写演示记录；startFlow 记下「新建 / 编辑 API」意图（来源类型、引用资产、目录）并跳到 API 目录，由那里打开 ApiEditor 弹窗；apiDirs 保存 API 目录树（路径表示层级），dirTree 按先序展开。
ledger.js 新增账号不填入历史、任务和消息样例。按账号同步响应式列表和浏览器存储，生成下载文件。readList 和 writeList 用于查询文件的快照读写。

[PROTOCOL]: Update this header on change, then check AGENTS.md
