<!--
[INPUT]: 根配置、.env.example、构建脚本和后端命令行。
[OUTPUT]: 说明平台首次设密、管理员权限、新库初始化、同实例或跨实例启动、独立调度、环境地址、跨模块新标签页、基线消息、共享画布、模型采集、AI 小数、即席查询、实例详情和个人发布入口。
[POS]: 仓库入口。部署和故障排查见 docs/。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# pda-open-engine - 数据平台引擎

Go 主入口组合数据服务、标签中心、即席分析、数据开发、知识服务和 Vue 前端。各业务服务也能独立运行。

**[文档中心](docs/README.md)** · [产品模块规划](docs/MODULES.md) · [开发指南](docs/开发指南.md) · [指标执行与发布](docs/指标执行与发布.md) · [业务本体与指标语义](docs/业务本体与指标语义.md) · [本体关系画布与层级查询](docs/本体关系画布与层级查询.md) · [标签计算与多粒度存储](docs/标签计算与多粒度存储.md)

## 代码目录

- [backend](backend/) 包含 Go 主程序、公共组件和五个独立服务。
- [web-open-engine](web-open-engine/) 是 Vue 和 pnpm 的工作目录。
- [后端测试](backend/test/) 和 [前端测试](web-open-engine/test/) 单独存放。运行方式见[开发验证](docs/开发指南.md#开发验证)。画布、层级查询、固定批次与 API 的浏览器验证见[指标场景回归](docs/指标场景回归.md)。
- [PDT 模型与标签联调](docs/PDT模型与标签联调.md)从物理模型登记到组合查询和发布月报。
- [AI 小数与公共 Agent](docs/AI小数与公共Agent.md)说明 Go 框架选型、本机模型和 PDT、PDQ 辅助开发。
- [StarRocks 本机联调](docs/StarRocks本机联调.md)提供独立 Docker 实例、日月指标对账、层级钻取、整分钟调度和可见浏览器演示。
- [shared/samples](shared/samples/) 只供自动化测试显式载入，不随主程序或网页构建。

在仓库根目录运行 Go 命令。主程序的包路径为 `./backend/pda-open-engine-app`。各服务与前端沿用根目录的 `config.yaml`。后端通过 zerolog 向控制台和按日文件写入日志，详见[日志查询](docs/PDG协作发布与联调.md#运行日志和验证)。

## Windows 快速启动

前端使用 pnpm 10.28.0。准备 Go、Node.js 和 pnpm，在仓库根目录使用 PowerShell。

预建公共库 `pda` 和已启用的环境库 `pda_dev`、`pda_pre`、`pda_prod`。可共用 MySQL 实例，也可按环境使用独立实例和账号。独立连接要求 MySQL 8.0.29+、InnoDB 和 `xa_detach_on_prepare=ON`。首次启动前，在仓库根目录复制[配置模板](.env.example)。

```powershell
if (-not (Test-Path -LiteralPath .\.env)) { Copy-Item -LiteralPath .\.env.example -Destination .\.env }
```

在 `.env` 填写公共库的 `MYSQL_ADDRESS`、`MYSQL_USERNAME`、`MYSQL_PASSWORD` 和 `MYSQL_DATABASE`。

- 开发、预发、生产分别使用后缀 `_DEV`、`_PRE`、`_PROD`。例如预发独立部署时填写 `MYSQL_ADDRESS_PRE`、`MYSQL_USERNAME_PRE`、`MYSQL_PASSWORD_PRE` 和 `MYSQL_DATABASE_PRE`。
- 单个环境的地址、用户名、密码全部留空时，沿用公共连接，库名仍按环境指定。可以只将生产放在独立实例。
- `config.yaml` 顶层 `environments.enabled` 控制启用顺序，`[pre, prod]` 让预发承担开发。已有分库换实例前，先停写并迁移完整环境库。详见 [MySQL 业务库与迁移](docs/MySQL业务库与迁移.md)。

后端默认读取 `config.yaml` 同目录的 `.env`。可加 `-env .\.env.pre` 选择另一份完整配置。进程环境变量优先。修改后重启，无需重新打包。真实密码只放在部署环境或本地变量文件里。

仅在本机离线试用时，可在 `.env` 设置 `DATA_BUSINESS=sqlite`，无需 MySQL 密码。该模式仅支持回环监听和离线执行。

首次启动前，在交互式终端为 `admin` 设置密码。已经配置 `PDA_ADMIN_HASH` 的部署跳过这一步。

```powershell
go run ./backend/pda-open-engine-app -init-admin
```

按提示输入两次密码。输入不回显。密码至少 8 个字符，UTF-8 编码最多 72 字节。命令只追加 bcrypt 哈希，不连接数据库，不改已有连接配置。请保留模板中的 `# PDA_ADMIN_HASH=` 注释。若文件或进程已定义同名变量，命令会拒绝覆盖。使用 `-config` 或 `-env` 时，设密与启动使用相同路径。已编译应用可改用 `.\bin\pda-open-engine-app.exe -init-admin`。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe
```

用 `admin` 和刚设置的密码登录。在 PDS「组织管理」创建其他账号。默认配置没有演示账号或通用密码。原演示身份的会话、账号和个人授权不自动转成平台身份。

新库仅初始化系统结构和空工作区。已有业务记录、工作流和定时计划保留。仅在需要导入本机旧文件时，按[离线迁移说明](docs/MySQL业务库与迁移.md#从离线目录首次导入)在首次启动前开启 `services.pdg.import_legacy`。

登录后在全局搜索旁选择环境。平台账号、基础角色和登录会话共用。业务授权、申请和数据按环境隔离。默认对所有启用环境独立调度。`APP_ENV` 指定兼容旧配置的云执行端和探针环境。

升级前核对已有计划。只让本进程调度一个环境时设置 `PDA_PDG_SCHEDULER_SCOPE=runtime` 和 `APP_ENV`。各环境可分别关闭调度。Redis 默认公共库 0，开发 1、预发 2、生产 3。详见[独立调度与执行配置](docs/PDG与PDQ运行手册.md#独立调度与执行配置)和[缓存分库](docs/MySQL业务库与迁移.md#缓存与离线模式)。

已启用的环境各有独立地址。试用 [开发](http://127.0.0.1:8089/?env=dev#/home)、[预发](http://127.0.0.1:8089/?env=pre#/home) 或 [生产](http://127.0.0.1:8089/?env=prod#/home)。本机 StarRocks 样本只启用开发环境。切到其他业务模块时，新标签页保留当前环境。模块内切页沿用当前标签页。

从[本地工作台](http://127.0.0.1:8089/)打开[数据开发](http://127.0.0.1:8089/?env=dev#/development)。空目录可创建第一个工作流。工作流支持多人添加任务。新节点自动同步，任务代码仍需持锁编辑和提交。点[数据运维](http://127.0.0.1:8089/#/operations)的「运行实例 → 详情」，选择任务查看该次日志。

在 PDG 点「打包上线」对比相邻环境。核对任务参数和关联调度、数据基线。提交后在源环境到 [我的申请](http://127.0.0.1:8089/#/review) 按「上线申请」筛选。另一名有审批权限的管理员在目标环境进入 [PDS 上线单](http://127.0.0.1:8089/#/releases)。通过后，由有权发布的提交人或管理员发布。运维只处理运维审批。

[即席查询](http://127.0.0.1:8089/?env=dev#/query)默认使用本地只读引擎，可用 `SELECT 1` 验证。业务库用于平台持久化。切换业务库不会把其中的表挂载到查询引擎。按需配置 [PDS 环境授权目录](docs/PDS安全中心.md#授权目录和数据来源)和 DLC。

[协作、上线与联调](docs/PDG协作发布与联调.md) 说明统一登录、抢锁、预发代开发、变更对比、审批发布、日志和 Oceanus 作业绑定。默认不调用真实云服务。运行 `.\bin\pda-open-engine-app.exe -check-dlc pdg` 或把 `pdg` 换成 `pdq` 验证离线链路。

[PDQ 即席分析与 API 联调](docs/PDQ即席分析与API联调.md) 用本机 StarRocks 核对模型选列、SQL、组合指标和正式调用。

[PDG 与 PDQ 运行手册](docs/PDG与PDQ运行手册.md) 提供本地验收与 DLC 接入说明。[腾讯云 API 调研](docs/腾讯云Oceanus与DLC执行和查询API.md) 对照 Oceanus 实时作业、DLC 离线任务和取数接口。

[PDS 安全中心](docs/PDS安全中心.md) 说明平台管理员如何在「组织管理」新增账号、开通模块和数据权限、配置新建任务类型及 SQL 引擎。默认新建普通账号。业务模块只开放工作台。PDS 仅显示本人申请。超级管理员固定拥有各环境的全部平台权限和目录数据。管理员可使用全部业务模块并负责日常授权、审批、上线和审计。除超级管理员外，账号的数据范围按环境另行授权。所有角色导出都须审批。

[PDG 数据开发指南](docs/PDG数据开发.md) 说明工作流编辑、批量选择、基线告警、运维和本地案例导入。在[数据基线](http://127.0.0.1:8089/?env=dev#/baselines)绑定负责人。负责人从[消息中心](http://127.0.0.1:8089/?env=dev#/messages)查看实例和日志。重跑流程见[负责人通知与恢复](docs/PDG数据开发.md#负责人通知与恢复)。

单独打包前端时，进入 `web-open-engine`，执行 `pnpm run build`。构建会按锁文件补齐依赖。启动开发服务器时，执行 `pnpm install --frozen-lockfile` 和 `pnpm run dev`。测试和预览命令见[前端开发](docs/开发指南.md#前端开发)。

项目产品、技术和后续开发文档统一维护在 [docs/](docs/README.md)。汇报、预算与行业报告见 [数据方案](数据方案/AGENTS.md)。
