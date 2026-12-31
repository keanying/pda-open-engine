# metrics/
> L2 | Parent: ../AGENTS.md

plan.go 按授权目录展开标签依赖图，检查分组、过滤与行权限。
compute.go 生成参数化聚合，按完整键合并独立事实并计算公式。
runtime.go 绑定环境业务库、受信物理来源和并发额度。
store.go 以目录序号串行化定义变更。保存版本、订阅和密钥摘要。
http.go 挂载分模块的操作。核对目录中所有依赖版本。
jobs.go 冻结计算任务，按版本向 PDQ 和 PDD 共享批次。
refresh.go 领取计划，分片写入完整结果，核验范围后读取。
publish.go 按发布版本管理 PDD 订阅、刷新和密钥。
invoke.go 只接受已订阅接口的参数与分页。返回结果或业务码。
audit.go 记录操作摘要，按权限和游标查询。
[PROTOCOL]: Update this header on change, then check AGENTS.md
