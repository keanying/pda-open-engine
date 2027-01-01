# src/mock/
> L2 | Parent: ../AGENTS.md

mock.js 保留搜索命中的 API ID。按账号、环境和授权范围检索已存资产，保存个人草稿。
resources.js 列定义与操作清单。各集合从空列表开始。
catalog.js 读取 PDD 真实接口引用与订阅状态。按角色和字段范围读取实际模型、标签、接口及方案引用。提供树形目录、标签定义、来源比对和授权期限。无目录时不推断结构或业务值。
apiService.js 允许关联校验使用服务端字段。正式契约示例不读取本机数据。按账号和环境保存本机调试配置。识别分层参数时跳过注释和引号。按 SQL 原始行绑定可选条件。多来源先筛选再汇总。明细保留左关联。调试、示例和 OpenAPI 遵循勾选的输出列。
apiParams.js 统一请求参数树。copyParams 隔离编辑草稿，paramError 校验配置，validateArgs 定位错误路径，paramFilter 编译字段条件。sampleParams、paramRows 和 objectSchema 分别生成示例、文档路径和 OpenAPI 结构。
sqlrun.js 按编辑器词法规则去除注释。仅对可见记录做本机只读预览。按已授权表和字段匹配订单规则，无匹配时保留 SQL。

metric.js 向共享标签保留数值常量原文。解析单聚合 SQL，按完整维度分组。多行关联和未知条件停止预览。
[PROTOCOL]: Update this header on change, then check AGENTS.md
