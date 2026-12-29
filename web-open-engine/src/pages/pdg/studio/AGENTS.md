# src/pages/pdg/studio/
> L2 | Parent: ../AGENTS.md

## 工作区会话

- ProjectFrame.vue 按环境挂载工作区和上线入口。离开模块停止查询运行状态。
- EnvironmentBar.vue 向顶栏挂载环境选择和上线入口。切换前保存草稿并交还锁。
- client.js 经 api.js 访问工作区、锁、上线单、执行与 JAR。请求携带操作环境。
- session.js 读取工作区快照。按角色和锁保护提交、撤销与冲突恢复。导出时保留程序包原文。
- leases.js 按窗口领取、续约、抢占和释放。令牌只驻留内存。
- rebase.js 按对象合并独立修改。同一对象冲突时停止提交并保留草稿。
- cache.js 按账号和环境将开发草稿写入 IndexedDB。标签页各自保存撤销记录。
- history.js 记录修改前后的对象和原序号。连续输入合并为一次撤销。
- tabs.js 按环境和账号记忆页签。支持按方向批量关闭。运维、任务和字段链接可定位文档。
- Modal.vue 在原生 dialog 中提供居中表单和确认操作。
- Notice.vue 显示当前工作区的成功或失败提示。
- studio.css 定义工作区、滚动表格、窄窗口工具栏与表单样式。

## 上线审批

- ReleaseCenter.vue 切换打包、差异与审批轨迹。按角色和环境开放操作。
- ReleasePicker.vue 搜索工作流和任务。自动选择成员与上游，允许沿用目标版本。
- packaging.js 计算本地勾选范围和逐行差异。最终清单由服务端预检生成。
- ReleaseDiff.vue 并排显示目标版和上线版。按对象查看代码、配置与本地 JAR 摘要。

## 开发与依赖

- Studio.vue 组合目录、页签、画布与运行栏。注册提交、运行和撤销。右键批量关闭页签。
- LockBar.vue 展示占锁人和时间。提供抢锁确认、释放、上游选择与流作业入口。
- Dock.vue 渲染左右栏和底部收展按钮。首次进入默认展开目录。仅点击切换，分别记住开合状态。
- DevTree.vue 在文件列表和工作流菜单中显示图标。提供检索、新建、拖放和右键菜单。按占锁状态限制重命名、移动和删除。保存后展开父级并定位条目。
- EntryDialog.vue 创建和删除条目。新建工作流显示专属标识。用当前账号生成任务文件头。创建后固定任务类型、引擎和运行模式。
- EntryChange.vue 为开发和查询目录分别呈现改名或移动表单。校验通过后把条目交给调用方保存。
- TaskChoices.vue 用带图标的单选组选择任务类型或 SQL 引擎。支持键盘切换。
- design.js 按节点集合区分工作流与任务，返回图标和可读名称。校验改名和移动目标。保留条目标识。按子树高度限制开发目录最多五层。计算工作流分组、排布、连线和节点。
- FlowCanvas.vue 在空画布显示工作流图标。添加节点后显示各自的任务图标。写入画布变更。只读时允许浏览和定位。将改名和移动交给工作区。
- graph.js 计算依赖层级、泳道几何、分组边界和折叠投影。拒绝循环依赖。
- links.js 按端口路由折线和曲线。计算层级标签及普通工作流转置。
- viewGraph.js 生成卡片、外框和路径。按任务去重统计上游和下游。拖动预览不改变源数据。
- viewport.js 在视口和工作流坐标间转换。缩放与平移独立于开发提交。
- gestures.js 将点击、拖放、连线和框选转为画布操作。只读时禁止写入。
- canvas.css 提供画布网格、状态、连线、空工作流图标尺寸和窄窗口工具栏。

## 任务与脚本

- tasks.js 为 SQL、Python 和 Shell 生成带文件头的模板。映射任务类型与 SQL 引擎到图标。定义流批模式和 JAR 校验。
- TaskIcon.vue 通过 entryIcon 选择同源 SVG 符号。新建入口用 workflow 显式指定工作流。
- task-icons.svg 收录 workflow_logo.zip 的工作流图标和 task_icon.zip 的七个任务图标。保留原始路径和颜色。
- TaskEditor.vue 在代码、元数据和调度依赖间切换。
- CodeEditor.vue 按锁切换编辑和只读。同步原文并显示快捷键。长行可横向滚动。格式化只提交正文，保留解释器声明和文件头。
- codeView.js 用共享 editorSetup 创建 CodeMirror 实例。按任务类型加载语言。
- formatter.js 在 Worker 内按语言调用 SQL、Python 或 Shell 格式化器。
- JarEditor.vue 按锁编辑程序包地址、入口类和参数。上传到开发端。下载时按当前环境核对任务引用。
- StreamDialog.vue 展示 Oceanus 绑定和回执。分离离线检查、查态与启停操作。
- TaskMeta.vue 展示 DDL、字段血缘和质量规则。调度依赖按图标区分所属工作流及上下游任务。支持跨任务定位。
- lineage.js 从案例表查找规则。直接依赖始终从当前工作流计算。
- Parameters.vue 在右侧 Dock 交替着色。只读时禁用输入。DatePicker 选择固定时间到秒。保留相对时间、预览和错误提示。
- parameters.js 校验各行名称和时间参数。转换输入类型和环境变量。
- timeParams.js 解析固定时间、T 偏移和业务日表达式。仅用于界面预览和数仓字段模拟。固定值不做时区换算。

## 查询、运行与运维

- ProjectQuery.vue 通过 PDQ 运行只读查询，提供日志、分页、停止与独立历史。导入表可显式选择数仓字段模拟。
- QueryNav.vue 展示文件夹和数据表。分别打开查询改名、移动弹窗。支持插入字段与创建预览查询。
- queryFiles.js 按工作区恢复查询草稿、历史和标签。接收已校验的改名与移动结果。显式保存检查查询版本。
- queryData.js 展开业务日期和参数。按工作区列定义生成样例数据。
- plan.js 从服务端节点终态推导进度、状态和实例明细。合并当天基线摘要。
- run.js 启动、取消和跟踪服务端实例。保留旧版历史。基线排除草稿、局部和其他模式。
- RunBar.vue 展示实例进度。点击打开 TaskLog 日志弹窗。支持停止和定位运行对象。
- schedule.js 筛选周期对象。排除包含实时节点的工作流，生成和校验五段 Cron。
- ScheduleDialog.vue 用 DatePicker 选择运行时间和生效区间。编辑周期、重试和并发设置。保存前检查开发内容。
- Operations.vue 按角色启用调度编辑。显示调度对象图标。编辑周期任务，检索实例并定位任务。展示执行模式、节点日志和停止入口。基线监控复用 Baselines。
- Baselines.vue 展示基线、保障对象图标与告警。按角色启停规则并记录本次告警确认。
- BaselineDialog.vue 按名称和表名搜索保障对象。选择每日保障时分、负责人和告警规则。保存到运维版本。
- baseline.js 校验基线。按服务时区、服务时间和当前模式的完整提交实例判断状态与告警。

[PROTOCOL]: Update this header on change, then check AGENTS.md
