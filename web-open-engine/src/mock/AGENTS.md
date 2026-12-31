# src/mock/
> L2 | Parent: ../AGENTS.md

mock.js 复用登录账号 currentUser，按模块与数据范围过滤资产和账号记录。读写与删除均按账号隔离。
resources.js 从共享目录加载标签。标明本地演示策略。定义 30 个列表的字段、动作和初始样例（模型只有物理表模型，列为表名、数据源、业务域、数据域、等级、字段数、划分状态、来源状态；数据域带表名匹配）。
catalog.js 用 modelSQL 按授权列构造即席查询。读取 shared/samples/pdq.json 的表结构与样例。按账号过滤模型与标签。先过滤行，再投影字段。业务域 → 多级数据域文件夹（最多 5 层；移动、更名、内容为空才可删除；模型 / 标签归属）、标签规格与计算（TAG_FUNCS、specSql、parseSql、evalSpec / tagValues、saveTag）、数据源的表与引用（modelServices 按模型列出 API 与查询。sourceRefs 按数据源汇总模型、标签与服务）、模型字段与样例数据、标签引用字段、任务日志、审批规则（approvalChain：按申请类型、数据等级和是否明文生成审批链；assetOperation / assetAccess：按查询或 API 调用判定资产状态；recordStatus / hasPlain / approvalBlocker：复核期限、脱敏等级和明文权限；addPeriod / expiryState / grant：授权期限与续期；matchDomain / syncTables：按数据域表名匹配预划分模型，同步时比对删表与结构变化；tagIssue / modelIssue / setSource：来源异常的影响与处理）与节点、消息正文。
apiService.js 按环境、登录来源与账号隔离调试密钥和订阅。提供 PDD 的 API 规格、保存、环境内的 Key、订阅和模拟调用。把旧单键关联转换为多条件列表。模型和标签以 AND 匹配，SQL 可识别嵌套参数。API_KEY_HEADER 统一模拟调用、curl 与 OpenAPI 的请求头名。API_KEY_HINT 提供共用说明。sampleArgs 生成参数示例。
apiParams.js 统一请求参数树。copyParams 隔离编辑草稿，paramError 校验配置，validateArgs 定位错误路径，paramFilter 编译字段条件。sampleParams、paramRows 和 objectSchema 分别生成示例、文档路径和 OpenAPI 结构。
queries.js 按字段和条件筛选订单样例，计算分组结果（顶栏动作的查询预览用）。各标签单独校验查询权限。
sqlrun.js 从文件提取正文并在样例行上模拟只读查询。runSql 支持 IN 和 NOT IN。PDG 通过 resolveTable 提供项目表样例。assist 根据当前订单明细语句和对话条件生成 SQL。缺少口径时追问，检查时仅修正可识别的查询列和分组。
charts.js 按页面提供 Plotly 演示数据和布局（运营、聚合、结果、监控）。从页面读取字体栈，图表标签使用 500 字重。
sample.sql.txt 提供 SQL 工作台初始示例。

[PROTOCOL]: Update this header on change, then check AGENTS.md
