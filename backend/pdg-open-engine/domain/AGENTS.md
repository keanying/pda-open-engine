# domain/
> L2 | Parent: ../AGENTS.md

workspace.go 定义工作区摘要、分区、含表标识的对象索引与 JSON 比较。对象索引同时提取运维配置的绑定目标。
dependencies.go 校验包含关系和上游依赖。展开后记录空节点并检测合并环。展开后记录子工作流名称与成员。
nested.go 连接工作流入口和出口。定位跨层冲突的来源。保留空工作流端点，记录子工作流成员和分层参数。
run_scope.go 按运行目标筛选任务、工作流和上游。识别空节点，跳过其参数并连接有效前驱。
validation.go 校验目录、节点、任务、参数、调度、基线与查询。指出失效和重复引用的位置。
schedule.go 解析 Cron、时区和有效窗口。
lease.go 区分编辑租约和无令牌的上线锁。识别当前占锁人，禁止通过 JSON 传递内部会话与标签页标识。
task_policy.go 校验新建类型和 SQL 引擎。新增 Flink 固定实时。提交与试跑均锁定原任务属性。

[PROTOCOL]: Update this header on change, then check AGENTS.md
