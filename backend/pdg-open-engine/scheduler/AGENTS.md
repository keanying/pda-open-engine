# scheduler/
> L2 | Parent: ../AGENTS.md

service.go 读取运行配置，启动调度，提供历史、基线和取消入口。
dispatch.go 按计划分钟派发。校验开发时选择的执行模式。
plan.go 冻结选区、成员和依赖。选区运行都标记为局部。草稿仅核对实际运行任务的新建配置或原有属性。空节点只记跳过原因，全部为空时不派发。固定实例类型、子工作流名、任务引擎和独立日志。
runner.go 调度就绪节点，按终态分级记录进度。执行超时、重试与停止。为每个任务记下执行、重试与失败原因。
journal.go 在业务库保存调度分钟、心跳、取消和基线。离线使用 runs.db。停止或失联时给未完成节点补充终态日志。
run_check.go 裁剪实例时保存完整运行摘要。按工作区、版本和执行模式查询。旧单只认提交时已完成的记录。

[PROTOCOL]: Update this header on change, then check AGENTS.md
