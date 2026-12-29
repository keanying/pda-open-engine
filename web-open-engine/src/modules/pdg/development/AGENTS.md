# development/
> L2 | Parent: ../AGENTS.md

Studio.vue 组合目录、页签、画布与运行栏。顶部运行、快捷键和画布共用当前选区。注册提交与撤销。右键批量关闭页签。
DevTree.vue 在文件列表和工作流菜单中显示图标。提供检索、新建、拖放和右键菜单。按占锁状态限制重命名、移动和删除。保存后展开父级并定位条目。
EntryDialog.vue 创建和删除条目。新建工作流显示专属标识。用当前账号生成任务文件头。创建后固定任务类型、引擎和运行模式。
EntryChange.vue 为开发和查询目录分别呈现改名或移动表单。校验通过后把条目交给调用方保存。
LockBar.vue 展示占锁人和时间。提供抢锁确认、释放、上游选择与流作业入口。
TaskChoices.vue 用带图标的单选组选择任务类型或 SQL 引擎。支持键盘切换。
design.js 区分工作流与任务。根据画布选区返回运行范围和按钮文案。返回图标和可读名称。校验改名和移动目标。保留条目标识。按子树高度限制开发目录最多五层。计算工作流分组、排布、连线和节点。

[PROTOCOL]: Update this header on change, then check AGENTS.md
