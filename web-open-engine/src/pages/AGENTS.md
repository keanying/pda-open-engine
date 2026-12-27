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

## pdq/ PDQ 即席分析，10 页
analysis.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的即席分析。
sql.vue 用 SideLayout 和 ResultDock 渲染 PDQ 的SQL工作台。
modelQuery.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的模型查询。
visual.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的可视化查询，维度和指标以紧凑勾选标签排列，结果实时预览。
aggregate.vue 渲染 PDQ 的聚合分析。
results.vue 渲染 PDQ 的结果分析。
plans.vue 用 DataList 展示 PDQ 的查询方案。
history.vue 用 TaskList 展示 PDQ 的历史与任务，点击查询看执行日志。
export.vue 用 Records 展示 PDQ 的数据导出；脱敏字段可选明文（须已有明文权限），侧栏 ApprovalRule 显示导出审批链。
reuse.vue 渲染 PDQ 的成果复用：转为 API 草稿或提交为标签草稿（模型只来自数据源采集）。

## pdd/ PDD 数据服务，12 页
创建 API 的六个步骤不进侧栏，由 ApiSteps 串成一个流程：source → request → api（含 nested）→ response → debug → release。
新建时逐步推进、已到达步骤可回溯修改；从 API 目录编辑已有 API 时可自由跳转任意步骤。
endpoints.vue API 目录（PDD 服务目录唯一入口）：左侧多级目录树：标题「+」新建目录，目录悬停「+」新建子目录（最多三级）、删除，可折叠，按目录（含子目录）筛选；「新建 API」带当前目录进入流程；点击接口名称打开 ApiDetail 查看请求参数与返回字段。
source.vue 流程第 1 步：选择数据来源（只在这里选）、填写接口名称和所属目录，显示引用资产（编辑时来源只读）。API 流程各页不显示顶部「来源资产」条。
request.vue 流程第 2 步：请求方法、接口路径、服务范围、示例和请求头。
api.vue 流程第 3 步「参数编排 · 基础参数」。
nested.vue 流程第 3 步「参数编排 · 复杂参数」。
response.vue 流程第 4 步：返回配置。
release.vue 流程第 6 步：版本对比、发布、回滚和下线。
subscriptions.vue 用 DataList 展示 PDD 的订阅管理。
governance.vue 用 DataList 展示 PDD 的服务治理。
monitoring.vue 用 DataList 展示 PDD 的调用监控。
documentation.vue 渲染 PDD 的接口文档。
debug.vue 流程第 5 步：接口调试。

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
