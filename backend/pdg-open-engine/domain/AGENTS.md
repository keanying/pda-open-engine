# domain/
> L2 | Parent: ../AGENTS.md

workspace.go 定义工作区摘要、分区、含表标识的对象索引与 JSON 比较。
dependencies.go 统一校验包含关系和上游依赖。展开任务后检测合并环。
nested.go 将工作流节点的入口和出口连接到成员任务。记录子工作流成员。合并各层参数。
validation.go 校验目录深度、工作流节点类型、任务类型、运行参数、调度、基线与查询。
schedule.go 解析 Cron、时区和有效窗口。
lease.go 识别当前占锁人，禁止通过 JSON 传递内部会话与标签页标识。

[PROTOCOL]: Update this header on change, then check AGENTS.md
