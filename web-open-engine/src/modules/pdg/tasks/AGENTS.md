# tasks/
> L2 | Parent: ../AGENTS.md

tasks.js 为 SQL、Python 和 Shell 生成带文件头和注释示例的模板。区分空正文和未填全的程序包。映射任务类型与 SQL 引擎到图标。新建 Flink 固定实时。校验 JAR。
taskPolicy.js 解析新建任务配置，计算可用选项和变更。PDS 与 PDG 共用。
TaskIcon.vue 通过 entryIcon 选择同源 SVG 符号。新建入口用 workflow 显式指定工作流。
task-icons.svg 汇集工作流与任务图标。Presto 和 StarRocks 使用 icon_data_ops.zip 的原始路径和颜色。
TaskEditor.vue 在代码、元数据和调度依赖间切换。只读时忽略编辑回调。
CodeEditor.vue 按锁切换任务编辑和只读，供 TaskMeta 预览建表语句。同步原文并显示快捷键。长行可横向滚动。格式化只提交正文，保留解释器声明和文件头。
codeView.js 用共享 editorSetup 创建 CodeMirror 实例。按任务类型加载语言，按 SQL 引擎选择方言。
formatter.js 在 Worker 内按语言调用 SQL、Python 或 Shell 格式化器。
JarEditor.vue 按锁编辑程序包地址、入口类和参数。上传到开发端。失锁后丢弃上传回写。下载时按当前环境核对任务引用。
StreamDialog.vue 展示当前环境的 Oceanus 绑定和回执。按运维权限控制校验、查态与启停。
TaskMeta.vue 展示 DDL、字段血缘和质量规则。按层展示子工作流及上下游节点。支持跨任务定位。
lineage.js 从案例表查找规则。逐层计算任务和所在子工作流的直接依赖。
Parameters.vue 在开发页右侧 Dock 编辑任务和工作流参数。只读时禁用输入与参数回写。DatePicker 选择固定时间到秒。保留相对时间、预览和错误提示。
parameters.js 校验各行名称和时间参数。转换输入类型和环境变量。
timeParams.js 为参数校验和预览解析固定时间、T 偏移和业务日表达式。固定值不做时区换算。

[PROTOCOL]: Update this header on change, then check AGENTS.md
