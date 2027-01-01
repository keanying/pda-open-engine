# shared/
> L2 | Parent: ../AGENTS.md

permissions.json 定义八类角色的业务模块、功能上限与超级管理员全量数据范围。前端直接引用。
permissions.go 嵌入权限 JSON 并说明输入契约。身份服务据此初始化角色权限。
samples/ 为前后端测试提供显式场景。不进入运行时依赖。

[PROTOCOL]: Update this header on change, then check AGENTS.md
