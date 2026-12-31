# src/pages/pdd/
> L2 | Parent: ../AGENTS.md

新建 / 编辑 API 在 API 目录的 ApiEditor 弹窗完成，原六步流程页（source、request、api、nested、response、debug、release）已删除，旧链接经 aliases 跳到 endpoints。
endpoints.vue 当前环境的 API 目录（PDD 服务目录唯一入口）：左侧多级目录树（最多三级，新建 / 子目录 / 删除 / 折叠）；右侧按目录筛选的 API 列表；「新建 API」「配置」打开 ApiEditor，「调试」打开 ApiDebug，页头「API Key」打开 ApiKeyDialog；点名称看 ApiDetail；其他页面经 startFlow 带来的意图在这里打开弹窗。收起后保留「服务目录」名称与图标。
subscriptions.vue 接收 PDA 传入的 API 路径。订阅管理：「已上线 API | 我的订阅」，按 API ID / 名称查询，订阅 / 取消订阅、调试、详情；页头提供当前环境的 API Key 入口。调用说明与弹窗共用 API_KEY_HINT。CopyButton 复制 API ID。
governance.vue 用 DataList 展示当前环境的治理策略。
monitoring.vue 用 DataList 展示已有调用记录。无记录时显示空态。
documentation.vue 没有 API 时引导创建。高亮 POST 请求体和标准响应。按 API 规格展示关联条件、各层请求参数、curl、标准输出和错误码。CopyButton 复制 curl。curl 和 OpenAPI 共用 API_KEY_HEADER。OpenAPI 下载保留数组类型、子字段和必填列表，支持打开调试。

[PROTOCOL]: Update this header on change, then check AGENTS.md
