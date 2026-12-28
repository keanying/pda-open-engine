# src/
> L3 | Parent: ../AGENTS.md

## 入口
main.js 加载本地字体和图标，注册统一页头、提示图标、侧面板布局、底部结果窗口、Semi 风格基础组件和 v-fill、v-tip 指令，挂载 Vue。
App.vue 管理浅色圆角悬浮可收起侧栏和独立导航；顶栏用 ModuleSwitch 按模块代码切换全部模块（浅色图标条，当前模块展开成靛蓝胶囊，悬停显示模块名），侧栏标题显示当前模块名，用 VanishingInput 做消散式全局搜索并提供全局搜索；负责异步页面和图表生命周期。按路由分组从 pages/<模块>/ 异步加载页面。

## styles/ 全局样式
style.css 定义代码高亮的明暗配色、桌面整体缩放（根字号 81%、--z=0.9，小号文字设 10.5–12px 可读下限）、统一按钮（primary / primary danger / minor）与面板（panel）、面板标题默认字号、Semi 风格表格/输入/按钮/分页、分页与左侧面板贴底、勾选标签、侧栏滚动条、页头对齐、侧面板两栏、即席查询右栏的编辑区与结果窗口和窄屏卡片布局。原生模态弹窗按视口水平和垂直居中，超高内容在弹窗内滚动。抽屉和菜单保留各自定位。

## router/ 路由
routes.js 定义模块分组、导航和路由标识；aliases 把旧页面标识跳到新页面。

## store/ 跨页面状态
queries.js 即席查询的文件夹（最多 3 层）与查询任务，存于本地列表 queryDirs / queryTasks。
workspace.js 保存跨页面选择，调用 mock.js 读写演示记录；startFlow 记下「新建 / 编辑 API」意图（来源类型、引用资产、目录）并跳到 API 目录，由那里打开 ApiEditor 弹窗；apiDirs 保存 API 目录树（路径表示层级），dirTree 按先序展开。
ledger.js 同步响应式列表和浏览器存储（键前缀 pda.tables.v7.），生成下载文件。

## directives/ 指令
fill.js v-fill 让桌面端侧面板和即席查询右栏各自延伸到视口底部。
tip.js v-tip 深色气泡提示（Semi Tooltip 规格），侧栏收起时的菜单名、顶栏图标按钮共用，和顶部模块切换的悬停气泡一致。

## mock/ 演示数据
mock.js 提供浏览器端检索、固定查询结果和本地记录接口。
resources.js 定义 30 个列表的字段、动作和初始样例（模型只有物理表模型，列为表名、数据源、业务域、数据域、等级、字段数、划分状态、来源状态；数据域带表名匹配）。
catalog.js 业务域 → 多级数据域文件夹（最多 5 层；移动、更名、内容为空才可删除；模型 / 标签归属）、标签规格与计算（TAG_FUNCS、specSql、parseSql、evalSpec / tagValues、saveTag）、数据源的表与被引用关系、模型字段与样例数据、标签引用字段、任务日志、审批规则（approvalChain：按申请类型、数据等级和是否明文生成审批链；maskedFields / hasPlain：脱敏字段与明文权限；addPeriod / expiryState / grant：授权期限与续期；matchDomain / syncTables：按数据域表名匹配预划分模型，同步时比对删表与结构变化；tagIssue / modelIssue / setSource：来源异常的影响与处理）与节点、消息正文。
apiService.js 提供 PDD 的 API 规格、保存、全局 Key、订阅和模拟调用。把旧单键关联转换为多条件列表。模型和标签以 AND 匹配，SQL 可识别嵌套参数。sampleArgs 和 curlOf 提供调试与文档示例。
apiParams.js 统一请求参数树。copyParams 隔离编辑草稿，paramError 校验配置，validateArgs 定位错误路径，paramFilter 编译字段条件。sampleParams、paramRows 和 objectSchema 分别生成示例、文档路径和 OpenAPI 结构。
queries.js 按字段和条件筛选订单样例，计算分组结果（顶栏动作的查询预览用）。
sqlrun.js 为即席查询和 API 提供只读 SQL 模拟执行与日志。runSql 支持 IN、NOT IN 列表，highlight 提供语法着色，assist 模拟辅助查询。
charts.js 按页面提供 Plotly 演示数据和布局（运营、聚合、结果、监控、告警）。
sample.sql.txt 提供 SQL 工作台初始示例。

## 子目录
components/ 按职责分为 base、layout、business 和 shell 四类组件。
pages/ 按 PDA、PDT、PDQ、PDD、PDS 模块分目录存放路由页面，首版不启用 PDK。

[PROTOCOL]: Update this header on change, then check AGENTS.md
