# scheduler/
> L2 | Parent: ../AGENTS.md

service.go 读取运行配置，启动调度，提供历史、基线和取消入口。
dispatch.go 按计划分钟派发。校验开发时选择的执行模式。
plan.go 展开依赖，冻结版本、参数和运行范围。
runner.go 调度就绪节点，按终态分级记录进度。执行超时、重试与停止。
journal.go 在业务库保存调度分钟、心跳、取消和基线。离线使用 runs.db。
journal_mysql_test.go 在独立 MySQL 库验证旧数据导入、调度去重、基线与作业回执。
runner_test.go 验证时区、周期派发、跨进程互斥、失联与模式隔离。

[PROTOCOL]: Update this header on change, then check AGENTS.md
