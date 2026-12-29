# execution/
> L2 | Parent: ../AGENTS.md

config.go 校验模块运行选项、环境顺序和运行端。只为启用的执行器读取凭据。
sql.go 为编辑器和执行入口分词，校验单语句并剥离注释。
parameters.go 按逻辑时间冻结参数。只将值写入 SQL 槽位。
parameters_test.go 验证时区、日期、覆盖顺序和替换上限。
dlc.go 串联提交、查状态和停止。区分终态、取数失败和提交待核对。
result.go 在服务端消费 DLC 游标。限制行列与字节数。保留空值和数字精度。
probe.go 用固定只读 SQL 走通 DLC 提交、轮询与取数。默认进程内离线运行。
dlc_test.go 离线核对 SDK 报文、游标、取消竞态、探针和异常响应。
oceanus.go 校验已有作业绑定。为 SQL 或 JAR 创建版本并控制作业状态。
oceanus_test.go 通过 SDK 传输层核对工作空间、编码、版本和启停请求。

[PROTOCOL]: Update this header on change, then check AGENTS.md
