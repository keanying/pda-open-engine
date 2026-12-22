# web-open-engine/
> L2 | Parent: ../AGENTS.md

package.json 声明 Vue、Vite、本地样式和图表依赖及 npm 脚本。
package-lock.json 固定依赖版本。
vite.config.js 从根配置生成代理和运行时配置。
index.html 提供挂载节点。
main.js 加载本地字体和图标，注册统一页头、提示图标、侧面板布局和底部结果窗口，挂载 Vue。
App.vue 管理浅色圆角悬浮可收起侧栏、模块切换器、独立导航、无面包屑顶栏的全局搜索、异步页面和图表生命周期。
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
ResultDock.vue 提供查询页共用的底部固定结果窗口，可拖动、收起和最大化。
SideLayout.vue 提供查询页共用的左侧面板两栏布局，面板可收起为竖排窄条。
InfoTip.vue 提供标题旁的提示图标，悬停或聚焦时显示页面说明。
SearchResults.vue 在搜索、目录和我的资产间共享收藏和分页。
DataList.vue 按列定义渲染紧凑列表、表单、操作收纳和确认。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 展示申请状态、处理意见和批准后的下载。
resources.js 定义 31 个列表的字段、动作和初始样例。
ledger.js 同步响应式列表和浏览器存储，生成下载文件。
queries.js 按字段和条件筛选订单样例，计算分组结果。
mock.test.js 用 Node 内置测试框架检查数据与审批联动。
Status.vue 查询实际 Go 模块的健康状态。
routes.js 定义模块分组、导航和路由标识。
workspace.js 保存跨页面选择，调用 mock.js 读写演示记录。
mock.js 提供浏览器端检索、固定查询结果和本地记录接口。
sample.sql.txt 提供 SQL 工作台初始示例。
charts.js 按页面提供 Plotly 演示数据和布局。
style.css 定义桌面密度、勾选标签、侧栏滚动条、页头对齐、侧面板两栏、底部固定窗口和窄屏卡片布局。
tailwind.config.js 定义页面扫描范围、圆角、颜色和字体。
postcss.config.js 编译 Tailwind 工具类并补齐浏览器前缀。
pages/ 按路由拆分 UX Pilot 设计稿，首版不启用 PDK。
public/ 保存构建产物。
embed.go 将前端文件系统交给 Go 主入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
