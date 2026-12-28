# execution/
> L2 | Parent: ../AGENTS.md

config.go 读取两模块独立的运行选项。只在 DLC 模式加载凭据，校验可信网关身份。
sql.go 为编辑器和执行入口分词，校验单语句并剥离注释。
parameters.go 按逻辑时间冻结参数。只将值写入 SQL 槽位。
parameters_test.go 验证时区、日期、覆盖顺序和替换上限。
dlc.go 串联提交、查状态和停止。区分终态、取数失败和提交待核对。
result.go 在服务端消费 DLC 游标。限制行列与字节数。保留空值和数字精度。
dlc_test.go 离线核对 SDK 报文、游标、取消竞态和异常响应。

[PROTOCOL]: Update this header on change, then check AGENTS.md
