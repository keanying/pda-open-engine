# web-open-engine/
> L2 | Parent: ../AGENTS.md

package.json 声明 Vue、Vite、本地样式和图表依赖及 npm 脚本。
package-lock.json 固定依赖版本。
vite.config.js 从根配置生成代理和运行时配置。
index.html 提供挂载节点。
main.js 加载本地字体和图标，挂载 Vue。
App.vue 管理导航、顶部搜索、异步页面和图表生命周期。
Actions.vue 处理跨模块跳转、查询预览、草稿和模拟审批。
SearchResults.vue 按工作区条件过滤演示资产。
Status.vue 查询实际 Go 模块的健康状态。
routes.js 定义模块分组、导航和路由标识。
workspace.js 保存跨页面选择，调用 mock.js 读写演示记录。
mock.js 提供浏览器端检索、固定查询结果和本地记录接口。
sample.sql.txt 提供 SQL 工作台初始示例。
charts.js 按页面提供 Plotly 演示数据和布局。
style.css 定义全局样式与窄屏适配规则。
tailwind.config.js 定义页面扫描范围、颜色和字体。
postcss.config.js 编译 Tailwind 工具类并补齐浏览器前缀。
pages/ 按路由拆分 UX Pilot 设计稿，首版不启用 PDK。
public/ 保存构建产物。
embed.go 将前端文件系统交给 Go 主入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
