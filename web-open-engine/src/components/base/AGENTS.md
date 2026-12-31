# src/components/base/
> L2 | Parent: ../AGENTS.md

Pager.vue 分页条：总数、页码、上下页和每页条数，位于所在面板底部。
StatusTag.vue 按语义着色、带图标的圆角状态标签（进行中类统一天蓝色，页面内手写状态标签沿用同一配色）。
UserCell.vue 首字头像加名称。
EmptyState.vue 拒绝访问时随明暗偏好显示 Semi 插画和授权联系人。列表、申请记录、资产检索和标签目录筛选无结果时提供「清空筛选」。
FormDialog.vue 在视口居中显示原生表单。PDG 与 PDS 复用提交和取消逻辑。
forms.css 定义表单、弹窗宽度、操作栏和标记。保留搜索框独立样式。
VanishingInput.vue 顶栏与资产筛选使用单行搜索。live 支持表单内筛选、清空与 Esc。AI小数用 multiline 发送多行问题。v-model 保存草稿。submit 返回去掉两端空白的文本。focus() 聚焦输入框。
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

canvasGeometry.js 换算视口与画布坐标，按焦点缩放。为 PDG 与 PDT 检查重复连线和环路。
canvasViewport.js 提供平移、缩放、适配和定位。画布各自决定布局与坐标存储。
[PROTOCOL]: Update this header on change, then check AGENTS.md
