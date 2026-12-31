# metrics/
> L2 | Parent: ../AGENTS.md

compute_test.go 验证跨表统计日、门店、多粒度去重、公式精度、行权限和分片。
lifecycle_test.go 为 HTTP 回归配置隔离服务。核对概念变更、计算、发布、调度、跨环境密钥和审计。
ontology_test.go 核对景区异码归并、授权裁剪、无效映射和单位冲突。
hierarchy_test.go 用景区售票与退款验算跨市去重、时间分组、混合粒度、归属冲突及行权限。
hierarchy_http_test.go 通过登录中间件核对层级登记、实时与批次路径、GET 和 POST 订阅、权限与版本失效。
[PROTOCOL]: Update this header on change, then check AGENTS.md
