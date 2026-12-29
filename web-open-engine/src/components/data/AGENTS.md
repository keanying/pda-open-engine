# data/
> L2 | Parent: ../AGENTS.md

DataList.vue 用 localOnly 标记演示列表。按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
TaskList.vue 任务列表 + 右侧 TaskLog，任务中心、标签定义里的标签计算页签、历史与任务共用。
TaskLog.vue 每条日志单行显示时间、级别和正文。长行在内容区横向滚动，标题与复制按钮保持原位。CopyButton 按点击时的日志内容复制。新增日志时自动滚动。embedded 模式隐藏独立窗口控件。PDG RunBar 传入本次服务端运行日志。
Conditions.vue 共享模型、标签和可视化查询的条件组。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。

[PROTOCOL]: Update this header on change, then check AGENTS.md
