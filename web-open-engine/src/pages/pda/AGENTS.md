# src/pages/pda/
> L2 | Parent: ../AGENTS.md

home.vue 按账号显示问候、本人申请和到期提醒。完整工作台由最近工作和待办起，列出任务、消息、收藏和运营概览。所有角色均通过顶栏或抽屉切换模块，工作台不设模块卡片。
catalog.vue 数据资产按全部、数据模型、数据标签切换。业务域和多级数据域筛选点击展开，鼠标移出收起。VanishingInput 和顶栏搜索都在此显示结果。
assets.vue 按当前账号和有效授权统计创建、负责、已获权和收藏资产。窄屏将归属页签分为两列。复用 SearchResults。按数据模型、数据标签、API 或关键词筛选。
tasks.vue 用 TaskList 展示 PDA 的任务中心，点击任务在右侧看执行日志。
messages.vue 展示本人的申请处理结果。支持筛选、标读与打开单据。
approvals.vue 共用 PDS 本人申请表。按权限展示审核、团队上线单与权限申请入口。
overview.vue 渲染平台运营。按账号权限显示 PDQ 导出记录入口。复制闲置资产提醒供人工发送。

[PROTOCOL]: Update this header on change, then check AGENTS.md
