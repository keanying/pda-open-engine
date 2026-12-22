# src/components/
> L3 | Parent: ../AGENTS.md

## layout/ 页面骨架，main.js 全局注册
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 提供查询页共用的左侧面板两栏布局，面板可收起为竖排窄条。
ResultDock.vue 提供查询页共用的底部固定结果窗口，可拖动、收起和最大化。
InfoTip.vue 提供标题旁的提示图标，悬停或聚焦时显示页面说明。

## business/ 业务组件，页面按需导入
DataList.vue 按列定义渲染紧凑列表、表单、操作收纳和确认。
SearchResults.vue 在搜索、目录和我的资产间共享收藏和分页。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 展示申请状态、处理意见和批准后的下载。

## shell/ 应用外壳，仅 App.vue 使用
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
Status.vue 查询实际 Go 模块的健康状态。

[PROTOCOL]: Update this header on change, then check AGENTS.md
