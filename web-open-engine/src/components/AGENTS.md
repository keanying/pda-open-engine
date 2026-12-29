# src/components/
> L3 | Parent: ../AGENTS.md

## base/ 基础组件和浮层定位
Pager.vue 分页条：总数、页码、上下页和每页条数，位于所在面板底部。
StatusTag.vue 按语义着色、带图标的圆角状态标签（进行中类统一天蓝色，页面内手写状态标签沿用同一配色）。
UserCell.vue 首字头像加名称。
EmptyState.vue 空状态插画、说明和下一步提示；列表、申请记录、资产检索和标签目录筛选无结果时提供「清空筛选」。
VanishingInput.vue 顶栏与资产筛选使用单行搜索。AI小数用 multiline 发送多行问题。v-model 保存草稿。submit 返回去掉两端空白的文本。focus() 聚焦输入框。
Drawer.vue 提供右侧抽屉。标题、内容与底部操作分别适配可用高度。Esc 或遮罩关闭。
PopupPanel.vue 将浮层挂在当前对话框或页面顶层。随视口和控件尺寸变化重排。外部交互与 Esc 关闭。
SelectPanel.vue 读取 v-choice 控件的选项和分组。过滤长列表，方向键跳过禁用项，确认后触发原生值变更。
DatePicker.vue 选择日期、时间和日期时间。校验键入格式与范围。日期点选生效，时间需确认。
CalendarGrid.vue 渲染周一开始的六周日历。支持切换年月和方向键选日。
TimeColumns.vue 显示时、分和可选的秒。滚动至当前值，按列调整时间。
calendar.js 校验本地时间字符串。为日历和 PDG 预览提供日期运算和时间分量。
floating.js 按触发点和视口限制浮层尺寸。positionPopup 决定菜单方向。positionTip 让提示靠边时翻转并对齐箭头。
dropdown/ Dropdown 在顶层展开菜单。响应窗口缩放、方向键、焦点移出、外部点击和 Esc。closeOnLeave 启用移出收起。DropdownItem 用 v-tip 说明禁用原因。DropdownDivider 分隔选项。
ContextMenu.vue 在鼠标位置展开右键菜单。窗口缩放时重新定位。复用 DropdownItem。
SearchSelect.vue 为字符串列表启用 v-choice 搜索。支持人员头像和清除。

## layout/ 页面骨架，main.js 全局注册
PageHeader.vue 提供无卡片的统一页头：标题、提示图标中的说明和右侧操作。
SideLayout.vue 为查询、数据领域、API 和标签目录提供分栏。左侧面板放置 head 和 actions 插槽。底部圆角按钮与主侧栏对齐。收起后保留计数和展开按钮。
ResultDock.vue 在父栏内收起、拖动和最大化结果窗口。标题插槽容纳页签。reveal 展开窗口，让输出进入视口。
InfoTip.vue 用叹号收起较长的说明。点击固定，Esc 关闭。与 v-tip 共用 float-tip 样式和 positionTip 定位。

