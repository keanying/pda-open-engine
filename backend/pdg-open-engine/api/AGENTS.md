# api/
> L2 | Parent: ../AGENTS.md

workspace.go 为工作区注册路由。MySQL 模式绑定 Redis 摘要缓存。打开执行器并在停止时关闭资源。
projects.go 读取开发、查询和运维分区。验证身份、版本、新建任务配置和编辑令牌。
locks.go 发放、续期和抢占租约。核对任务和工作流的对象类型。受控环境按授权判断运维能力。递归核对任务、子工作流与上游的编辑锁。
compare.go 核对打包权限。校验相邻环境和双侧版本。按需返回摘要或单项代码和配置。
releases.go 按账号限制本人上线单，按功能区分打包、审批与发布。预检、提交、审批与发布时检查版本和运行凭据。
release_progress.go 按账号功能授权和审批规则计算当前可处理人，不改历史事件。
release_check.go 按来源环境的完整运行记录检查任务集合。冻结通过的实例与结束时间。
streams.go 校验和控制 Oceanus 作业。保存云端回执并隔离未决操作。
jars.go 校验上传与下载范围，核对发布时的 JAR 摘要。
run_api.go 关联请求号与实例标识。校验手动运行请求。通过调度器查询与停止实例。
governance.go 超级管理员修改新建任务全局配置。按审计权限查询操作记录。

[PROTOCOL]: Update this header on change, then check AGENTS.md
