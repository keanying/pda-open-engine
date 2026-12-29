# logging/
> L2 | Parent: ../AGENTS.md

logger.go 安装进程级 zerolog。Outcome 区分失败、未决和正常终态。标准库日志也进入同一出口。
daily.go 逐日追加 JSON 行。并发写入和轮换共用一把锁。

[PROTOCOL]: Update this header on change, then check AGENTS.md