## business/ 业务组件，页面按需导入
DataList.vue 按列定义渲染 Semi 风格列表：状态标签、头像、空状态、贴底分页、与下拉菜单共用 dd-menu 的行操作和确认；名称点击、新增和行操作（onAction）可由父组件接管，可按 scope 限定行、覆盖弹窗下拉选项（options）和单元格展示（display）、高亮当前行（active）、名称后红色异常标记（flagFor）、按行给出操作（actionsFor）、隐藏新增按钮（creatable）、在工具栏插槽加按钮；标签定义页接收「从字段新建标签」的预填。
SourceExplorer.vue 分列展示数据源、模型和内容。窄窗口改用选择框。切换数据源或模型后默认打开数据阅览。其余页签依次为 DDL、下游依赖、标签。suspended 在查看详情时保留选中项和页签。
ApiDetail.vue 展示 API ID、关联条件、嵌套参数路径、映射、返回结构和错误码。提供编辑、调试、订阅和文档入口。
ApiEditor.vue 配置标签、模型和 SQL 来源。每个关联独立编辑多组 ON 条件。请求页预览 POST JSON，返回页预览分页和输出。自定义 SQL 自动保存到本地。保存草稿或上线前校验各页配置。 窄屏和矮屏允许表单整体滚动，保留底部操作。
ApiParamRows.vue 在 ApiEditor 请求表中递归渲染对象与对象数组。编辑每层参数的类型、可为空、说明和映射，支持折叠、增删子参数和选择数组元素类型。
ApiDebug.vue 将全局 Key 写入 xpftkey 请求头。GET 查询参数或 POST JSON 包含 apiId。支持发送模拟请求、复制 curl，展示响应与耗时。窄屏将响应移到请求下方。
ApiKeyDialog.vue 供 API 目录和订阅管理共用。InfoTip 收起调用说明。密钥支持创建、显示、隐藏、复制和确认重新生成。
SearchResults.vue 资产表格：点击行打开详情（模型 → ModelDetail，字段 → 所在模型并定位字段，标签 → TagDetail，API → ApiDetail），行内主操作、申请权限和收藏，共享收藏和贴底分页；全局搜索时显示可清除的关键词。 窄屏将操作排在资产名下方。
DomainTree.vue 业务域 → 多级文件夹树（最多 5 层）：选中、计数、折叠（点文字也可展开 / 收起）；可编辑时悬停「+」新建下级、「⋯」或右键打开菜单：更名 / 移动到… / 新建下级文件夹 / 删除（有内容时置灰并提示先移走）（数据领域页用）。
CatalogTree.vue 标签目录浏览树：业务域分组标题 → 多级文件夹（按层缩进，含下级的模型数）→ 模型叶子（标签徽标、来源异常标红），可筛选（筛选时仍可收起），点文字也可展开 / 收起，无横向滚动。
ModelView.vue 展示数据阅览、字段变更、标签和字段血缘。样例数据追加标签计算列。modelServices 提供当前模型的下游服务。悬停列头时按视口定位字段说明和关联标签。支持从字段新建标签。
ModelDetail.vue 模型详情抽屉，来源异常时顶部显示变更明细、暂停的标签、受影响下游和通知对象，可确认变更或归档；内容复用 ModelView，点击标签叠加 TagDetail。
TagEditor.vue 新建或编辑标签时必须指定挂载模型。显示传入模型的划分状态。关联模型只列出已确认项。可视化新建（关联模型与关联键、标签函数、字段、粒度、逐条添加的过滤条件）或 SQL 新建（单函数 / 关联其他表模板）；展示 SQL 高亮和样例预览。SQL 模式可恢复本地表单草稿。窄屏预览移到表单下方。模型、标签目录、数据领域、标签定义都用它，不再跳转。
TagDetail.vue 标签详情抽屉：「编辑定义」打开 TagEditor；来源异常时提示暂停原因；口径、计算规则、来源模型、血缘、版本，按状态提供提交审核 / 发布 / 停用 / 重新启用。
QueryTree.vue 即席查询文件夹导航：最多 3 层文件夹，查询任务为叶子；悬停「+」新建查询，右键新建查询 / 新建子文件夹 / 更名 / 删除（有内容置灰）。新建和更名时支持保存快捷键。
QueryAssistant.vue 向本地 assist 提交需求与当前语句。用 QueryEditor 直接更新和撤销，通知父页清除旧结果。切换文件隔离对话。
QueryResults.vue 为即席查询和历史详情按需读取快照页。忽略过时回包，限制复制范围。复制字段名、列值、单元格和整行的图标共用 v-tip.top。copyPage 复制本页和表头。
CopyButton.vue 用 hint 展示复制范围。text 接收文本或取值函数。日志、DDL、API ID、密钥和请求示例共用。
resultCopy.js 将表格数据转为 TSV。writeClipboard 写入剪贴板。useCopyFeedback 只显示最近一次操作的结果，切页或卸载时清除。
CodeBlock.vue 统一渲染只读 SQL、JSON 和编辑器着色层。展示 SQL 时按需加载词表。按 data-language 限定 SQL 函数使用斜体。
highlightJson.js 转义 JSON 原文并标记键、字符串、数字与字面量。
sqlLanguage.js 按 PDQ 词表生成着色区间。CodeMirror 和 CodeBlock 共用词法规则。计算候选项与替换范围。statementAt 跳过引号与注释内的分号，按正文光标定位语句。
sqlTools.js 合并并发词表请求。把待格式化的 SQL 发给 PDQ。
SqlEditor.vue 同步输入、行号与着色层。服务于标签和 API 表单以及查询历史的只读预览。
QueryEditor.vue 在即席查询中同步完整文件。向运行和 AI小数提供正文偏移。格式化前后检查原文。
querySQL.js 把词法区间映射为编辑器高亮。按 PDQ 词表补全关键字和函数。
editorSetup.js 组合 CodeMirror 选区、文件头、主题与状态栏。页面负责保存和运行。
editorSelection.js 按屏幕坐标框选。支持多光标、同词选择和按行拆分。
editorHeader.js 折叠文件头，按 Tab 切换手填项。回车续写记录。全选替换保留原注释。
editor.css 统一代码中文字宽与查找面板样式。
EditorShortcuts.vue 从状态栏打开快捷键说明。即席查询另列出 SQL 补全键。
ScriptDraftStatus.vue 显示 SQL 本地草稿状态。支持立即保存、重试和二次确认放弃。
TaskList.vue 任务列表 + 右侧 TaskLog，任务中心、标签定义里的标签计算页签、历史与任务共用。
TaskLog.vue 每条日志单行显示时间、级别和正文。长行在内容区横向滚动，标题与复制按钮保持原位。CopyButton 按点击时的日志内容复制。新增日志时自动滚动。embedded 模式隐藏独立窗口控件。PDG RunBar 传入本次服务端运行日志。
ApprovalFlow.vue 审批流程抽屉：申请信息、数据等级与审批规则、纵向节点（已完成、处理中、驳回、撤回、未执行）。
ApprovalRule.vue 权限申请页、导出页侧栏：按等级和是否明文显示本次审批链与 F1～F4 规则对照。
Conditions.vue 共享模型、标签和可视化查询的条件组。
Records.vue 以表格展示申请状态、处理意见和批准后的下载，分页贴底；点击申请名称打开 ApprovalFlow；按审批链逐级通过，状态下显示当前节点，任一级驳回即结束。已通过的权限申请显示到期日并可续期（重新审批，从原到期日顺延）。记录存于 pda.mock.v3。

## shell/ 应用外壳

Platform.vue 从模块入口恢复统一会话。按模式登录，成功后挂载 App.vue。
ModuleIcon.vue 为顶栏和抽屉映射模块图标。PDA 和业务模块共用本地图标字体族。PDK 沿用 Font Awesome。
ModuleSwitch.vue 用 ModuleIcon 展示已启用模块。选中项显示图标和代码。v-tip 在悬停和键盘聚焦时显示模块名。
Actions.vue 处理跨模块跳转、查询预览、草稿和头像记录弹窗。
Status.vue 通过 store/health.js 检查服务。顶栏心跳反映异常。悬停或聚焦时显示模块详情与刷新入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
