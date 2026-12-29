# workflow/
> L2 | Parent: ../AGENTS.md

FlowCanvas.vue 显示工作流和任务图标。写入画布变更。只读时允许浏览和定位。向 Studio 提供选中任务 ID 快照。底栏和右键菜单发出运行选中事件。将改名和移动交给工作区。
graph.js 计算依赖层级、泳道几何、分组边界和折叠投影。拒绝循环依赖。
gestures.js 将点击、拖放、连线和框选转为画布操作。只读时禁止写入。
links.js 按端口路由折线和曲线。计算层级标签及普通工作流转置。
viewGraph.js 生成卡片、外框和路径。按任务去重统计上游和下游。拖动预览不改变源数据。
viewport.js 在视口和工作流坐标间转换。缩放与平移独立于开发提交。
canvas.css 提供画布网格、状态、连线、空工作流图标尺寸和窄窗口工具栏。

[PROTOCOL]: Update this header on change, then check AGENTS.md
