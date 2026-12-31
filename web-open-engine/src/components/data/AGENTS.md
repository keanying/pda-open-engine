# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 使用当前登录人。用 localOnly 标记仅本机列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 将选中记录的实际日志传给 TaskLog。
TaskLog.vue 滚动展示本次传入的真实日志。无记录时展示空状态。支持复制及嵌入标签页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

MetricWorkbench.vue 从模型或指标入口打开业务本体和关系画布。切换视图时隔离结果与密钥。
MetricDefinition.vue 登记聚合单位和组合公式。按已确认的概念版本预览。
MetricPlanner.vue 组装查询、任务与服务。校验层级及本体版本。切换结果层级并保留批次。转 API 固定下钻范围。
MetricSelection.vue 选择层级、分组和筛选。展开当前指标依赖、聚合条件与映射路径。
MetricRows.vue 展示分页数据和单位。按结果行下钻，按祖先路径上卷。
MetricRegistry.vue 标记失效任务与接口。维护版本、批次、订阅和密钥。将可用层级交给调用示例。
MetricHistory.vue 按账号和操作检索指标、概念、关系层级及服务调用记录。
metricPlan.js 收集指标依赖与共同维度。构造带概念和层级版本的查询，回填任务与 API。
MetricOntology.vue 展示可见来源与层级引用。确认直连或对照表，编辑与停用映射。
ontology.js 根据字段与维度名推荐候选项。校验绑定，筛出覆盖全部指标的概念。
MetricHierarchy.vue 选择概念、确认连线对照和版本。新增、编辑和停用关系层级。
HierarchyCanvas.vue 在画布上拖动、连线、定位及选中上级。每个账号与环境单独保留布局。
hierarchyCanvas.css 定义节点、端口、连线和状态，适配窄屏与折返布局。
hierarchy.js 校验单链，推荐对照字段。生成节点排布、端口和曲线。提交时按从细到粗排列。
HierarchySelect.vue 选择关系、起始层级和最细开放层级。提示不兼容指标和失效版本。
hierarchyQuery.js 求共同粒度、可用分组和路径。保留翻页批次和发布范围，校验示例中的上级编码。
MetricCallExample.vue 从服务版本读取可用上级，填写路径并切换层级，展示 cURL 和高亮的 JSON 请求体。
[PROTOCOL]: Update this header on change, then check AGENTS.md
