# pda-open-engine - 数据平台引擎

Go 主入口组合数据服务、标签中心、即席分析、数据开发、知识服务和 Vue 前端。各业务服务也能独立运行。

**[文档中心](docs/README.md)** · [产品模块规划](docs/MODULES.md) · [开发指南](docs/开发指南.md) · [标签计算与多粒度存储](docs/标签计算与多粒度存储.md)

## 代码目录

- [backend](backend/) 包含 Go 主程序、公共组件和五个独立服务。
- [web-open-engine](web-open-engine/) 是 Vue 和 pnpm 的工作目录。
- [后端测试](backend/test/) 和 [前端测试](web-open-engine/test/) 单独存放。运行方式见[开发验证](docs/开发指南.md#开发验证)。
- [shared/samples](shared/samples/) 提供两端复用的脱敏数据。

在仓库根目录运行 Go 命令。主程序的包路径为 `./backend/pda-open-engine-app`。各服务与前端沿用根目录的 `config.yaml`。后端通过 zerolog 向控制台和按日文件写入日志，详见[日志查询](docs/PDG协作发布与联调.md#运行日志和验证)。

## Windows 快速启动

前端使用 pnpm 10.28.0。准备 Go、Node.js 和 pnpm，在仓库根目录使用 PowerShell。

默认使用 MySQL 8，本机验证版本为 8.0.29。先准备业务库和账号，配置 `data.mysql` 和环境变量 `PDA_MYSQL_PASSWORD`。启动自动建表并执行后续变更。Redis 缓存环境对比摘要，断开时从 MySQL 重新计算。首次升级先停止旧服务，备份原目录，详见 [MySQL 业务库与迁移](docs/MySQL业务库与迁移.md)。

仅在本机试用且尚未配置 MySQL 时，将 `config.yaml` 中的 `data.business` 显式设为 `sqlite`。该模式仅支持回环监听和离线执行。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe
```

访问 [本地工作台](http://127.0.0.1:8089/) 或 [数据开发](http://127.0.0.1:8089/#/development)。本机用「林晓」进入开发。在 PDG 点「打包上线」对比相邻环境，提交后在 [PDS 上线单](http://127.0.0.1:8089/#/releases) 查看、审批和发布。默认在服务端编排并校验任务。[即席查询](http://127.0.0.1:8089/#/query)与 PDG 数据查询使用本地只读样例。请勿输入真实凭证或敏感数据。

[协作、上线与联调](docs/PDG协作发布与联调.md) 说明统一登录、抢锁、预发代开发、变更对比、审批发布、日志和 Oceanus 作业绑定。默认不调用真实云服务。运行 `.\bin\pda-open-engine-app.exe -check-dlc pdg` 或把 `pdg` 换成 `pdq` 验证离线链路。

[PDG 与 PDQ 运行手册](docs/PDG与PDQ运行手册.md) 提供本地验收与 DLC 接入说明。[腾讯云 API 调研](docs/腾讯云Oceanus与DLC执行和查询API.md) 对照 Oceanus 实时作业、DLC 离线任务和取数接口。

[PDG 数据开发指南](docs/PDG数据开发.md) 说明工作流编辑、批量选择、基线告警、查询、运维和本地案例导入。

单独打包前端时，进入 `web-open-engine`，执行 `pnpm run build`。构建会按锁文件补齐依赖。启动开发服务器时，执行 `pnpm install --frozen-lockfile` 和 `pnpm run dev`。测试和预览命令见[前端开发](docs/开发指南.md#前端开发)。

项目产品、技术和后续开发文档统一维护在 [docs/](docs/README.md)。汇报、预算与行业报告见 [数据方案](数据方案/AGENTS.md)。
