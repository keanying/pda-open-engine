# src/pages/
> L3 | Parent: ../AGENTS.md

按路由分组分目录，文件名即路由标识，App.vue 按 pages/<分组小写>/<路由>.vue 加载。

## pda/ PDA 平台入口，8 页
home.vue 渲染 PDA 的工作台。
search.vue 在全局搜索结果中筛选资产类型和数据域，横幅说明收进提示图标，筛选面板贴底，结果为表格。
catalog.vue 用 SearchResults 表格展示 PDA 的数据资产。
assets.vue 用 SearchResults 表格展示 PDA 的我的资产。
tasks.vue 用 DataList 展示 PDA 的任务中心。
messages.vue 用 DataList 展示 PDA 的消息中心。
approvals.vue 用 Records 展示 PDA 的审批中心。
overview.vue 渲染 PDA 的平台运营。

## pdt/ PDT 标签中心，10 页
tags.vue 渲染 PDT 的标签目录：贴底的数据目录、Semi 风格标签列表和贴底分页。
domains.vue 用 DataList 展示 PDT 的数据领域。
sources.vue 用 DataList 展示 PDT 的数据源管理。
models.vue 用 DataList 展示 PDT 的模型管理。
definition.vue 用 DataList 展示 PDT 的标签定义。
calculation.vue 用 DataList 展示 PDT 的标签计算。
preview.vue 渲染 PDT 的标签预览。
lineage.vue 渲染 PDT 的资产血缘。
lifecycle.vue 渲染 PDT 的生命周期。
quality.vue 用 DataList 展示 PDT 的质量管理。

## pdq/ PDQ 即席分析，10 页
analysis.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的即席分析。
sql.vue 用 SideLayout 和 ResultDock 渲染 PDQ 的SQL工作台。
modelQuery.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的模型查询。
visual.vue 用 Conditions、SideLayout 和 ResultDock 展示 PDQ 的可视化查询，维度和指标以紧凑勾选标签排列，结果实时预览。
aggregate.vue 渲染 PDQ 的聚合分析。
results.vue 渲染 PDQ 的结果分析。
plans.vue 用 DataList 展示 PDQ 的查询方案。
history.vue 用 DataList 展示 PDQ 的历史与任务。
export.vue 用 Records 展示 PDQ 的数据导出。
reuse.vue 渲染 PDQ 的成果复用。

## pdd/ PDD 数据服务，11 页
api.vue 用 DataList 展示 PDD 的数据服务。
endpoints.vue 用 DataList 展示 PDD 的API目录。
request.vue 用 DataList 展示 PDD 的请求配置。
nested.vue 用 DataList 展示 PDD 的复杂参数。
response.vue 用 DataList 展示 PDD 的返回配置。
release.vue 渲染 PDD 的版本管理。
subscriptions.vue 用 DataList 展示 PDD 的订阅管理。
governance.vue 用 DataList 展示 PDD 的服务治理。
monitoring.vue 用 DataList 展示 PDD 的调用监控。
documentation.vue 渲染 PDD 的接口文档。
debug.vue 渲染 PDD 的接口调试。

## pds/ PDS 安全中心，15 页
review.vue 用 Records 展示 PDS 的安全中心。
auth.vue 用 DataList 展示 PDS 的统一认证。
users.vue 用 DataList 展示 PDS 的组织管理。
roles.vue 用 DataList 展示 PDS 的功能授权。
levels.vue 用 DataList 展示 PDS 的数据分级。
modelAccess.vue 用 DataList 展示 PDS 的模型权限。
fieldAccess.vue 用 DataList 展示 PDS 的字段权限。
rowAccess.vue 用 DataList 展示 PDS 的行级权限。
tagAccess.vue 用 DataList 展示 PDS 的标签权限。
apply.vue 渲染 PDS 的权限申请。
revoke.vue 用 Records 展示 PDS 的权限回收。
masking.vue 用 DataList 展示 PDS 的字段脱敏。
credentials.vue 用 DataList 展示 PDS 的应用认证。
audit.vue 用 DataList 展示 PDS 的访问审计。
alerts.vue 用 DataList 展示 PDS 的安全告警。

[PROTOCOL]: Update this header on change, then check AGENTS.md
