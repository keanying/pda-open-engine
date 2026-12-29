# domain/
> L2 | Parent: ../AGENTS.md

workspace.go 定义工作区摘要、分区、含表标识的对象索引与 JSON 比较。
dependencies.go 展开任务和工作流依赖。检测合并后的环。
validation.go 校验目录深度、任务类型、运行参数、调度、基线与查询。
schedule.go 解析 Cron、时区和有效窗口。
lease.go 识别当前占锁人，禁止通过 JSON 传递内部会话与标签页标识。
lease_test.go 校验身份匹配和内部会话字段隔离。

[PROTOCOL]: Update this header on change, then check AGENTS.md
