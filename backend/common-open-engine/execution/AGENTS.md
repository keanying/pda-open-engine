# execution/
> L2 | Parent: ../AGENTS.md

config.go 绑定公共执行参数与顶层云配置。Connect 按需读取凭据。Routes 限定网关访问。
sql.go 为编辑器和执行入口分词，校验单语句并剥离注释。
parameters.go 按逻辑时间冻结参数。只将值写入 SQL 槽位。
dlc.go 串联提交、查状态和停止。区分终态、取数失败和提交待核对。
result.go 在服务端消费 DLC 游标。限制行列与字节数。保留空值和数字精度。只在进程内传递审计用的来源编码。
probe.go 用固定只读 SQL 验证 DLC 提交、轮询与取数。仅离线探针缺省使用 Spark SQL。
oceanus.go 按需从启动变量读取凭据。校验已有作业绑定。为 SQL 或 JAR 创建版本并控制作业状态。
stages.go 校验调度范围和启用环境的执行参数。ForStage 隔离云配置，未配置的环境使用本地执行器，RouteStages 按环境头选择网关和处理器。

[PROTOCOL]: Update this header on change, then check AGENTS.md
