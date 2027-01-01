# agent/
> L2 | Parent: ../AGENTS.md

config.go 解析环境模型、地址和密钥引用。仅回环地址允许 HTTP。
engine.go 将 Eino 模型按环境注入请求上下文。Suggest 限制并发与时长，拒绝被截断的响应。调用方必须校验草稿。
sql.go 把已授权的表、列和用户选定的语句转换成提示。标签和即席分析共享只读约束。此包不依赖业务服务或数据库。

[PROTOCOL]: Update this header on change, then check AGENTS.md
