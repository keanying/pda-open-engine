# src/pages/pdq/
> L2 | Parent: ../AGENTS.md

query.vue 按授权提供转为 API 和申请导出。左侧 QueryTree 展示三级文件夹。QueryEditor 复用数据开发的快捷键，保留 SQL 补全和格式化。直接在文件头填写注释。首行行号旁的箭头控制折叠。停笔、按 Ctrl+S 或切换前写入文件。保存失败时允许重试或还原。多语句文件按主光标运行当前语句。运行时 ResultDock 展示实际进度和日志。停止需等服务端确认。成功后显示 QueryResults。操作图标提示复制范围。「AI小数」打开「AI小数协助」面板。QueryAssistant 直接编辑光标所在语句。编辑和撤销都清除旧结果。收起保留对话，新对话与切换文件重置上下文。转 API 和导出使用 SQL 正文。
history.vue 按关键词和状态筛选执行记录。按原查询读取快照。快照失效不重跑 SQL。通过 fileView 预览 SQL 正文，支持展开原注释。详情复用日志和查询结果的复制提示。切换记录后从行首查看日志。另开查询时复用正文并生成新文件头。
export.vue 所有 PDQ 账号可查看自己的申请记录。按导出权限显示申请表。Records 展示导出申请（点名称看审批流程）；「新建导出申请」展开申请表，从即席查询过来时以结果列为输出字段；脱敏字段可选明文。下载样例时复核授权和七日有效期，侧栏 ApprovalRule。

[PROTOCOL]: Update this header on change, then check AGENTS.md
