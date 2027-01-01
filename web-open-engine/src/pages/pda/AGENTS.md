# src/pages/pda/
> L2 | Parent: ../AGENTS.md

home.vue 按需读取授权收藏。按 ID 继续编辑接口草稿。展示当前账号的实际工作、申请、任务、消息和收藏。工作台不展示模块卡片。
catalog.vue 复用 PDT 领域树。限定分类或领域后可在结果中搜索，顶栏新搜索重置筛选。
assets.vue 与检索共用 assetIndex。按当前账号和有效授权统计创建、负责、已获权和收藏资产。窄屏将归属页签分为两列。复用 SearchResults。按数据模型、数据标签、API 或关键词筛选。
tasks.vue 只读查看当前账号的任务与真实日志。
messages.vue 展示本人的申请处理结果。支持筛选、标读与打开单据。
approvals.vue 共用 PDS 本人申请表。按权限展示审核、团队上线单与权限申请入口。
overview.vue 复用 assetIndex。按类型和状态汇总可见资产与本人查询。无统计来源时不展示全站指标。

[PROTOCOL]: Update this header on change, then check AGENTS.md
