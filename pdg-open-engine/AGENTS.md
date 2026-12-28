# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

主入口和独立进程共用 Service。数据目录由配置文件指定。开发、查询、运维分别检查版本。

- module.go 装载本机案例或内嵌样例。从 /workspace 读取单一工作区。保留旧接口和原文件。写入前加锁并重读版本。
- validation.go 校验开发目录的五层上限与父级。校验参数和工作流依赖。保存时检查调度和基线引用、告警规则与查询结构。
- jars.go 按存储标识隔离 JAR 上传下载。服务仅读写二进制，不执行脚本。
- import_sample.py 只读打开案例库。将开发内容和血缘写到新目录的 seed.json。生产构建不读取该文件。
- service_test.go 在临时目录验证精简样例、目录深度、旧记录兼容、冲突、重启、工作流、基线规则和程序包隔离。
- cmd/ 由 main.go 启动独立服务。
- sample/ 提供一个门店日报工作流和一个独立实时任务。详见 sample/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
