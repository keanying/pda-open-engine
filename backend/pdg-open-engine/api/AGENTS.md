# api/
> L2 | Parent: ../AGENTS.md

workspace.go 为工作区注册路由。MySQL 模式绑定 Redis 摘要缓存。打开执行器并在停止时关闭资源。
projects.go 读取开发、查询和运维分区。验证身份、版本与编辑令牌。
locks.go 发放、续期和抢占租约。校验改动及调度目标的权限。
compare.go 校验相邻环境和双侧版本。按需返回摘要或单项代码和配置。
releases.go 注册对比接口。预检、提交、审批与发布时检查版本和环境。
streams.go 校验和控制 Oceanus 作业。保存云端回执并隔离未决操作。
jars.go 校验上传与下载范围，核对发布时的 JAR 摘要。
run_api.go 关联请求号与实例标识。校验手动运行请求。通过调度器查询与停止实例。
collaboration_test.go 验证一次迁移、多实例和抢锁互斥。
compare_test.go 核对权限、环境、旧版本拒绝与打包差异的一致性。
releases_test.go 覆盖审批、跨环境依赖检查、快照和程序包。
service_test.go 验证分区提交、重启、基线与旧工作区兼容。
streams_test.go 验证作业互斥、重启与只读权限。
runs_test.go 通过 HTTP 验证草稿运行、停止与版本边界。

[PROTOCOL]: Update this header on change, then check AGENTS.md
