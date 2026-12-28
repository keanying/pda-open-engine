# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

主入口和独立进程共用 Service。数据目录由配置文件指定。开发、查询、运维分别检查版本。

- module.go 装载本机案例或内嵌样例。从 /workspace 读取单一工作区。保留旧接口和原文件。写入前加锁并重读版本。
- validation.go 校验开发目录的五层上限与父级。校验参数和工作流依赖。保存时检查调度和基线引用、告警规则与查询结构。
- plan.go 按工作区版本构造依赖图。校验选区、参数、任务类型和 DLC 运行条件。
- schedule.go 按时区解释五段 Cron。拒绝跨模式保存，派发已启用的周期任务。
- journal.go 用同机 runs.db 去重，保存实例、心跳与停止指令。活动实例优先。裁剪旧日志时保留当日基线摘要。运行数据不改运维版本。
- runner.go 调度就绪节点，跟踪停止、重试和超时。仅在 DLC 模式提交符合条件的 SQL。
- run_api.go 按工作区和版本校验手动运行。读取实例和基线摘要，接受停止指令。
- runner_test.go 以临时目录验证双实例、分支失败、停机、失联、调度时区、基线保留与执行模式。
- jars.go 按存储标识隔离 JAR 上传下载。服务仅读写二进制，不执行脚本。
- import_sample.py 只读打开案例库。将开发内容和血缘写到新目录的 seed.json。生产构建不读取该文件。
- service_test.go 在临时目录验证精简样例、目录深度、旧记录兼容、冲突、重启、工作流、基线规则和程序包隔离。
- cmd/ 由 main.go 启动独立服务。
- sample/ 提供一个门店日报工作流和一个独立实时任务。详见 sample/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
