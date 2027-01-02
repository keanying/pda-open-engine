# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 按 API ID 搜索，按完整行筛选目录。外部 items 由父页提供行与完整操作。使用当前登录人。用 localOnly 标记仅本机列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 将选中记录的实际日志传给 TaskLog。
TaskLog.vue 滚动展示本次传入的真实日志。无记录时展示空状态。支持复制及嵌入标签页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

SqlAssistant.vue 共用 PDT 草稿确认与 PDQ 问数。按文件显示历史、计算步骤、检索依据和血缘。PDT 用 awaitingDraft 阻止试算旧语句。本机追问默认勾选刚采用的 SQL。改写和撤销均取消勾选。
ToolFindings.vue 只显示本轮授权检索摘要。目录可按编码查血缘。生成草稿时折叠依据。
queryChat.js 只保存文件内已完成的问答和查询参数。按条数和字节截断。按对话提取最近两问和上轮方案。正文一致时才复用已写入的模型草稿。 纯检索只保留问题和标志。
MetricWorkbench.vue 共用弹窗标题、返回和关闭。PDQ 转发布时保留查询。关闭后销毁表单、结果与密钥。
MetricLineage.vue 逐层查看授权模型、来源列、上下游和发布引用。回退保留筛选。向 PDQ 传递问数目标。
metricLineage.js 将同一份授权定义转换为公式、空值说明、示例 SQL 和问数摘要。核对待问指标版本。构建连续追问上下文。
MetricDefinition.vue 编辑聚合、SQL 和公式。转换失败保留原稿。待采用时阻止用旧 SQL 试算或登记。采用后重新试算。核对业务口径、条件和样例。修改定义后清除旧结果。提示下游影响和单位冲突。
MetricPlanner.vue 配置查询、任务和服务。标识已分享的计算任务。分开展示条件与结果。保留已执行口径和共同时间列名。按开发权限开放转 API，沿用实时查询或计算任务。
MetricSelection.vue 普通 API 可只选分组。配置分组与筛选。显示共同时间粒度。按需查看公式依赖和映射路径。
MetricRows.vue 展示试算、查询和批次结果。保留分页、提示和上卷。将逐行钻取交给 MetricResultTable。
MetricRegistry.vue 与普通接口共享凭据状态。任务与指标 API 共用可筛选分页目录。返回时保留位置。订阅回执显示目标账号和版本。单独处理编辑和密钥更换。
MetricHistory.vue 识别普通 API 操作。PDS 查看指标审计。PDD 监控仅查正式调用。追踪号按列宽截断，悬停与复制均保留原文。
metricPlan.js 在单表 SQL 和模型聚合间保留别名与常量。解析引用和共同维度，校验多值条件。统一业务列名、时间粒度、精确金额与批次提示。
MetricOntology.vue 按类型和关键词查找本体。单独查看来源与引用。编辑直连、对照表和时间来源粒度。
ontology.js 推荐映射并核对来源。限定选中指标共同支持的时间粒度。旧版映射保留原值。
MetricHierarchy.vue 在画布上确认连线。检查归属后定位问题边。收起引用明细，保留变更影响和停用确认。
HierarchyCanvas.vue 在画布上连线、定位节点或问题边。存储布局时区分账号、环境、方向和层级版本。
hierarchyCanvas.css 定义节点、端口和连线。区分待配置与需复核。适配窄屏和折返布局。
hierarchy.js 校验单链，解释归属检查，推荐字段。生成节点、端口和曲线，按从细到粗提交。
HierarchySelect.vue 选择起始层级。限制最细下钻范围。按名称指出不兼容指标和版本变化。
hierarchyQuery.js 求共同粒度与祖先范围。按完整路径去重。生成示例和预览共用的多值参数与批次请求。
MetricCallExample.vue 单项请求区。切换层级和多值条件，沿用响应批次。授权的订阅者通过登录会话预览。
CodeSample.vue 在请求、响应和命令行示例中只展示当前一项。CodeBlock 高亮 JSON，CopyButton 复制原文。
MetricPicker.vue 搜索指标，标记已分享条目并显示选择数。仅看已选时仍保留其余选项。查询、发布与计算共用。
MetricResultTable.vue PDT、PDQ、PDD 共用结果表。按调用方列序展示精确金额和单位。下钻时传完整路径。
MetricRegistryInfo.vue 展示任务或接口的版本、范围、引用和批次。区分登录账号的状态和目标账号的授权。把编辑、授权、刷新和停用交给目录。
MetricCallOutput.vue 以表格显示原始金额。切换请求示例和响应原文，复制当前内容。通知请求区钻取、翻页和重读。
[PROTOCOL]: Update this header on change, then check AGENTS.md
