# src/pages/pdg/studio/
> L2 | Parent: ../AGENTS.md

## 项目会话

- ProjectFrame.vue 加载当前项目。项目切换完成后挂载页面。
- client.js 经 api.js 请求项目、元数据与 JAR。路径使用运行时前缀。
- session.js 管理当前快照、开发草稿和显式提交。查询与运维共用项目身份。
- cache.js 用 IndexedDB 储存开发草稿。标签页各自保存撤销记录。
- history.js 记录修改前后的对象和原序号。连续输入合并为一次撤销。
- tabs.js 按项目记忆标签。运维、任务和字段链接可定位文档。
- Modal.vue 在原生 dialog 中提供居中表单和确认操作。
- Notice.vue 显示当前项目的成功或失败提示。
- studio.css 定义工作区、滚动表格和项目表单样式。

## 开发与依赖

- Studio.vue 组合目录、标签、画布、参数和调度。注册提交、运行与撤销快捷键。
- DevTree.vue 组织开发目录。支持检索、拖放、固定和右键菜单。
- EntryDialog.vue 编辑目录、工作流和任务。统一更新引用与新 SQL 文件头。
- design.js 生成目录行并执行嵌套分组、排布、连线删除与节点添加。
- FlowCanvas.vue 从任务与工作流生成交互画布。操作完成时写入项目草稿。
- graph.js 计算依赖层级、泳道几何、分组边界和折叠投影。拒绝循环依赖。
- links.js 按端口路由折线和曲线。计算层级标签及普通工作流转置。
- viewGraph.js 生成卡片、外框和路径。按任务去重统计上游和下游。拖动预览不改变源数据。
- viewport.js 在视口和工作流坐标间转换。缩放与平移独立于项目提交。
- gestures.js 将点击、拖放、连线和框选转为画布操作。
- canvas.css 提供画布网格、状态、连线和窄窗口工具栏。

## 任务与脚本

- tasks.js 定义任务类型、模板、流批模式和 JAR 校验。
- TaskEditor.vue 在代码、元数据和调度依赖间切换。
- CodeEditor.vue 同步编辑文本。控制格式化线程和 SQL 文件头保留。
- codeView.js 创建 CodeMirror 实例。按语言加载语法。SQL 文件头复用平台字段位置和变更记录格式。
- formatter.js 在 Worker 内按语言调用 SQL、Python 或 Shell 格式化器。
- JarEditor.vue 编辑程序包地址、入口类和参数。经项目服务上传下载。
- TaskMeta.vue 展示 DDL、字段血缘、质量规则和调度依赖。支持跨任务定位。
- lineage.js 从案例表查找规则。直接依赖始终从当前工作流计算。
- Parameters.vue 编辑参数面板。按剩余宽度切换固定和浮层。
- parameters.js 共享参数名称校验、输入类型和环境变量转换。

## 查询、运行与运维

- ProjectQuery.vue 将选中或完整 SQL 交给平台只读样例查询器。结果和历史可切换。
- QueryNav.vue 独立展示文件夹和数据表。支持插入字段与创建预览查询。
- queryFiles.js 按项目恢复查询草稿、历史和标签。显式保存检查查询版本。
- queryData.js 展开业务日期和参数。按项目列定义生成样例数据。
- plan.js 排出拓扑顺序，限制模拟并发，传播错误或停止状态。
- run.js 分项目维护模拟运行。结束时写入运维实例。
- RunBar.vue 汇总实例各状态。提供停止和返回运行对象入口。
- schedule.js 筛选周期对象。生成和校验五段 Cron。
- ScheduleDialog.vue 编辑周期、时间、重试和并发设置。保存前检查开发内容。
- Operations.vue 编辑周期任务和基线。提供运行实例检索、明细和任务定位。

[PROTOCOL]: Update this header on change, then check AGENTS.md
