# pdd/
> L2 | Parent: ../AGENTS.md

ApiDetail.vue 展示 API ID、关联条件、嵌套参数路径、映射、返回结构和错误码。提供编辑、调试、订阅和文档入口。
ApiEditor.vue 配置标签、模型和 SQL 来源。没有输入时不预填 SQL。每个关联独立编辑多组 ON 条件。请求页预览 POST JSON，返回页预览分页和输出。自定义 SQL 自动保存到本地。保存草稿或上线前校验各页配置。 窄屏和矮屏允许表单整体滚动，保留底部操作。
ApiParamRows.vue 在 ApiEditor 请求表中递归渲染对象与对象数组。编辑每层参数的类型、可为空、说明和映射，支持折叠、增删子参数和选择数组元素类型。
ApiKeyDialog.vue 供 API 目录和订阅管理共用。InfoTip 收起调用说明。当前环境的密钥支持创建、显示、隐藏、复制和确认重新生成。
ApiDebug.vue 将当前环境的 Key 写入 xpftkey 请求头。GET 查询参数或 POST JSON 包含 apiId。按本机可见记录预览和计时。支持复制 curl。窄屏将响应移到请求下方。

[PROTOCOL]: Update this header on change, then check AGENTS.md
