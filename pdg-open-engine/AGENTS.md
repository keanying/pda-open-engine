# pdg-open-engine/
> L2 | Parent: ../AGENTS.md

主入口和独立进程共用 Service。数据目录由配置文件指定。项目、查询、运维分别检查版本。

- module.go 装载本机案例或内嵌样例。注册项目和只读元数据接口。独占写入时重读版本并替换项目文件。
- validation.go 验证目录父级、参数和工作流依赖。保存时检查调度引用和查询结构。
- jars.go 按项目隔离 JAR 上传下载。服务仅读写二进制，不执行脚本。
- import_sample.py 只读打开案例库。将开发内容和血缘写到新目录的 seed.json。生产构建不读取该文件。
- service_test.go 在临时目录验证加载、冲突、重启、工作流校验和程序包隔离。
- cmd/ 由 main.go 启动独立服务。
- sample/ 提供可公开分发的零售样例。详见 sample/AGENTS.md。

[PROTOCOL]: Update this header on change, then check AGENTS.md
