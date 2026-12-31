# config/
> L2 | Parent: ../AGENTS.md

environment.go 按启动参数读取变量文件。进程变量优先。区分空值和未定义变量。保留旧版数据库密码变量。
references.go 解析后端字段的变量引用。拒绝明文密码和密码默认值。
stages.go 校验全站环境顺序与默认运行端。StageIndex 为 Redis 固定环境序号。仅解析已启用的库名和独立连接，校验地址、用户名和密码。

[PROTOCOL]: Update this header on change, then check AGENTS.md
