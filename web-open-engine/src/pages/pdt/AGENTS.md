# src/pages/pdt/
> L2 | Parent: ../AGENTS.md

domains.vue StarRocks 按业务域下钻到数据域。个人数据领域由左侧 DomainTree 管理五级目录。右侧切换数据模型和数据标签，业务域汇总下级资产，数据域展示直属资产。模型可配置表名匹配和归入，标签可新建和编辑，两类资产均可移动。
sources.vue StarRocks 展示授权来源与列变化。个人目录登记来源并按数据源汇总引用数。模型管理负责同步表。新增或点击数据源后打开 SourceExplorer。查看模型或标签详情时暂停浏览。关闭详情后恢复原先的选择和页签。
models.vue StarRocks 采集列快照，确认业务域和数据域。个人目录按授权展示物理表。仅同步已配置的来源目录。未配置时保留已登记模型。按域名规则划分和确认。提供业务本体入口。从关系画布直接查看与编辑概念层级。
tags.vue StarRocks 展示模型和共享标签。个人目录来源异常时仅列出暂停计算的标签。收起时展示即席目录图标与名称。目录单列已授权但缺少模型的标签。字段数和查询列使用同一授权。标签目录：无页头；左侧可收起的数据目录面板（SideLayout + CatalogTree：业务域分组 → 数据域 → 模型，可搜索），点数据域展开并选中第一个模型，右侧用 ModelView 阅览数据（列头悬停看字段说明），可新建标签。 窄屏将操作放在模型信息下方。
definition.vue StarRocks 支持聚合、单表 SQL 和组合公式。个人目录按授权展示标签。单个新建菜单选择五种方式。异常来源标记暂停计算。保留审核、发布、计算日志和共享指标入口。
calculation.vue StarRocks 展示任务状态和最近批次，连接 PDQ。个人目录用 TaskList 展示当前环境的标签计算，点击任务看执行日志。共享计算任务由指标服务持久化。
标签预览、质量管理、生命周期、资产血缘不再单设页面：血缘在 ModelView 和 TagDetail 中查看。

[PROTOCOL]: Update this header on change, then check AGENTS.md
