# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

module.go 返回 common.Service。装配启动、存储、路由和停止回调。
cmd/ 独立服务入口。
api/ 解码 HTTP 请求。验证身份、环境、编辑锁和版本。
domain/ 定义目录、任务、工作流、依赖、参数、调度和基线规则。
release/ 依照目标环境生成上线清单与快照。
repository/ 打开元数据库。迁移工作区并提交版本和审计。
scheduler/ 生成运行计划，领取实例并保留运维历史。
tools/ 从本机案例生成初始数据。不会随服务启动。

[PROTOCOL]: Update this header on change, then check AGENTS.md
