# src/pages/
> L3 | Parent: ../AGENTS.md

按路由分组分目录，文件名即路由标识，App.vue 按 pages/<分组小写>/<路由>.vue 加载。

## pda/ PDA 平台入口，7 页
home.vue 用登录账号渲染 PDA 工作台。数据开发卡片直达 PDG 工作区。
catalog.vue 数据资产按全部、数据模型、数据标签切换。业务域和多级数据域筛选点击展开，鼠标移出收起。VanishingInput 和顶栏搜索都在此显示结果。
assets.vue 切换我创建的、我负责的、已获权和已收藏。窄屏将归属页签分为两列。复用 SearchResults。按数据模型、数据标签、API 或关键词筛选。
tasks.vue 用 TaskList 展示 PDA 的任务中心，点击任务在右侧看执行日志。
messages.vue 消息中心：点击消息弹窗看正文并标为已读，按消息类型给出操作。
approvals.vue 展示 PDA 审批中心。PDG 上线审批入口跳转到真实上线单。
overview.vue 渲染 PDA 的平台运营。

## pdg/ PDG 数据开发，4 页
pdg/AGENTS.md 索引数据开发、数据查询、数据基线、数据运维及 studio/ 共享能力。

## pdt/ PDT 标签中心，6 页
domains.vue 数据领域由左侧 DomainTree 管理五级目录。右侧切换数据模型和数据标签，业务域汇总下级资产，数据域展示直属资产。模型可配置表名匹配和归入，标签可新建和编辑，两类资产均可移动。
sources.vue 按数据源汇总引用数。新增或点击数据源后打开 SourceExplorer。查看模型或标签详情时暂停浏览。关闭详情后恢复原先的选择和页签。
models.vue 模型管理：只有物理表模型，即数据源采集到的全部表；同步时按表名匹配预划分为「待确认」，可逐个 / 全部确认或「划分域」改选；同步时表被删标「来源已删除」可归档，字段删改标「来源已变更」可确认变更；按数据域 / 待确认 / 未划分 / 来源异常 / 已归档筛选，点击模型打开 ModelDetail；无发布状态，不提供手工新建。
tags.vue 标签目录：无页头；左侧可收起的数据目录面板（SideLayout + CatalogTree：业务域分组 → 数据域 → 模型，可搜索），点数据域展开并选中第一个模型，右侧用 ModelView 阅览数据（列头悬停看字段说明），可新建标签。 窄屏将操作放在模型信息下方。
definition.vue 叹号展开新建说明。标签定义：DataList 列表，来源异常的标签标「暂停计算」，点击标签打开 TagDetail；提交审核、发布、停用在这里完成（原生命周期）。
calculation.vue 用 TaskList 展示 PDT 的标签计算，点击任务看执行日志。
标签预览、质量管理、生命周期、资产血缘不再单设页面：血缘在 ModelView 和 TagDetail 中查看。

## pdq/ PDQ 即席分析，3 页（旧查询页由 routes.js 的 aliases 跳到即席查询）
queryRun.js 调用 queryExecution 执行即席查询。合并执行历史，记录 SQL 和状态，不保存行集。
query.vue 左侧 QueryTree 展示三级文件夹。QueryEditor 复用数据开发的快捷键，保留 SQL 补全和格式化。直接在文件头填写注释。首行行号旁的箭头控制折叠。停笔、按 Ctrl+S 或切换前写入文件。保存失败时允许重试或还原。多语句文件按主光标运行当前语句。运行时 ResultDock 展示实际进度和日志。停止需等服务端确认。成功后显示 QueryResults。操作图标提示复制范围。「AI小数」打开「AI小数协助」面板。QueryAssistant 直接编辑光标所在语句。编辑和撤销都清除旧结果。收起保留对话，新对话与切换文件重置上下文。转 API 和导出使用 SQL 正文。
history.vue 按关键词和状态筛选执行记录。按原查询读取快照。快照失效不重跑 SQL。通过 fileView 预览 SQL 正文，支持展开原注释。详情复用日志和查询结果的复制提示。切换记录后从行首查看日志。另开查询时复用正文并生成新文件头。
export.vue 导出记录：Records 展示导出申请（点名称看审批流程）；「新建导出申请」展开申请表，从即席查询过来时以结果列为输出字段；脱敏字段可选明文（须已有明文权限），侧栏 ApprovalRule。

## pdd/ PDD 数据服务，5 页
新建 / 编辑 API 在 API 目录的 ApiEditor 弹窗完成，原六步流程页（source、request、api、nested、response、debug、release）已删除，旧链接经 aliases 跳到 endpoints。
endpoints.vue API 目录（PDD 服务目录唯一入口）：左侧多级目录树（最多三级，新建 / 子目录 / 删除 / 折叠）；右侧按目录筛选的 API 列表；「新建 API」「配置」打开 ApiEditor，「调试」打开 ApiDebug，页头「API Key」打开 ApiKeyDialog；点名称看 ApiDetail；其他页面经 startFlow 带来的意图在这里打开弹窗。
subscriptions.vue 订阅管理：「已上线 API | 我的订阅」，按 API ID / 名称查询，订阅 / 取消订阅、调试、详情；页头提供全局 API Key 入口。调用说明与弹窗共用 API_KEY_HINT。CopyButton 复制 API ID。
governance.vue 用 DataList 展示 PDD 的服务治理。
monitoring.vue 用 DataList 展示 PDD 的调用监控。
documentation.vue 高亮 POST 请求体和标准响应。按 API 规格展示关联条件、各层请求参数、curl、标准输出和错误码。CopyButton 复制 curl。curl 和 OpenAPI 共用 API_KEY_HEADER。OpenAPI 下载保留数组类型、子字段和必填列表，支持打开调试。

## pds/ PDS 安全中心，15 页
review.vue 用 Records 展示 PDS 的安全中心。
auth.vue 读取当前登录来源、角色与会话。允许撤销本账号的其他会话。
users.vue 用 DataList 展示 PDS 的组织管理。
roles.vue 用 DataList 展示 PDS 的功能授权。
levels.vue 用 DataList 展示 PDS 的数据分级。
modelAccess.vue 用 DataList 展示 PDS 的模型权限。
fieldAccess.vue 用 DataList 展示 PDS 的字段权限，脱敏字段标出能否申请明文。
rowAccess.vue 用 DataList 展示 PDS 的行级权限。
tagAccess.vue 用 DataList 展示 PDS 的标签权限。
apply.vue 渲染 PDS 的权限申请；勾选明文时选字段（F4 不可选）并限期 7 / 30 日，侧栏 ApprovalRule 显示审批链。
revoke.vue 用 Records 展示 PDS 的权限回收。
masking.vue 用 DataList 展示 PDS 的字段脱敏，等级列标出能否申请明文。
credentials.vue 用 DataList 展示 PDS 的应用认证。
audit.vue 用 DataList 展示 PDS 的访问审计。
alerts.vue 用 DataList 展示 PDS 的安全告警。

[PROTOCOL]: Update this header on change, then check AGENTS.md
