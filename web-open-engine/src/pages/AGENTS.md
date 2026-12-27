# src/pages/
> L3 | Parent: ../AGENTS.md

按路由分组分目录，文件名即路由标识，App.vue 按 pages/<分组小写>/<路由>.vue 加载。

## pda/ PDA 平台入口，7 页
home.vue 渲染 PDA 的工作台。
catalog.vue 数据资产：分类页签（全部 | 数据模型 | 数据指标（标签）），Dropdown 按业务域 / 数据域（多级）筛选，VanishingInput 搜索；「全部」同时返回模型和指标；顶栏全局搜索也落到这里。
assets.vue 我的资产：归属页签（我创建的 / 我负责的 / 已获权 / 已收藏）、Dropdown 选类型、VanishingInput 搜索，排布与数据资产一致。
tasks.vue 用 TaskList 展示 PDA 的任务中心，点击任务在右侧看执行日志。
messages.vue 消息中心：点击消息弹窗看正文并标为已读，按消息类型给出操作。
approvals.vue 用 Records 展示 PDA 的审批中心，点击申请看审批流程节点。
overview.vue 渲染 PDA 的平台运营。

## pdt/ PDT 标签中心，6 页
domains.vue 数据领域：DomainTree 两级树（新建业务域、在业务域下新建数据域、删除），右侧列出业务域的数据域或数据域内的模型和标签；数据域可编辑表名匹配、确认按匹配建议进来的模型，可把未划分模型归入数据域。
sources.vue 数据源管理：引用数按实际引用计算，点击数据源打开抽屉看已采集的表（已删除的表标出）和被引用清单。
models.vue 模型管理：只有物理表模型，即数据源采集到的全部表；同步时按表名匹配预划分为「待确认」，可逐个 / 全部确认或「划分域」改选；同步时表被删标「来源已删除」可归档，字段删改标「来源已变更」可确认变更；按数据域 / 待确认 / 未划分 / 来源异常 / 已归档筛选，点击模型打开 ModelDetail；无发布状态，不提供手工新建。
tags.vue 标签目录：无页头；左侧可收起的数据目录面板（SideLayout + CatalogTree：业务域分组 → 数据域 → 模型，可搜索），点数据域展开并选中第一个模型，右侧用 ModelView 阅览数据（列头悬停看字段说明），可新建标签。
definition.vue 标签定义：DataList 列表，来源异常的标签标「暂停计算」，点击标签打开 TagDetail；提交审核、发布、停用在这里完成（原生命周期）。
calculation.vue 用 TaskList 展示 PDT 的标签计算，点击任务看执行日志。
标签预览、质量管理、生命周期、资产血缘不再单设页面：血缘在 ModelView 和 TagDetail 中查看。

## pdq/ PDQ 即席分析，3 页（旧查询页由 routes.js 的 aliases 跳到即席查询）
query.vue 即席查询：QueryTree 文件夹导航（最多 3 层）、SqlEditor 着色编辑器（高度随结果窗口变化）、AI 辅助查询面板（需求 → SQL，不清楚时追问，可连续修改）；运行后 ResultDock 左边结果、右边查询日志，并写入查询历史；结果可申请导出。
history.vue 查询历史：执行记录列表，点一条看 SQL、查询日志和结果，可回到即席查询继续编辑。
export.vue 导出记录：Records 展示导出申请（点名称看审批流程）；「新建导出申请」展开申请表，从即席查询过来时以结果列为输出字段；脱敏字段可选明文（须已有明文权限），侧栏 ApprovalRule。

## pdd/ PDD 数据服务，5 页
新建 / 编辑 API 在 API 目录的 ApiEditor 弹窗完成，原六步流程页（source、request、api、nested、response、debug、release）已删除，旧链接经 aliases 跳到 endpoints。
endpoints.vue API 目录（PDD 服务目录唯一入口）：左侧多级目录树（最多三级，新建 / 子目录 / 删除 / 折叠）；右侧按目录筛选的 API 列表；「新建 API」「配置」打开 ApiEditor，「调试」打开 ApiDebug，页头「API Key」打开 ApiKeyDialog；点名称看 ApiDetail；其他页面经 startFlow 带来的意图在这里打开弹窗。
subscriptions.vue 订阅管理：「已上线 API | 我的订阅」，按 API ID / 名称查询，订阅 / 取消订阅、调试、详情；页头管理全局 API Key。
governance.vue 用 DataList 展示 PDD 的服务治理。
monitoring.vue 用 DataList 展示 PDD 的调用监控。
documentation.vue 接口文档：按 API 规格生成概述、调用方式、请求参数、curl 示例、标准输出、错误码，下载 OpenAPI，打开调试。

## pds/ PDS 安全中心，15 页
review.vue 用 Records 展示 PDS 的安全中心。
auth.vue 用 DataList 展示 PDS 的统一认证。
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
