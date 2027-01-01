# pdd/
> L2 | Parent: ../AGENTS.md

ApiDetail.vue 详情抽屉。复用 ApiContract。提供编辑、调试、订阅和文档入口。调试返回后刷新订阅。
ApiEditor.vue 逐步校验来源、关联、参数与返回列。改写 SQL 保留已选列。跨粒度需确认共同分组。最后一步点按钮上线。
ApiParamRows.vue 在 ApiEditor 请求表中递归渲染对象与对象数组。编辑每层参数的类型、可为空、说明和映射，支持折叠、增删子参数和选择数组元素类型。
ApiKeyDialog.vue 供 API 目录和订阅管理共用。InfoTip 收起调用说明。当前环境的密钥支持创建、显示、隐藏、复制和确认重新生成。
ApiDebug.vue 以当前环境的本机 Key 调试 GET 或 POST。请求变化时清除旧响应。切换表格、JSON 和 cURL，凭证默认隐藏。

ApiContract.vue 按页签展示概览、来源、参数、返回字段、调用示例和错误码。文档与详情共用同一份规格。
[PROTOCOL]: Update this header on change, then check AGENTS.md
