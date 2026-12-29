# api/
> L2 | Parent: ../AGENTS.md

http.js 按运行时前缀生成服务地址。serviceRequest 发送同源请求并核对账号。支持 JSON 响应和程序包下载。服务状态、SQL 辅助、PDG 工作区和 JAR 上传共用连接失败、超时和响应异常提示。
queryExecution.js 按界面确认的模式提交只读查询。PDG 与 PDQ 共享取消、轮询和快照翻页。
pdg.js 封装按环境访问 PDG 的工作区、锁、上线单、运行和 JAR 请求。

[PROTOCOL]: Update this header on change, then check AGENTS.md
