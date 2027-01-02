# src/
> L2 | Parent: ../AGENTS.md

## 入口
main.js 加载 JetBrains Mono、全局样式和图标，注册统一页头、提示图标、侧面板布局、底部结果窗口、DatePicker 等基础组件和 v-fill、v-tip、v-choice 指令，挂载统一登录入口。
App.vue 顶栏搜索模型和标签。在路由挂载前核对授权。进入 PDA 和 PDT 时按权限读取 PDD 接口资产。按功能生成 PDS 侧栏。把开发者旧上线单链接指向「我的申请」。用本人申请与未读消息统计角标。前台按权限刷新基线消息。受限页白色面板撑满主内容区。Semi 插画、无权限提示和授权联系人整体居中。按路由从 pages/<模块>/ 加载页面。主侧栏的首页链接与 index.html 的标签页图标共用圆角图标 favicon.svg。主侧栏与目录共用圆角收展样式。SelectPanel 为全站展开选项。Status 在顶栏显示服务检查结果。顶栏显示登录账号和退出。在搜索旁用 EnvironmentSwitch 切换全站环境。显示个人业务记录冲突和恢复操作。用 ModuleSwitch 切换模块。跨模块链接在新标签页打开，同模块保留当前页。PDG 自行处理命令，跳过全局演示点击逻辑。顶栏和抽屉共用 ModuleIcon。抽屉把模块代码放在说明前。用 VanishingInput 发起全局搜索。窗口宽度跨过 1024px 时收起导航抽屉和模块菜单。搜索提示仅展示资源类型。切页前调用 flushEditors。写入失败时保留编辑器。

## 子目录
api/ 封装同源传输、工作区和查询执行请求。
store/ 保留账号、环境、页面选择和脚本草稿。按环境区分业务库记录和本地草稿。
components/ 共享基础控件、布局、应用外壳、数据展示、审批、上线差异和编辑器。
modules/ 按业务模块组织专用组件、交互逻辑和局部样式。
pages/ 提供 PDA、PDT、PDQ、PDD、PDS、PDG 的路由页面。
router/ 声明路由、环境链接与旧地址跳转。一次性交接跨模块操作。
directives/ 为菜单、提示和视口高度注册指令。
styles/ 定义全局字号、缩放、语法高亮与控件样式。
illustrations/ 保存 Semi 无权限插画的浅色和深色原件与许可。
fonts/ 保存 JetBrains Mono 和模块图标字体。
mock/ 提供浏览器内的演示数据和模拟运算。

[PROTOCOL]: Update this header on change, then check AGENTS.md
