# query/
> L2 | Parent: ../AGENTS.md

ProjectQuery.vue 通过 PDQ 运行只读查询，提供日志、分页、停止与独立历史。导入表可显式选择数仓字段模拟。
QueryNav.vue 展示文件夹和数据表。分别打开查询改名、移动弹窗。支持插入字段与创建预览查询。
queryFiles.js 按环境、账号和工作区恢复查询草稿、历史和标签。接收已校验的改名与移动结果。显式保存检查查询版本。
queryData.js 展开业务日期和参数。按工作区列定义生成样例数据。

[PROTOCOL]: Update this header on change, then check AGENTS.md
