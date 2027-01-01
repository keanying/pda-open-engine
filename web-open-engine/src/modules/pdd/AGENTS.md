# pdd/
> L2 | Parent: ../AGENTS.md

EndpointStatus.vue 显示当前环境的读取进度、错误重试或离线提示。
ApiKeyButton.vue 共用密钥状态与弹窗入口。
ApiDetail.vue 按 ID 区分草稿和线上契约。复用 ApiContract。提供编辑、调试、订阅和文档入口。调试返回后刷新订阅。
ApiEditor.vue 承接 PDQ 选列和单条 SQL。标识已分享的模型。按转入来源和打开时的接口修订号恢复草稿。提示跨窗口修订冲突。跳过前导注释校验 SQL，提交原文与同一修订号。逐步校验来源、关联、参数与返回列。保留已选列。跨粒度需确认共同分组。最后一步点按钮上线。
ApiParamRows.vue 在 ApiEditor 请求表中递归渲染对象与对象数组。编辑每层参数的类型、可为空、说明和映射，支持折叠、增删子参数和选择数组元素类型。
ApiKeyDialog.vue 读取服务端签发状态，不从浏览器恢复正式密钥。InfoTip 收起调用说明。当前环境的密钥支持创建、显示、隐藏、复制和确认重新生成。
ApiDebug.vue 区分登录试运行与无会话 GET 和 POST 调用。请求变化时清除旧响应。按追踪号核对监控，越界时提示调整页码。切换表格、JSON 和 cURL，凭证默认隐藏。

ApiContract.vue 概述根据容器宽度排成一列或两列。按页签展示概览、来源、参数、返回字段、调用示例和错误码。文档与详情共用同一份规格。
[PROTOCOL]: Update this header on change, then check AGENTS.md
