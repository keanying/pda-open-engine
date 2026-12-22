# src/components/
> L3 | Parent: ../AGENTS.md

## base/ Semi 风格基础组件，main.js 全局注册
Pager.vue 分页条：总数、页码、上下页和每页条数，位于所在面板底部。
StatusTag.vue 按语义着色、带图标的圆角状态标签（进行中类统一天蓝色，页面内手写状态标签沿用同一配色）。
UserCell.vue 首字头像加名称。
EmptyState.vue 空状态插画、说明和下一步提示；列表、申请记录、资产检索和标签目录筛选无结果时提供「清空筛选」。
VanishingInput.vue 消散式搜索框：占位文字轮换，提交时文字化为粒子散开。
Drawer.vue 右侧抽屉外框：标题、图标、元信息、可滚动内容和底部操作，Esc 或遮罩关闭。
SearchSelect.vue 带搜索的下拉选择：输入过滤、键盘选择、可清除，选项可带头像（非全局注册，按需导入）。

## layout/ 页面骨架，main.js 全局注册
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 提供查询页、数据领域、API 列表和标签目录共用的左侧面板两栏布局：展开时不显示标题文字，顶行为 head 插槽（搜索框等）+ 操作按钮，「收起」固定在面板底部（与左侧导航的「收起侧栏」对齐）；面板贴底并可收起为窄条（不显示标题，只留计数和底部展开按钮）。
ResultDock.vue 提供查询页共用的结果窗口：桌面端固定在底部，可拖动、收起和最大化；窄屏排在内容之后。
InfoTip.vue 提供标题旁的提示图标，悬停或聚焦时显示页面说明。

## business/ 业务组件，页面按需导入
DataList.vue 按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、操作收纳和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
ApiSteps.vue PDD 创建 API 流程头部：接口名与模式、六步步骤条（当前 / 已完成 / 可进入 / 锁定）、上一步 / 保存草稿 / 下一步。
ApiDetail.vue PDD API 详情抽屉：请求参数、请求头、返回字段（含来源指标），可进入编辑配置、调试、文档和版本管理。
SearchResults.vue 资产表格：点击行打开详情（模型 → ModelDetail，字段 → 所在模型并定位字段，标签 → TagDetail，API → ApiDetail），行内主操作、申请权限和收藏，共享收藏和贴底分页；全局搜索时显示可清除的关键词。
DomainTree.vue 业务域 → 数据域两级树：选中、计数、折叠；可编辑时新建业务域 / 数据域和删除（数据领域页用）。
CatalogTree.vue 标签目录浏览树：业务域分组标题 → 数据域文件夹（模型数）→ 模型叶子（标签徽标、来源异常标红），可筛选（筛选时仍可收起），无横向滚动。
ModelView.vue 模型内容：数据阅览（列头悬停弹窗看字段描述、关联标签，可从字段新建标签）、字段（来源新增 / 删除 / 改类型的字段标出）、标签、血缘（可按字段过滤）。
ModelDetail.vue 模型详情抽屉，来源异常时顶部显示变更明细、暂停的标签、受影响下游和通知对象，可确认变更或归档；内容复用 ModelView，点击标签叠加 TagDetail。
TagDetail.vue 标签详情抽屉：来源异常时提示暂停原因；口径、计算规则、来源模型、血缘、版本，按状态提供提交审核 / 发布 / 停用 / 重新启用。
TaskList.vue 任务列表 + 右侧 TaskLog，任务中心、标签计算、历史与任务共用。
TaskLog.vue 深色执行日志面板：时间、级别、内容逐行，WARN / ERROR 着色，运行中持续追加。
ApprovalFlow.vue 审批流程抽屉：申请信息、数据等级与审批规则、纵向节点（已完成、处理中、驳回、撤回、未执行）。
ApprovalRule.vue 权限申请页、导出页侧栏：按等级和是否明文显示本次审批链与 F1～F4 规则对照。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 以表格展示申请状态、处理意见和批准后的下载，分页贴底；点击申请名称打开 ApprovalFlow；按审批链逐级通过，状态下显示当前节点，任一级驳回即结束。已通过的权限申请显示到期日并可续期（重新审批，从原到期日顺延）。记录存于 pda.mock.v3。

## shell/ 应用外壳，仅 App.vue 使用
ModuleSwitch.vue 顶栏浅色图标条模块切换：模块为圆形图标按钮，选中模块展开成「图标 + 代码」靛蓝胶囊，悬停显示深色模块名气泡；只列已启用模块。
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
Status.vue 查询实际 Go 模块的健康状态。

[PROTOCOL]: Update this header on change, then check AGENTS.md
