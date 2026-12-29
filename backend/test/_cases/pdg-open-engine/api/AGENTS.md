# api/
> L2 | Parent: ../AGENTS.md

collaboration_test.go 验证一次迁移、多实例和抢锁互斥。
compare_test.go 核对权限、环境、旧版本拒绝与打包差异的一致性。
nested_test.go 验证多层工作流的选区、参数、执行顺序、编辑锁、周期和打包。
releases_test.go 覆盖审批、跨环境依赖检查、快照和程序包。
service_test.go 验证分区提交、重启、基线与旧工作区兼容。
streams_test.go 验证作业互斥、重启与只读权限。
runs_test.go 通过 HTTP 验证选区内依赖、从头运行、草稿、停止与版本边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
