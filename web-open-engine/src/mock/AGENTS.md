# src/mock/
> L2 | Parent: ../AGENTS.md

mock.js 按账号、环境和授权范围检索已存资产，保存个人草稿。
resources.js 列定义与操作清单。各集合从空列表开始。
catalog.js 按角色和字段范围读取实际模型、标签、接口及方案引用。提供树形目录、标签定义、来源比对和授权期限。无目录时不推断结构或业务值。
apiService.js 按环境和账号保存 API 规格与调试密钥。仅按可见数据预览。curl 使用当前站点来源。
apiParams.js 统一请求参数树。copyParams 隔离编辑草稿，paramError 校验配置，validateArgs 定位错误路径，paramFilter 编译字段条件。sampleParams、paramRows 和 objectSchema 分别生成示例、文档路径和 OpenAPI 结构。
sqlrun.js 仅对可见记录做本机只读预览。按已授权表和字段匹配订单规则，无匹配时保留 SQL。

[PROTOCOL]: Update this header on change, then check AGENTS.md
