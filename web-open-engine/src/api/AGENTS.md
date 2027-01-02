# api/
> L2 | Parent: ../AGENTS.md

endpoints.js 分开会话调试和无 Cookie 调用。两种请求与示例共用 GET 空值规则。原样传送 JSON，并保留大额小数。
http.js 按运行时前缀生成服务地址。serviceJSON 支持登录时指定环境头。应用密钥失效不清除登录会话。serviceRequest 发送同源请求并核对账号、环境、授权版本和临时授权范围。支持 JSON 响应和程序包下载。服务状态、SQL 辅助、PDG 工作区和 JAR 上传共用连接失败、超时和响应异常提示。
queryExecution.js 按环境选择本地只读、StarRocks 或 DLC。传递授权模型与字段。PDG 与 PDQ 共享取消、轮询和快照翻页。
pds.js 通过登录服务维护全站账号及当前环境授权。查询授权历史与数据访问审计。提交、审批和回收本人申请。向 PDQ 申请按列导出。通过 PDG 读写全局任务配置和查询操作审计。
pdg.js 封装工作区、锁、负责人及个人基线消息、环境对比、重跑与补数预检、执行和 JAR 请求。在来源环境查本人申请。审批和部署指定单据目标环境。

metrics.js 基于认证和环境请求物理模型、AI 草稿和指标。支持中止生成。表格请求精确数值。按分页、路径与多值参数生成正式调用示例。
[PROTOCOL]: Update this header on change, then check AGENTS.md
