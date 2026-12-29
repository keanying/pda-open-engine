# workflow/
> L2 | Parent: ../AGENTS.md

FlowCanvas.vue 在同一画布编辑任务与子工作流。支持目录拖放、定位、选区运行和进入子工作流。标记失效引用和跳过的空节点。
inspection.js 按目标或工作区检查节点、连线、分组和跨层引用。生成修复候选，保留源文档。
references.js 统一节点标识。过滤直接和间接成员。检查工作流循环引用，定位重复执行的两张画布。按实例快照还原任务范围。
graph.js 按任务或工作流标识计算依赖层级、泳道几何、分组边界和折叠投影。拒绝循环依赖。投影时按标识去重。
gestures.js 区分点击进入、拖放、连线和框选。只读时禁止写入。
links.js 按混合节点端口路由折线和曲线。计算层级标签及普通工作流转置。
viewGraph.js 生成卡片、外框和路径。按节点去重统计邻居。汇总子工作流进度并标记空节点。拖动预览不改变源数据。
viewport.js 在视口和工作流坐标间转换。缩放与平移独立于开发提交。
canvas.css 提供子工作流卡片、画布网格、状态、连线、空工作流图标尺寸和窄窗口工具栏。

[PROTOCOL]: Update this header on change, then check AGENTS.md
