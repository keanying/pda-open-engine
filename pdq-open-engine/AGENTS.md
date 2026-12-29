# pdq-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 注册 SQL 编辑接口和独立查询实例。启动时校验本模块执行配置。
sample.json 为资产目录与本地 SQL 提供同一份脱敏行和表定义。
local.go 为每次查询建立只读内存库，按固定数据表、函数和资源上限执行。
queries.go 解析参数并记录实例和耗时。按会话保存终态、取消与快照。失败历史不重新执行。
query_api.go 以平台身份和查询会话隔离提交、取消及分页。仅在服务端消费 DLC 任务 ID。
queries_test.go 验证本地 SQL、参数绑定、取消、快照、隔离、截断与分页。
sql_api.go 收发 JSON。限制请求体大小。不执行或记录 SQL。
sql_catalog.go 定义关键词、函数签名和说明。与格式化器共用词表。
sql_tokens.go 区分标识符、字面量、注释、参数和运算符。
sql_format.go 按查询层级排版子句、字段与关联条件。
sql_test.go 验证词表、接口约束和重复格式化的稳定性。
cmd/ 提供独立启动入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
