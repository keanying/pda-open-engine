# src/pages/pdq/
> L2 | Parent: ../AGENTS.md

query.vue 功能授权控制运行和转为 API。按查询快照申请导出。左侧 QueryTree 展示三级文件夹。QueryEditor 复用数据开发的快捷键，保留 SQL 补全和格式化。直接在文件头填写注释。首行行号旁的箭头控制折叠。停笔、按 Ctrl+S 或切换前写入文件。保存失败时允许重试或还原。多语句文件按主光标运行当前语句。运行时 ResultDock 展示实际进度和日志。停止需等服务端确认。成功后显示 QueryResults。操作图标提示复制范围。「AI小数」打开「AI小数协助」面板。QueryAssistant 直接编辑光标所在语句。编辑和撤销都清除旧结果。收起保留对话，新对话与切换文件重置上下文。转 API 和导出使用 SQL 正文。收起后保留「即席目录」名称与图标。
history.vue 按关键词和状态筛选执行记录。按原查询读取快照。快照失效不重跑 SQL。通过 fileView 预览 SQL 正文，支持展开原注释。详情复用日志和查询结果的复制提示。切换记录后从行首查看日志。另开查询时复用正文并生成新文件头。
export.vue 按快照列序号发起导出。共用 RequestTable 查询、撤回和下载本人申请。

[PROTOCOL]: Update this header on change, then check AGENTS.md
