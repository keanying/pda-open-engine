# src/components/
> L3 | Parent: ../AGENTS.md

## base/ Semi 风格基础组件，main.js 全局注册
Pager.vue 分页条：总数、页码、上下页和每页条数，位于所在面板底部。
StatusTag.vue 按语义着色、带图标的圆角状态标签（进行中类统一天蓝色，页面内手写状态标签沿用同一配色）。
UserCell.vue 首字头像加名称。
EmptyState.vue 空状态插画、说明和下一步提示；列表、申请记录、资产检索和标签目录筛选无结果时提供「清空筛选」。
VanishingInput.vue 消散式搜索框：占位文字轮换，提交时文字化为粒子散开。

## layout/ 页面骨架，main.js 全局注册
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 提供查询页共用的左侧面板两栏布局，面板贴底并可收起为竖排窄条（中文逐字直立、英文按词旋转），标题旁可放操作按钮。
ResultDock.vue 提供查询页共用的结果窗口：桌面端固定在底部，可拖动、收起和最大化；窄屏排在内容之后。
InfoTip.vue 提供标题旁的提示图标，悬停或聚焦时显示页面说明。

## business/ 业务组件，页面按需导入
DataList.vue 按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、操作收纳和确认；名称点击和新增可由父组件接管，可按 scope 限定行（为空时提示该分组暂无记录）、自定义新增按钮文字。
ApiSteps.vue PDD 创建 API 流程头部：接口名与模式、六步步骤条（当前 / 已完成 / 可进入 / 锁定）、上一步 / 保存草稿 / 下一步。
ApiDetail.vue PDD API 详情抽屉：请求参数、请求头、返回字段（含来源指标），可进入编辑配置、调试、文档和版本管理。
SearchResults.vue 资产表格：悬停名称弹出详情、移开关闭，点击行打开详情侧栏，行内主操作、申请权限和收藏，共享收藏和贴底分页；全局搜索时显示可清除的关键词。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 以表格展示申请状态、处理意见和批准后的下载，分页贴底。

## shell/ 应用外壳，仅 App.vue 使用
ModuleSwitch.vue 顶栏浅色图标条模块切换：模块为圆形图标按钮，选中模块展开成「图标 + 代码」靛蓝胶囊，悬停显示深色模块名气泡；只列已启用模块。
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
Status.vue 查询实际 Go 模块的健康状态。

[PROTOCOL]: Update this header on change, then check AGENTS.md
