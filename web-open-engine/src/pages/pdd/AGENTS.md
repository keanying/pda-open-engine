# src/pages/pdd/
> L2 | Parent: ../AGENTS.md

新建 / 编辑 API 在 API 目录的 ApiEditor 弹窗完成，原六步流程页（source、request、api、nested、response、debug、release）已删除，旧链接经 aliases 跳到 endpoints。
endpoints.vue 按 ID 归组并恢复草稿。透传 PDQ 快照和选列。服务目录按三级树筛选。收起后保留入口。普通 API 的配置、详情和调试按需打开。分环境读取草稿和线上版本。确认发布、下线和删除。指标 API 独立发布和授权。
subscriptions.vue 按上线版本订阅。接口按名称、路径或 ID 检索和翻页。切换订阅范围时回到首页。指标订阅使用 MetricWorkbench。
governance.vue 用 DataList 展示当前环境的治理策略。
monitoring.vue 通过 MetricHistory 查询普通和指标接口调用。通过 DataList 展示个人调试记录。
documentation.vue 文档与页头按工作区宽度对齐。选取上线版本后用 ApiContract 分项展示。下载 OpenAPI 时保留嵌套参数、必填字段和所选输出列。支持打开调试。

[PROTOCOL]: Update this header on change, then check AGENTS.md
