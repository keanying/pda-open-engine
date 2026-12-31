# api/
> L2 | Parent: ../AGENTS.md

http.js 按运行时前缀生成服务地址。serviceRequest 发送同源请求并核对账号、环境、授权版本和临时授权范围。支持 JSON 响应和程序包下载。服务状态、SQL 辅助、PDG 工作区和 JAR 上传共用连接失败、超时和响应异常提示。
queryExecution.js 按界面确认的本地只读或 DLC 模式提交只读查询。PDG 与 PDQ 共享取消、轮询和快照翻页。
pds.js 通过登录服务维护全站账号及当前环境授权。查询授权历史。提交、审批和回收本人申请。向 PDQ 申请按列导出。通过 PDG 读写全局任务配置和查询操作审计。
pdg.js 封装工作区、锁、环境对比、运行和 JAR 请求。在来源环境查本人申请。审批和部署指定单据目标环境。

metrics.js 使用 http.js 访问指标服务。按环境、层级、范围、页码及批次生成 GET 和 POST 示例。
[PROTOCOL]: Update this header on change, then check AGENTS.md
