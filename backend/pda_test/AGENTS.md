# test/
> L2 | Parent: ../AGENTS.md

_cases/ 按 backend 下的模块和包放置 Go 用例。目录名前缀让 Go 跳过独立编译。
testdb/ 约束 MySQL 集成测试的地址、账号和空库。
overlay.json 将用例映射到原包。移除测试入口的虚拟路径，防止递归。
suite_test.go 保留 go test ./... 入口，校验映射和目录一致性。测试缓存跟踪根配置和环境模板。

[PROTOCOL]: Update this header on change, then check AGENTS.md
