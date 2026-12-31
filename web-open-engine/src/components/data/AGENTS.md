# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 使用当前登录人。用 localOnly 标记仅本机列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 将选中记录的实际日志传给 TaskLog。
TaskLog.vue 滚动展示本次传入的真实日志。无记录时展示空状态。支持复制及嵌入标签页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

MetricWorkbench.vue 统一弹窗和目录刷新。转 API 保留查询现场。关闭后销毁结果、一次性密钥和草稿。
MetricDefinition.vue 编辑聚合与公式，标出下游影响和待复核单位。核对嵌套依赖，按共同维度或层级预览草稿。
MetricPlanner.vue 组装查询、任务与服务。就地刷新目录，显示引用差异。按已执行的口径翻页或转 API。
MetricSelection.vue 选择层级、分组和筛选。提示共同层级、依赖版本、缺行补零和映射路径。
MetricRows.vue 展示分页数据和批次状态。预览与查询复用下钻、祖先路径及上卷。
MetricRegistry.vue 展示目录批次和行范围差异，维护版本、订阅与密钥。仅已订阅的开发人员可预览。
MetricHistory.vue 审计层级、指标和服务。预览与正式调用分别检索。监控仅展示正式调用。
metricPlan.js 查找上下游依赖，比较实际引用。按字节数校验多值条件。统一查询、任务与服务的分组和状态提示。
MetricOntology.vue 展示可见来源与层级引用。确认直连或对照表，编辑与停用映射。
ontology.js 根据字段与维度名推荐候选项。校验绑定，筛出覆盖全部指标的概念。
MetricHierarchy.vue 确认概念连线及来源。检查归属后定位问题边。编辑时清除旧报告，保存时独立确认。
HierarchyCanvas.vue 在画布上连线、定位节点或问题边。存储布局时区分账号、环境、方向和层级版本。
hierarchyCanvas.css 定义节点、端口和连线。区分待配置与需复核。适配窄屏和折返布局。
hierarchy.js 校验单链，解释归属检查，推荐字段。生成节点、端口和曲线，按从细到粗提交。
HierarchySelect.vue 预览、查询和发布共用的起始层级选择。任务及发布还可限定最细粒度。
hierarchyQuery.js 求共同粒度与祖先范围。按完整路径去重。生成示例和预览共用的多值参数与批次请求。
MetricCallExample.vue 同步请求示例和登录预览。按返回路径钻取。翻页与切层沿用响应批次，重读时保留路径。
[PROTOCOL]: Update this header on change, then check AGENTS.md
