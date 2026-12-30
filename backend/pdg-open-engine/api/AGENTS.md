# api/
> L2 | Parent: ../AGENTS.md

workspace.go 为工作区注册路由。MySQL 模式绑定 Redis 摘要缓存。打开执行器并在停止时关闭资源。
projects.go 读取开发、查询和运维分区。验证身份、版本、新建任务配置和编辑令牌。
locks.go 上线锁禁止手动操作、改稿和提交。普通租约支持发放、续期和抢占。核对任务和工作流的对象类型。受控环境按授权判断运维能力。递归核对任务、子工作流与上游的编辑锁。
compare.go 核对打包权限。校验相邻环境和双侧版本。按需返回摘要或单项代码和配置。
releases.go 同一事务接管普通租约、锁定主流程并存单。发布时复核目标上线锁。按账号限制单据范围。详情只读核验。确认审批时复核并另存旧单凭据。发布只写入原包。
release_progress.go 返回上线锁状态。按账号功能授权和审批规则计算当前可处理人。
release_check.go 核对来源版本和完整任务集合。旧单按历史快照重建，比对原包并限定提交前的运行。
streams.go 修改开发作业前检查上线锁和编辑锁。校验和控制 Oceanus 作业。保存云端回执并隔离未决操作。
jars.go 校验上传与下载范围，核对发布时的 JAR 摘要。
run_api.go 关联请求号与实例标识。校验手动运行请求。通过调度器查询与停止实例。
governance.go 超级管理员修改新建任务全局配置。按审计权限查询操作记录。

[PROTOCOL]: Update this header on change, then check AGENTS.md
