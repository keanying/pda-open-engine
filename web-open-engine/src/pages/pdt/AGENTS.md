# src/pages/pdt/
> L2 | Parent: ../AGENTS.md

domains.vue 数据领域由左侧 DomainTree 管理五级目录。右侧切换数据模型和数据标签，业务域汇总下级资产，数据域展示直属资产。模型可配置表名匹配和归入，标签可新建和编辑，两类资产均可移动。
sources.vue 按数据源汇总引用数。新增或点击数据源后打开 SourceExplorer。查看模型或标签详情时暂停浏览。关闭详情后恢复原先的选择和页签。
models.vue 按权限显示字段数。模型列表只展示已授权物理表。同步时按表名匹配预划分为「待确认」，可逐个 / 全部确认或「划分域」改选；同步时表被删标「来源已删除」可归档，字段删改标「来源已变更」可确认变更；按数据域 / 待确认 / 未划分 / 来源异常 / 已归档筛选，点击模型打开 ModelDetail；无发布状态，不提供手工新建。
tags.vue 收起时展示即席目录图标与名称。目录单列已授权但缺少模型的标签。字段数和查询列使用同一授权。标签目录：无页头；左侧可收起的数据目录面板（SideLayout + CatalogTree：业务域分组 → 数据域 → 模型，可搜索），点数据域展开并选中第一个模型，右侧用 ModelView 阅览数据（列头悬停看字段说明），可新建标签。 窄屏将操作放在模型信息下方。
definition.vue 只列已授权标签。叹号展开新建说明。标签定义：DataList 列表，来源异常的标签标「暂停计算」，点击标签打开 TagDetail；提交审核、发布、停用在这里完成（原生命周期）。
calculation.vue 用 TaskList 展示 PDT 的标签计算，点击任务看执行日志。
标签预览、质量管理、生命周期、资产血缘不再单设页面：血缘在 ModelView 和 TagDetail 中查看。

[PROTOCOL]: Update this header on change, then check AGENTS.md
