# test/
> L2 | Parent: ../AGENTS.md

_cases/ 按 backend 下的模块和包放置 Go 用例。目录名前缀让 Go 跳过独立编译。
testdb/ 限制 MySQL 集成测试使用回环地址、专用账号与空库。支持共享、混合和独立实例。
pdg/ 用真实 SDK 和进程内回执运行 PDG 浏览器联调。独立启动，不访问腾讯云。
overlay.json 将用例映射到原包，隐藏递归入口。包含 Agent、对话选源、模型目录、跨实例恢复、任务派发、指标对账、权限与审计、PDQ 授权快照、普通 API 调用、接口预览和真实 StarRocks 分片用例。
suite_test.go 保留 go test ./... 入口。校验用例映射。跟踪配置、MySQL、Redis 与本机 StarRocks 联调开关。

starrocks/ 提供单机联调容器、专用配置和跨粒度数据。手动启动，不随 go test 创建容器。
[PROTOCOL]: Update this header on change, then check AGENTS.md
