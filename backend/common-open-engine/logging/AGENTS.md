# logging/
> L2 | Parent: ../AGENTS.md

logger.go 安装进程级 zerolog。Outcome 区分失败、未决和正常终态。标准库日志也进入同一出口。
daily.go 逐日追加 JSON 行。并发写入和轮换共用一把锁。
logger_test.go 核对级别、控制台、文件、并发和跨日轮换。

[PROTOCOL]: Update this header on change, then check AGENTS.md
