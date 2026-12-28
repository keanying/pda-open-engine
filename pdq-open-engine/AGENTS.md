# pdq-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 通过 Service.Register 注册 SQL 编辑辅助接口。
sql_api.go 收发 JSON。限制请求体大小。不执行或记录 SQL。
sql_catalog.go 定义关键词、函数签名和说明。与格式化器共用词表。
sql_tokens.go 区分标识符、字面量、注释、参数和运算符。
sql_format.go 按查询层级排版子句、字段与关联条件。
sql_test.go 验证词表、接口约束和重复格式化的稳定性。
cmd/ 提供独立启动入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
