# storage/
> L2 | Parent: ../AGENTS.md

environments_test.go 验证环境库名、预检只读、双向绑定、旧库升级、并发启动和跨库回滚。
migrate_test.go 校验两套脚本的数量、命名、版本保护与审计表、基线消息表一致性。验证消息时间与收件索引。验证并发升级、任务配置表、审批与审计索引。按列序及方向检验索引。
instances_test.go 验证各库调度、授权和审计索引。核对同名库隔离、绑定误配、旧库复制和跨实例回滚。模拟准备后中断和回执丢失，验证重启与鉴权前恢复。

[PROTOCOL]: Update this header on change, then check AGENTS.md
