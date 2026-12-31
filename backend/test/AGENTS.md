# test/
> L2 | Parent: ../AGENTS.md

_cases/ 按 backend 下的模块和包放置 Go 用例。目录名前缀让 Go 跳过独立编译。
testdb/ 限制 MySQL 集成测试使用回环地址、专用账号与空库。支持共享、混合和独立实例。
overlay.json 将用例映射到原包，包含跨实例恢复和独立调度用例。移除测试入口的虚拟路径，防止递归。包含共享指标、业务本体和服务集成用例。覆盖归属检查、分层预览、依赖版本、快照、并发改版、批次恢复、分片故障、响应预览、精确数值、离线文件隔离和指标元数据分库。MySQL 用例另验定点小数与分片还原。
suite_test.go 保留 go test ./... 入口。校验映射与目录一致。缓存跟踪配置模板、MySQL 和 Redis 测试实例的连接变量。

[PROTOCOL]: Update this header on change, then check AGENTS.md
