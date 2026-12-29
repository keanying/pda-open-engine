# src/
> L3 | Parent: ../AGENTS.md

## 入口
main.js 加载 JetBrains Mono、全局样式和图标，注册统一页头、提示图标、侧面板布局、底部结果窗口、DatePicker 等基础组件和 v-fill、v-tip、v-choice 指令，挂载统一登录入口。
identity.js 记录当前会话和账号。隔离个人存储，切换前触发保存。
App.vue 按路由从 pages/<模块>/ 加载页面。主侧栏的首页链接与 index.html 的标签页图标共用圆角图标 favicon.svg。主侧栏与目录共用圆角收展样式。SelectPanel 为全站展开选项。Status 在顶栏显示服务检查结果。顶栏显示登录账号、退出和 PDG 环境入口。用 ModuleSwitch 切换模块。PDG 查询沿用开发菜单高亮。PDG 自行处理命令，跳过全局演示点击逻辑。顶栏和抽屉共用 ModuleIcon。抽屉把模块代码放在说明前。用 VanishingInput 发起全局搜索。窗口宽度跨过 1024px 时收起导航抽屉和模块菜单。图表跟随容器调整尺寸。切页前调用 flushEditors。写入失败时保留编辑器。切页后释放图表和观察器。
queryExecution.js 按界面确认的模式提交只读查询。PDG 与 PDQ 共享取消、轮询和快照翻页。
api.js 按运行时前缀生成服务地址。serviceRequest 发送同源请求并核对账号。支持 JSON 响应和程序包下载。服务状态、SQL 辅助、PDG 工作区和 JAR 上传共用连接失败、超时和响应异常提示。

## fonts/ 本地字体
jetbrains-mono.css 注册七个本地字形文件。ModuleIcon 使用 pda-icon.ttf 和 module-icons.ttf。见 fonts/AGENTS.md。

## styles/ 全局样式
style.css 使用 JetBrains Mono，禁用代码连字与自动间距。输入层、着色层和行号共用 13px 字号、17px 行高和 4px 上下留白。当前行底色随内容同步滚动。日志排版由 TaskLog.vue 负责。editorSetup.js 默认隐藏代码滚动条。PDG 的 CodeEditor.vue 单独显示横向滚动条。工具栏与对话栏按可用空间伸缩。定义代码高亮的明暗配色、桌面整体缩放（根字号 81%、--z=0.9，小号文字设 10.5–12px 可读下限）、统一按钮（primary / primary danger / minor）与面板（panel）、面板标题默认字号、Semi 风格表格/输入/按钮/分页、分页与左侧面板贴底、勾选标签、侧栏滚动条、页头对齐、侧面板两栏与圆角收展按钮、即席查询右栏的编辑区与结果窗口和窄屏卡片布局。操作提示、说明、菜单和模态弹窗共用浮层样式与动效。模态弹窗按视口居中，长内容在窗口内滚动。抽屉靠右，标题和页脚各有高度上限。资产表按容器宽度调整列数。单行搜索与多行发送共用圆角输入框和箭头按钮。

## router/ 路由
routes.js 定义模块分组、导航和路由标识。PDG 直达数据开发。侧栏另列数据基线和数据运维。查询从开发目录标题旁进入。aliases 保留旧页面跳转。

## store/ 跨页面状态
health.js 并发检查运行时清单中的模块。workspaceError 汇入 PDG 工作区加载错误。
queries.js 保存三级文件夹和查询任务。addTask 统一生成文件头。renameTask 只同步文件名。按账号和标签页记住当前文件。保存前读取最新列表，冲突时另存副本。
editorSave.js 合并连续输入。处理保存快捷键、页面切换、窗口失焦、离开和失败重试。
scriptDraft.js 按账号、接口、标签或新建入口区分本地 SQL 草稿。恢复表单后继续编辑，提交或放弃时清除。
sqlFile.js 为 PDQ 和 PDG 生成 # 注释。保留 Shell 解释器声明。分离文件头和正文，定位手填字段，计算变更列宽。fileView 为查询历史提取只读预览。
workspace.js 保存跨页面选择，调用 mock.js 读写演示记录；startFlow 记下「新建 / 编辑 API」意图（来源类型、引用资产、目录）并跳到 API 目录，由那里打开 ApiEditor 弹窗；apiDirs 保存 API 目录树（路径表示层级），dirTree 按先序展开。
ledger.js 按账号同步响应式列表和浏览器存储，生成下载文件。readList 和 writeList 用于查询文件的快照读写。

## directives/ 指令
choice.js v-choice 打开 SelectPanel。保留原生 select 的表单和键盘语义。
fill.js v-fill 让桌面端侧面板和即席查询右栏各自延伸到视口底部。
tip.js 用 v-tip 为图标与菜单显示操作说明。悬停或键盘聚焦时在顶层展开。positionTip 让箭头跟随触发器。滚动、点击、移出、失焦和 Esc 关闭。

## mock/ 演示数据
mock.js 复用登录账号 currentUser，提供资产检索、试算和本地记录接口。
resources.js 定义 30 个列表的字段、动作和初始样例（模型只有物理表模型，列为表名、数据源、业务域、数据域、等级、字段数、划分状态、来源状态；数据域带表名匹配）。
catalog.js 读取 pdq-open-engine/sample.json 的表结构与样例。业务域 → 多级数据域文件夹（最多 5 层；移动、更名、内容为空才可删除；模型 / 标签归属）、标签规格与计算（TAG_FUNCS、specSql、parseSql、evalSpec / tagValues、saveTag）、数据源的表与引用（modelServices 按模型列出 API 与查询。sourceRefs 按数据源汇总模型、标签与服务）、模型字段与样例数据、标签引用字段、任务日志、审批规则（approvalChain：按申请类型、数据等级和是否明文生成审批链；maskedFields / hasPlain：脱敏字段与明文权限；addPeriod / expiryState / grant：授权期限与续期；matchDomain / syncTables：按数据域表名匹配预划分模型，同步时比对删表与结构变化；tagIssue / modelIssue / setSource：来源异常的影响与处理）与节点、消息正文。
apiService.js 提供 PDD 的 API 规格、保存、全局 Key、订阅和模拟调用。把旧单键关联转换为多条件列表。模型和标签以 AND 匹配，SQL 可识别嵌套参数。API_KEY_HEADER 统一模拟调用、curl 与 OpenAPI 的请求头名。API_KEY_HINT 提供共用说明。sampleArgs 生成参数示例。
apiParams.js 统一请求参数树。copyParams 隔离编辑草稿，paramError 校验配置，validateArgs 定位错误路径，paramFilter 编译字段条件。sampleParams、paramRows 和 objectSchema 分别生成示例、文档路径和 OpenAPI 结构。
queries.js 按字段和条件筛选订单样例，计算分组结果（顶栏动作的查询预览用）。
sqlrun.js 从文件提取正文并在样例行上模拟只读查询。runSql 支持 IN 和 NOT IN。PDG 通过 resolveTable 提供项目表样例。assist 根据当前订单明细语句和对话条件生成 SQL。缺少口径时追问，检查时仅修正可识别的查询列和分组。
charts.js 按页面提供 Plotly 演示数据和布局（运营、聚合、结果、监控、告警）。从页面读取字体栈，图表标签使用 500 字重。
sample.sql.txt 提供 SQL 工作台初始示例。

## 子目录
components/ 按职责分为 base、layout、business 和 shell 四类组件。
pages/ 按 PDA、PDT、PDQ、PDD、PDS、PDG 模块分目录存放路由页面，首版不启用 PDK。

[PROTOCOL]: Update this header on change, then check AGENTS.md
