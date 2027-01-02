# domain/
> L2 | Parent: ../AGENTS.md

workspace.go 定义工作区摘要与分区，按标识提取对象、表名、运维绑定和基线来源。提供 JSON 比较。
dependencies.go 校验包含关系和上游依赖。展开后记录空节点并检测合并环。展开后记录子工作流名称与成员。
nested.go 连接工作流入口和出口。定位跨层冲突的来源。保留空工作流端点，记录子工作流成员和分层参数。
run_scope.go 按运行目标筛选任务、工作流和上游。沿成员和上游关系查找受变更影响的目标。识别空节点，跳过其参数并连接有效前驱。
validation.go 校验目录、节点、任务、参数、调度、基线与查询。按创建环境检查基线重名。指出失效和重复引用。
schedule.go 解析五段 Cron、IANA 时区和生效窗口。按计划时区匹配触发分钟和补数区间。拒绝歧义边界和超量请求。
lease.go 区分编辑租约和无令牌的上线锁。识别当前占锁人，禁止通过 JSON 传递内部会话与标签页标识。
task_policy.go 校验新建类型和 SQL 引擎。新增 Flink 固定实时。提交与试跑均锁定原任务属性。
baseline.go 拒绝歧义键，以当前环境标记新基线。已有基线沿用原创建环境。按环境账号目录绑定负责人。启用或变更旧告警时补绑账号。向调度器提供保障规则。

[PROTOCOL]: Update this header on change, then check AGENTS.md
