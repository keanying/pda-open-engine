# records/
> L2 | Parent: ../AGENTS.md

api.go 由 auth 传入已核验的账号和环境。检查模块、集合、记录结构与版本。只回传当前账号能访问的记录。 仅查询文件接受对话摘要和追问条件。
store.go 比较有序记录和 JSON 内容。同一事务只写入有变化的记录和目录。按集合版本拒绝旧窗口覆盖。离线表在当前会话库内以环境分区。

[PROTOCOL]: Update this header on change, then check AGENTS.md
