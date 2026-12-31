# pdq/
> L2 | Parent: ../AGENTS.md

QueryAssistant.vue 匹配已授权的模型后向本地 assist 提交需求与当前语句。用 QueryEditor 直接更新和撤销，通知父页清除旧结果。切换文件隔离对话。
QueryEditor.vue 在即席查询中同步完整文件。向运行和 AI小数提供正文偏移。格式化前后检查原文。
QueryResults.vue 为即席查询和历史详情按需读取实际的结果快照。忽略过时回包，限制复制范围。复制字段名、列值、单元格和整行的图标共用 v-tip.top。copyPage 复制本页和表头。
QueryTree.vue 支持在根目录或子目录新建查询。文件夹最多三级。提供右键操作和行内更名。
querySQL.js 把词法区间映射为编辑器高亮。按 PDQ 词表补全关键字和函数。
queryRun.js 调用 queryExecution 执行即席查询。合并执行历史，记录 SQL 和状态，不保存行集。

[PROTOCOL]: Update this header on change, then check AGENTS.md
