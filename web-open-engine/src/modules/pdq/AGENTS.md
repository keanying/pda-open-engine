# pdq/
> L2 | Parent: ../AGENTS.md

ModelQuery.vue 在模型选项中标识已分享的条目。选择可读字段、固定条件和排序。与 SQL 文件共享结果区。
modelQuery.js 生成受限 SELECT。模型选列与 SQL 转换共用一个计划。授权目录提供编辑提示。
QueryAssistant.vue 展示当前文件。提问示例优先用指定范围或当前 SQL 引用的授权表，不自动附带 SQL。把待问指标传给 SqlAssistant。在 StarRocks 下连续提问，确认后转交 SQL 或查询计划。离线模式保留授权订单规则。每个文件独立，更新或撤销后清除旧结果。
QueryEditor.vue 同步完整文件。补全当前环境的可读模型和字段。向运行和 AI小数提供正文偏移。格式化前后检查原文。
QueryResults.vue 为即席查询和历史详情按需读取实际的结果快照。忽略过时回包，限制复制范围。复制字段名、列值、单元格和整行的图标共用 v-tip.top。copyPage 复制本页和表头。
QueryTree.vue 在原位置标记已分享的文件。支持在根目录或子目录新建查询。文件夹最多三级。提供右键操作和行内更名。
querySQL.js 把词法区间映射为编辑器高亮。按 PDQ 词表补全关键字和函数。
queryRun.js 调用 queryExecution 执行即席查询。合并执行历史，记录引擎、SQL 和状态，不保存行集。

[PROTOCOL]: Update this header on change, then check AGENTS.md
