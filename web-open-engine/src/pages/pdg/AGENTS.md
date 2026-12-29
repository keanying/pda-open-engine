# src/pages/pdg/
> L2 | Parent: ../AGENTS.md

App.vue 按路由加载四个页面。四页通过 ProjectFrame 加载选定环境的工作区。共享环境切换和上线审批。旧项目入口跳到数据开发。

- development.vue 挂载 Studio。目录、画布和任务编辑器共用工作区。
- projectQuery.vue 挂载 ProjectQuery。从开发目录标题旁的终端图标进入。仅开发端的开发人员能进入，查询与开发内容分开保存。
- baselines.vue 挂载 Baselines。配置每日保障时间与页面告警。
- operations.vue 挂载 Operations。展示周期任务、服务端运行实例和基线。
- studio/ 承载锁、草稿、依赖、发布与执行界面。详见 studio/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
