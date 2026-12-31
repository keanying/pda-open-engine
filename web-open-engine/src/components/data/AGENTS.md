# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 使用当前登录人。用 localOnly 标记仅本机列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 将选中记录的实际日志传给 TaskLog。
TaskLog.vue 滚动展示本次传入的真实日志。无记录时展示空状态。支持复制及嵌入标签页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

MetricWorkbench.vue 从当前模块打开指标弹窗。切换视图时隔离结果与密钥。
MetricDefinition.vue 在已授权标签上登记聚合和公式。按共同维度预览。
MetricPlanner.vue 组装查询，保存计算任务或发布服务。支持从结果转为接口。
MetricSelection.vue 选择指标、分组与过滤。保留冲突项以便修正。
MetricRows.vue 按请求列顺序展示结果、批次与分页。
MetricRegistry.vue 列出任务和服务。管理版本、刷新、订阅及一次性密钥。
MetricHistory.vue 按账号与操作检索指标审计或调用记录。
metricPlan.js 展开依赖、查找共同维度并构造带版本的查询。
[PROTOCOL]: Update this header on change, then check AGENTS.md
