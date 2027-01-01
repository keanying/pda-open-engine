# editor/
> L2 | Parent: ../AGENTS.md

sql_api.go 为 PDQ、PDD 和 PDT 提供词表与排版。限制请求体大小。不执行或记录 SQL。
sql_catalog.go 定义关键词、函数签名和说明。与格式化器共用词表。
sql_tokens.go 区分标识符、字面量、注释、参数和运算符。
sql_format.go 按查询层级排版子句、字段与关联条件。

[PROTOCOL]: Update this header on change, then check AGENTS.md
