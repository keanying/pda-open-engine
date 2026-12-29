# modules/
> L2 | Parent: ../AGENTS.md

pda/ 平台资产搜索与结果操作。
pdd/ API 编辑、调试、凭据和详情。
pdg/ 工作区、数据开发、环境对比、打包、查询和运维。
pds/ 按角色与环境展示上线单审批和发布操作。
pdq/ 即席编辑、AI 辅助、查询历史与结果。
pdt/ 数据域、目录树、模型、数据源和标签。

路由入口放在 pages/。PDS 权限页面复用 components/approval 的审批组件。
只将模块专用的视图和逻辑放在本层。共享状态由 store/ 提供。

[PROTOCOL]: Update this header on change, then check AGENTS.md
