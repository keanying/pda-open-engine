# src/pages/pdg/
> L2 | Parent: ../AGENTS.md

App.vue 按路由加载三个页面。各页通过 ProjectFrame 加载当前环境的工作区。共享环境切换和上线审批。旧项目入口跳到数据开发。

- development.vue 挂载 Studio。目录、画布和任务编辑器共用工作区。
- baselines.vue 挂载 Baselines。配置每日保障时间与页面告警。
- operations.vue 挂载 Operations。展示周期任务、服务端运行实例和基线。
共享功能见 ../../modules/pdg/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
