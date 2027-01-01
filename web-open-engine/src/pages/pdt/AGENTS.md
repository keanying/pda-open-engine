# src/pages/pdt/
> L2 | Parent: ../AGENTS.md

六页按环境选择数据来源。已接入 StarRocks 时由 StarCatalog 展示授权资产。其他环境沿用原有记录和草稿。

domains.vue 两种环境共用 SideLayout 和 DomainTree。联机在账号目录中展示授权模型所在域。默认显示全部表，选中节点后筛选模型与标签。离线可配置表名匹配和移动资产。
sources.vue 联机查看授权来源与列变化。刷新表结构时重读授权表和列。离线登记来源并汇总引用数。SourceExplorer 在关闭详情后恢复选择和页签。
models.vue 联机采集列快照，确认业务域和数据域。离线仅同步已配置的来源表。未配置时保留已登记模型。两种环境均可打开业务本体和关系画布。
tags.vue 联机按授权展示模型和标签。离线用 CatalogTree 搜索和收起目录。展开数据域时选中首个模型。ModelView 按授权显示字段与查询列。单列已授权但缺少模型的标签。来源异常时提示暂停计算。窄屏将操作放在模型信息下方。
definition.vue 联机支持聚合、单表 SQL 和组合公式。离线新建菜单提供五种方式。异常来源标记暂停计算。保留审核、发布、计算日志和指标服务入口。
calculation.vue 联机展示任务状态和最近批次，连接 PDQ。离线用 TaskList 展示标签计算和执行日志。MetricWorkbench 连接指标服务。
标签预览、质量管理、生命周期、资产血缘不再单设页面：血缘在 ModelView 和 TagDetail 中查看。

[PROTOCOL]: Update this header on change, then check AGENTS.md
