# starrocks/
> L2 | Parent: ../AGENTS.md

start-agent.ps1 显式下载并校验固定的本地推理程序与模型。只监听回环地址。
main.go 核验执行节点并授权。首次装载空表组。仅 -seed 重写样本主键。
settings.go 生成独立的本机随机凭据，复用 PDS 密码规则。配置和密码只写入 bin/starrocks-local。再次初始化保留模型配置。
config.yaml 主入口、独立 PDT 和独立 PDQ 仅监听回环地址。限定 dev 环境。绑定 PDQ、指标与 API 共用的分析库、授权目录和调度。
compose.yaml 以独立网络和数据卷启动 MySQL、Redis 与 StarRocks。只映射本机端口。
mysql.sql 在元数据库就绪后幂等创建环境库并授权。
sources.sql 创建五张景区表和两张日月对账表。按主键装载。
oracle.sql 合并支付与负退款流水，独立重算九组金额和买家数，供联调核对。
calendar.sql 提供日成交与月度计划的跨月定点金额。
[PROTOCOL]: Update this header on change, then check AGENTS.md
