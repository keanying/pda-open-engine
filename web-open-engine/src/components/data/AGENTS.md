# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 使用当前登录人。用 localOnly 标记仅本机列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 将选中记录的实际日志传给 TaskLog。
TaskLog.vue 滚动展示本次传入的真实日志。无记录时展示空状态。支持复制及嵌入标签页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

MetricWorkbench.vue 从模型或指标入口打开业务本体。切换视图时隔离结果与密钥。
MetricDefinition.vue 登记聚合单位和组合公式。按已确认的概念版本预览。
MetricPlanner.vue 组装查询、任务与服务，标出本体版本变化。禁止隐式回退到同名字段。
MetricSelection.vue 选择分组和筛选。按需展开公式、聚合条件和本次实际使用的映射路径。
MetricRows.vue 按请求列顺序展示结果、指标单位、批次与分页。
MetricRegistry.vue 标记失效任务与服务。维护版本、批次、订阅及一次性密钥。
MetricHistory.vue 按账号和操作检索指标、概念变更及服务调用记录。
metricPlan.js 按依赖顺序收集口径，筛出共同维度和本次使用的来源。构造带版本的查询。
MetricOntology.vue 展示可见来源与任务引用。确认直连或对照表，编辑与停用映射。
ontology.js 根据字段与维度名推荐候选项。校验绑定，筛出覆盖全部指标的概念。
[PROTOCOL]: Update this header on change, then check AGENTS.md
