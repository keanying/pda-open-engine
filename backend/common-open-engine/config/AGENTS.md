# config/
> L2 | Parent: ../AGENTS.md

environment.go 按启动参数读取一个变量文件。进程变量优先。保留旧版数据库密码变量。
references.go 解析后端字段的变量引用。拒绝明文密码和密码默认值。
stages.go 校验全站环境顺序与运行端。仅解析已启用的库名与独立连接。独立连接的地址、用户名、密码须同时提供。

[PROTOCOL]: Update this header on change, then check AGENTS.md
