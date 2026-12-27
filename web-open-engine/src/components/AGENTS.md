# src/components/
> L3 | Parent: ../AGENTS.md

## base/ Semi 风格基础组件，main.js 全局注册
Pager.vue 分页条：总数、页码、上下页和每页条数，位于所在面板底部。
StatusTag.vue 按语义着色、带图标的圆角状态标签（进行中类统一天蓝色，页面内手写状态标签沿用同一配色）。
UserCell.vue 首字头像加名称。
EmptyState.vue 空状态插画、说明和下一步提示；列表、申请记录、资产检索和标签目录筛选无结果时提供「清空筛选」。
VanishingInput.vue 消散式搜索框：占位文字轮换，提交时文字化为粒子散开。
Drawer.vue 右侧抽屉外框：标题、图标、元信息、可滚动内容和底部操作，Esc 或遮罩关闭。
dropdown/ Dropdown 点击展开，点外部或按 Esc 关闭，方向键移动。closeOnLeave 可启用鼠标移出收起。DropdownItem 提供选中、禁用提示和危险项，DropdownDivider 分隔菜单项。
ContextMenu.vue 右键菜单：在鼠标位置打开、贴边收回视口，菜单项复用 DropdownItem。
SearchSelect.vue 带搜索的下拉选择：输入过滤、键盘选择、可清除，选项可带头像（非全局注册，按需导入）。

## layout/ 页面骨架，main.js 全局注册
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 提供查询页、数据领域、API 列表和标签目录共用的左侧面板两栏布局：展开时不显示标题文字，顶行为 head 插槽（搜索框等）+ 操作按钮，「收起」固定在面板底部（与左侧导航的「收起侧栏」对齐）；面板贴底并可收起为窄条（不显示标题，只留计数和底部展开按钮）。
ResultDock.vue 提供查询页共用的结果窗口：桌面端固定在底部，可拖动、收起和最大化；窄屏排在内容之后。
InfoTip.vue 用叹号收起辅助说明。悬停、聚焦或点击打开顶层气泡，Esc 关闭。

## business/ 业务组件，页面按需导入
DataList.vue 按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、操作收纳和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
SourceExplorer.vue 数据源浏览小窗：数据源列表 → 该源的数据模型 → DDL（可复制）/ 数据阅览（含标签列）/ 下游依赖 / 指标；新增数据源后自动打开。
ApiDetail.vue 展示 API ID、关联条件、嵌套参数路径、映射、返回结构和错误码。提供编辑、调试、订阅和文档入口。
ApiEditor.vue 配置标签、模型和 SQL 来源。每个关联独立编辑多组 ON 条件。请求页预览 POST JSON，返回页预览分页和输出。保存草稿或上线前校验各页配置。
ApiParamRows.vue 在 ApiEditor 请求表中递归渲染对象与对象数组。编辑每层参数的类型、可为空、说明和映射，支持折叠、增删子参数和选择数组元素类型。
ApiDebug.vue API 调试弹窗：自动填入全局 API Key、apiId 和默认参数（POST JSON / GET 参数表），发送后显示标准输出、code 与耗时，可复制 curl；未建 Key、未上线、未订阅时给出提示与入口。
ApiKeyDialog.vue 全局 API Key 弹窗：创建、脱敏显示、复制、重新生成（旧 Key 失效）。
SearchResults.vue 资产表格：点击行打开详情（模型 → ModelDetail，字段 → 所在模型并定位字段，标签 → TagDetail，API → ApiDetail），行内主操作、申请权限和收藏，共享收藏和贴底分页；全局搜索时显示可清除的关键词。
DomainTree.vue 业务域 → 多级文件夹树（最多 5 层）：选中、计数、折叠（点文字也可展开 / 收起）；可编辑时悬停「+」新建下级、「⋯」或右键打开菜单：更名 / 移动到… / 新建下级文件夹 / 删除（有内容时置灰并提示先移走）（数据领域页用）。
CatalogTree.vue 标签目录浏览树：业务域分组标题 → 多级文件夹（按层缩进，含下级的模型数）→ 模型叶子（标签徽标、来源异常标红），可筛选（筛选时仍可收起），点文字也可展开 / 收起，无横向滚动。
ModelView.vue 模型内容：数据阅览（字段列后附加标签列，按标签定义算出值；列头悬停弹窗看字段描述、关联标签，可从字段新建标签）、字段（来源新增 / 删除 / 改类型的字段标出）、标签、血缘（可按字段过滤）。
ModelDetail.vue 模型详情抽屉，来源异常时顶部显示变更明细、暂停的标签、受影响下游和通知对象，可确认变更或归档；内容复用 ModelView，点击标签叠加 TagDetail。
TagEditor.vue 新建 / 编辑标签弹窗：挂载模型必填；可视化新建（关联模型与关联键、标签函数、字段、粒度、逐条添加的过滤条件）或 SQL 新建（单函数 / 关联其他表模板）；右侧高亮生成的 SQL 和样例预览。模型、标签目录、数据领域、标签定义都用它，不再跳转。
TagDetail.vue 标签详情抽屉：「编辑定义」打开 TagEditor；来源异常时提示暂停原因；口径、计算规则、来源模型、血缘、版本，按状态提供提交审核 / 发布 / 停用 / 重新启用。
QueryTree.vue 即席查询文件夹导航：最多 3 层文件夹，查询任务为叶子；悬停「+」新建查询，右键新建查询 / 新建子文件夹 / 更名 / 删除（有内容置灰）。
CodeBlock.vue 统一渲染只读 SQL、JSON 和编辑器着色层。
highlightJson.js 转义 JSON 原文并标记键、字符串、数字与字面量。
SqlEditor.vue SQL 和 JSON 编辑器：行号、关键字 / 函数 / 字符串 / 数字 / 注释着色，Tab 缩进，Ctrl + Enter 运行，可只读。
TaskList.vue 任务列表 + 右侧 TaskLog，任务中心、标签定义里的标签计算页签、历史与任务共用。
TaskLog.vue 深色执行日志面板：时间、级别、内容逐行，WARN / ERROR 着色，运行中持续追加；也可直接传入日志行（查询日志）。
ApprovalFlow.vue 审批流程抽屉：申请信息、数据等级与审批规则、纵向节点（已完成、处理中、驳回、撤回、未执行）。
ApprovalRule.vue 权限申请页、导出页侧栏：按等级和是否明文显示本次审批链与 F1～F4 规则对照。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 以表格展示申请状态、处理意见和批准后的下载，分页贴底；点击申请名称打开 ApprovalFlow；按审批链逐级通过，状态下显示当前节点，任一级驳回即结束。已通过的权限申请显示到期日并可续期（重新审批，从原到期日顺延）。记录存于 pda.mock.v3。

## shell/ 应用外壳，仅 App.vue 使用
ModuleSwitch.vue 顶栏浅色图标条模块切换：模块为圆形图标按钮，选中模块展开成「图标 + 代码」靛蓝胶囊，悬停显示深色模块名气泡；只列已启用模块。
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
Status.vue 查询实际 Go 模块的健康状态。

[PROTOCOL]: Update this header on change, then check AGENTS.md
