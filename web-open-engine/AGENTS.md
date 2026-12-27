# web-open-engine/
> L2 | Parent: ../AGENTS.md

## 根目录：构建与嵌入
package.json 声明 Vue、Vite、本地样式和图表依赖及 npm 脚本。npm test 运行 tests/ 下的回归测试。
package-lock.json 固定依赖版本。
vite.config.js 从根配置生成代理和运行时配置。
tailwind.config.js 定义 index.html 与 src/ 的扫描范围、圆角、颜色、字体和带可读下限的字号。
postcss.config.js 编译 Tailwind 工具类并补齐浏览器前缀。
index.html 提供挂载节点，加载 src/main.js。
embed.go 将前端文件系统交给 Go 主入口。

## 目录
src/ 前端源码，按入口、样式、路由、状态、演示数据、组件和页面分类。
tests/ 使用 Node 内置测试框架。mock.test.js 检查数据与审批联动，apiService.test.js 检查 API 关联、嵌套参数、JSON 高亮、调试和文档结构。
public/ 保存构建产物。

[PROTOCOL]: Update this header on change, then check AGENTS.md
