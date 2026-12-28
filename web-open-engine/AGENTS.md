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
tests/ 使用 Node 内置测试框架。覆盖本地数据、审批、API、查询文件头、SQL 编辑、结果复制和浮层定位。用例见 tests/AGENTS.md。
public/ 保存构建产物。

## 各模块的 Web 窗口适配

- PDA 面向桌面浏览器。手机 App 不在开发和验收范围内。
- 主页面、分栏、弹窗和抽屉随可用宽高重新排布。窗口打开后缩放或改变尺寸也要生效。
- 模态弹窗在视口内水平和垂直居中。抽屉靠右。菜单和提示留在视口内。
- 长表单在窗口内滚动，保留可用的关闭和提交入口。宽表和代码在各自区域滚动。
- 在桌面浏览器中检查全屏、分屏和小窗口。分别验证 100% 和 90% 缩放。缩小窗口宽高后再放大，确认操作仍可用。

[PROTOCOL]: Update this header on change, then check AGENTS.md
