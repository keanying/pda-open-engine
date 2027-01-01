# src/components/layout/
> L2 | Parent: ../AGENTS.md

PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 为查询、数据领域、API 和标签目录提供分栏。左侧面板放置 head 和 actions 插槽。底部圆角按钮与主侧栏对齐。收起后显示竖排目录名与图标。无图标时显示计数。窄屏横排。
ResultDock.vue 按父栏设置初始高度。保留拖动、收起和最大化操作。标题插槽容纳页签。reveal 展开窗口，让输出进入视口。
InfoTip.vue 用叹号收起较长的说明。点击固定，Esc 关闭。与 v-tip 共用 float-tip 样式和 positionTip 定位。

[PROTOCOL]: Update this header on change, then check AGENTS.md
