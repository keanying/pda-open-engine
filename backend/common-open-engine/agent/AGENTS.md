# agent/
> L2 | Parent: ../AGENTS.md

config.go 解析各环境模型、地址、密钥引用和工具协议。仅回环地址允许 HTTP 或 local。
engine.go 按环境注入 Eino。草稿与检索共用并发额度。草稿拒收工具调用及不完整的回答。
tools.go 提供 Explore、五种只读工具与 Hit 摘要。按 ID 关联请求与结果，限制批次、轮数、时长与字节。
tool_protocol.go 读取原生 tool_calls 或回环 JSON Schema。拒绝未声明键、重名键和混合文本。
analysis.go 先限制历史提问条数和长度。发送授权名称与编码。用最近两问和已复核的上轮选择续接需求，解码来源、分组和筛选。调用方须复核每个选择。
sql.go 用授权目录与选定语句构建只读提示。PDT 分行标明表名和字段。追问保留未改的聚合、分组和条件。PDQ 区分明细与汇总筛选。

[PROTOCOL]: Update this header on change, then check AGENTS.md
