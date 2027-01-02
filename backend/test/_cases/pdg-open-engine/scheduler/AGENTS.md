# scheduler/
> L2 | Parent: ../AGENTS.md

empty_test.go 验证空节点不派发。隔离空参数草稿。保持选区依赖和失败传递。检查 DLC 待执行计划。覆盖空节点补入脚本与多层上游变更。
journal_mysql_test.go 验证显式导入后关闭开关仍读取原记录。在独立 MySQL 库验证旧数据、任务配置与完整运行摘要迁移、操作审计、调度去重、基线、上线凭据与作业回执。
runner_test.go 显式载入测试工作流。验证系统定时运行不携带个人身份。验证周期派发、互斥、失联、裁剪摘要及上线凭据隔离。覆盖提交时点和提交后的补跑。验证重试回执隔离、同名任务、日志裁剪与未派发节点的终止原因。
stages_test.go 显式准备三环境测试工作区。同分钟并发派发。验证跨进程去重、非整点时区、版本重验、开关、退出和跨库锁隔离。

[PROTOCOL]: Update this header on change, then check AGENTS.md
