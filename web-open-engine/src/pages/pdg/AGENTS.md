# src/pages/pdg/
> L2 | Parent: ../AGENTS.md

App.vue 按路由加载四个页面。开发、查询、运维通过 ProjectFrame 共用当前项目。未选项目时返回列表。

- projects.vue 查询、分页、新建、编辑和删除项目。进入项目时切换当前会话。
- development.vue 挂载 Studio。目录、画布和任务编辑器共用工作区。
- projectQuery.vue 挂载 ProjectQuery。项目查询与开发内容分开保存。
- operations.vue 挂载 Operations。展示周期任务、模拟实例和基线。
- studio/ 承载项目会话、领域逻辑和页面组件。详见 studio/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
