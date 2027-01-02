# metrics/
> L2 | Parent: ../AGENTS.md

models_test.go 验证按列投影、模型结构变化和标签依赖。PDT 追问拒绝越权条件。PDQ 和工具规划共用售票列目录。使用 MySQL 核验跨环境目录。
compute_test.go 验证跨表统计日、门店、多粒度去重、公式精度、行权限和分片。
conversation_test.go 验证改分组与追加指标、历史撤权、固定筛选和临时统计。用景区样本执行下钻后转出的 SQL，核对范围、空值和去重。
tool_catalog_test.go 核对目录与草稿分流、发布版本、撤权和最小回传。原生多轮检索后拒绝候选集外的来源。
lineage_test.go 对照双向关系、真实发布与历史版本。核对筛选列、撤权和模块边界。
analysis_test.go 核对模型分享标识、环境隔离、PDQ 与 PDD 共享授权、排序、空值和截断。按跨表别名和排序来源验证申请目标。核对取消与额度释放。
endpoint_test.go 用版本路径核对普通 API 的草稿、参数、授权、订阅和版本隔离。验证字段归属、动态筛选与绑定顺序。 检查全外连接与 IF 的缺行处理。
lifecycle_test.go 同时挂载指标与普通 API。提供开发者、运维与管理员的隔离登录环境。验证发布、订阅、批次和跨环境访问。
ontology_test.go 核对景区异码归并、授权裁剪、无效映射和单位冲突。
hierarchy_test.go 用共享景区样本验证跨市去重、时间分组、混合粒度、归属冲突及行权限。
hierarchy_http_test.go 提供共享样例的认证夹具。核对登记、查询、批次、订阅、权限和版本。
grain_scenarios_test.go 核对缺行、全空、除零、跨层去重与多重分组。验证精确文本与原数值互不影响。
batch_scenarios_test.go 核对调度失败保留旧批次、授权变化、翻页、订阅重绑和参数错误。
inspection_test.go 校验画布对照、断链、可见行和指标草稿。按层级比对预览与 PDQ。
versions_test.go 核对嵌套依赖、冻结口径和旧版请求。单位冲突时复核编辑权和依赖授权。
snapshot_test.go 模拟另一连接在两层聚合间修正收入和城市归属，核对同一读取和下一次查询。
mysql_metric_test.go 核对同库和跨实例 MySQL 元数据隔离、并发改版与任务领取。验证 DECIMAL 聚合和跨 16 片的顺序读写。
service_scenarios_test.go 核对独立 API 预计算、手工刷新、调用密钥撤销、重新启用、版本重新授权与审计。
concurrency_test.go 核对目录交叉改版、刷新互斥与硬链接指向同一来源时的启动保护。
service_preview_test.go 使用真实订阅核对浏览器预览与正式调用。覆盖版本、密钥、审计、批次和权限变更。
batch_integrity_test.go 模拟首次漏写、中间片与尾片缺失、等长替换和执行权转移。核对旧批次与故障恢复。
period_test.go 验证日月对齐、固定与动态筛选、旧版映射和异常日期拒绝上卷。
starrocks_local_test.go 用联调账号验证 MySQL 和 StarRocks 跨库拒绝及 Redis 同键隔离。对账 AI 城市 SQL、物理列、跨语句分片、精确数值和缺片保护。只清理本次测试键和批次。
[PROTOCOL]: Update this header on change, then check AGENTS.md
