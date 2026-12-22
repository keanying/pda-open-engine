# src/
> L3 | Parent: ../AGENTS.md

## 入口
main.js 加载本地字体和图标，注册统一页头、提示图标、侧面板布局和底部结果窗口，挂载 Vue。
App.vue 管理浅色圆角悬浮可收起侧栏、模块切换器、独立导航、无面包屑顶栏的全局搜索、异步页面和图表生命周期。按路由分组从 pages/<模块>/ 异步加载页面。

## styles/ 全局样式
style.css 定义桌面密度、勾选标签、侧栏滚动条、页头对齐、侧面板两栏、底部固定窗口和窄屏卡片布局。

## router/ 路由
routes.js 定义模块分组、导航和路由标识。

## store/ 跨页面状态
workspace.js 保存跨页面选择，调用 mock.js 读写演示记录。
ledger.js 同步响应式列表和浏览器存储，生成下载文件。

## mock/ 演示数据
mock.js 提供浏览器端检索、固定查询结果和本地记录接口。
resources.js 定义 31 个列表的字段、动作和初始样例。
queries.js 按字段和条件筛选订单样例，计算分组结果。
charts.js 按页面提供 Plotly 演示数据和布局。
sample.sql.txt 提供 SQL 工作台初始示例。

## 子目录
components/ 按职责分为 layout、business 和 shell 三类组件。
pages/ 按 PDA、PDT、PDQ、PDD、PDS 模块分目录存放路由页面，首版不启用 PDK。

[PROTOCOL]: Update this header on change, then check AGENTS.md
