# starrocks/
> L2 | Parent: ../AGENTS.md

start-agent.ps1 显式下载并校验固定的本地推理程序与模型。只监听回环地址。
main.go 核验执行节点。为三环境创建独立的分析库和账号。仅在开发环境装载样本。仅 -seed 重写样本主键。
settings.go 在 bin/starrocks-local 生成凭据和配置。升级时沿用已有账号密码和本机模型及工具协议配置。预发与生产单独生成密码。
config.yaml 主入口、独立 PDT 和 PDQ 仅监听回环地址。开发、预发、生产分库。PDQ 使用 StarRocks，PDG 仅预演。 开发环境的本机模型使用 local。
compose.yaml 以独立网络和数据卷启动 MySQL、Redis 与 StarRocks。只映射本机端口。
mysql.sql 幂等创建三个环境库。开发沿用联调账号，预发和生产分别设定独立账号。
sources.sql 创建五张景区表和两张日月对账表。按主键装载。
oracle.sql 合并支付与负退款流水，独立重算九组金额和买家数，供联调核对。
calendar.sql 提供日成交与月度计划的跨月定点金额。
[PROTOCOL]: Update this header on change, then check AGENTS.md
