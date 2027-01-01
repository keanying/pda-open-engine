# agent/
> L2 | Parent: ../AGENTS.md

config.go 解析环境模型、地址和密钥引用。仅回环地址允许 HTTP。
engine.go 将 Eino 模型按环境注入请求上下文。Suggest 限制并发与时长，拒绝被截断的响应。调用方必须校验草稿。
analysis.go 先限制历史提问条数和长度。发送授权名称与编码。用最近两问和已复核的上轮选择续接需求，解码来源、分组和筛选。调用方须复核每个选择。
sql.go 把已授权的表、列和用户选定的语句转换成提示。标签和即席分析共享只读约束。此包不依赖业务服务或数据库。

[PROTOCOL]: Update this header on change, then check AGENTS.md
