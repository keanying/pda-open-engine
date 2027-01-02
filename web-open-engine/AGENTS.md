# web-open-engine/
> L2 | Parent: ../AGENTS.md

## 根目录与构建
package.json 通过 packageManager 指定 pnpm 10.28.0。`pnpm run build` 按锁文件同步依赖，再执行 Vite 构建。优先使用本地缓存。仅允许 esbuild 运行依赖构建脚本。PDG 和 PDQ 共用 CodeMirror 和多选快捷键。PDG 通过独立线程格式化脚本。PDQ 用后端词表补全并调用 SQL 格式化接口。PDQ 提供服务端只读查询和快照分页。运营概览使用当前账号可见记录，无图表数据依赖。playwright-core 仅用于浏览器测试。
pnpm-lock.yaml 锁定前端依赖。安装时用 `pnpm install --frozen-lockfile`。变更依赖时同步提交此文件。
vite.config.js 从根配置生成代理和运行时配置。生产构建将字体和 Semi 插画许可写入 licenses/。
tailwind.config.js 定义扫描范围、圆角、颜色和字号。界面与代码首选 JetBrains Mono，中文使用系统字体。
postcss.config.js 编译 Tailwind 工具类并补齐浏览器前缀。
index.html 固定浏览器标题「数据平台引擎」，引用图标并加载 src/main.js。
favicon.svg 内嵌 128×128 的原始 PNG，用同一圆角裁剪路径显示标签页和主侧栏的 Logo。
build/ 将生产构建产物同步到主应用的静态资源目录。Go 代码位于 backend/。

## 目录
src/ 登录与刷新优先使用地址中的环境。旧链接按标签页和账号恢复环境。跨模块在新标签页打开。全站环境入口放在搜索旁。按 api、store、components、modules 和 pages 分层。PDG 按环境对比与打包。PDS 使用共享角色表逐页判权。PDA、PDQ、PDG 共用 PDS 申请记录。本人上线申请按来源环境显示。上线审批与发布在目标环境校验。
test/ 使用 Node 内置测试框架。执行 `pnpm test` 运行单元用例。执行 `pnpm test:metrics` 运行隔离的指标、普通 API、标签与窄屏浏览器场景。覆盖多模块环境切换、草稿隔离、记录保存冲突、本地数据、审批、API、查询和脚本文件头、多选、SQL 编辑、AI小数追问与纠错、自动保存与草稿恢复、结果复制、浮层定位、查询取消、快照分页、PDG 工作流、基线、草稿合并、打包差异和 PDS 上线分权。用例见 test/AGENTS.md。
- `pnpm test:pdg` 以临时库核对 SQL、工作流、三环境地址、分钟调度、跨环境审批、基线通知与重跑恢复。腾讯 SDK 只访问进程内的测试传输层。
- `pnpm test:starrocks:pdt` 核对日月组合、单项授权和正式调用。`pnpm test:starrocks:pdt:browser` 复验标签编辑与试算。
- `pnpm test:starrocks:pdt:ai` 按同一个 AI 标签验收 SQL 追问、口径确认、定时与实时查询、应用调用和权限回收。
- `pnpm test:starrocks:roles` 用隔离登录验证角色和行列授权。首次建号需 --setup。
- `pnpm test:starrocks:stages` 在 8089 复验三环境隔离、冻结运行和上线记录。首次发布须加 --publish。
- `pnpm test:starrocks:pds` 在独立实例验证 SQL 申请、审批、导出、回收和审计。首次建号需 --setup。
- `pnpm test:starrocks:pdq` 核对 PDQ 查询和 API。`pnpm test:starrocks:pdq:browser` 验证页面转换。追加 `--ai` 核对问数恢复、追问、下钻和发布。角色脚本追加 `--ai` 核对八类账号的行列权限和转接口上限。
- `pnpm test:starrocks` 对账本机独立实例。`pnpm test:starrocks:browser --show` 打开可见窗口。先读 ../docs/StarRocks本机联调.md。
- `pnpm test:starrocks:endpoints` 核对普通 API 的实际结果。`pnpm test:starrocks:endpoints:browser` 验证新建、试运行、发布、订阅和正式请求。
public/ 保存构建产物。

## 数据资产用语

- PDT 定义的资产统一称为「标签」。类型筛选使用「数据标签」。
- PDA、PDQ、PDD 和 PDS 沿用同一名称。导航、弹窗、提示和文档遵循此规则。

## 各模块的 Web 窗口适配

- PDA 面向桌面浏览器。手机 App 不在开发和验收范围内。
- 主页面、分栏、弹窗和抽屉随可用宽高重新排布。窗口打开后缩放或改变尺寸也要生效。
- 模态弹窗在视口内水平和垂直居中。抽屉靠右。菜单和提示留在视口内。
- 长表单在窗口内滚动，保留可用的关闭和提交入口。宽表和代码在各自区域滚动。
- 在桌面浏览器中检查全屏、分屏和小窗口。分别验证 100% 和 90% 缩放。缩小窗口宽高后再放大，确认操作仍可用。

## 各模块共用的提示、菜单和弹窗

- 新增或修改页面时沿用以下组件。各模块共用 style.css 中的圆角、阴影和入场动效。
- 图标操作写明 aria-label，用 `v-tip` 提示用途。结果表优先用 `v-tip.top`。同一按钮只保留一套提示。
- 普通复制按钮用 CopyButton。表格多种复制范围用 useCopyFeedback。提示只说明操作，不包含数据值或密钥。
- 可点击固定的说明用 InfoTip。下拉菜单用 Dropdown，右键菜单用 ContextMenu。浮层位置由 floating.js 按视口计算。
- 单选控件用 `<select v-choice>`。保留 option、optgroup 和原生表单校验。八项起内置搜索。短列表可用 data-searchable 开启搜索。
- 日期、时间与日期时间用 DatePicker。显式声明 label。用 seconds 保留秒。表单与服务交换本地时间字符串。
- 其余带交互的浮层沿用 popup-panel 外观。模态弹窗用 `dialog.semi-modal`。避免在页面中单独定义阴影和动效。
- 检查鼠标悬停、Tab 聚焦、Esc 关闭、滚动和边缘翻转。开启减少动态效果时关闭浮层动效。

[PROTOCOL]: Update this header on change, then check AGENTS.md
