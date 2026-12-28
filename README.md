# pda-open-engine - 数据平台引擎

Go 主入口组合数据服务、标签中心、即席分析、数据开发、知识服务和 Vue 前端。各业务服务也能独立运行。

**[文档中心](docs/README.md)** · [产品模块规划](docs/MODULES.md) · [开发指南](docs/开发指南.md) · [标签计算与多粒度存储](docs/标签计算与多粒度存储.md)

## Windows 快速启动

前端使用 pnpm 10.28.0。准备好 Go、Node.js 和 pnpm 后，在仓库根目录使用 PowerShell。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe
```

访问 [本地工作台](http://127.0.0.1:8089/) 或 [数据开发](http://127.0.0.1:8089/#/development)。PDG 将已提交的配置和程序包保存在本机服务目录。任务运行和查询使用演示数据。请勿输入真实凭证或敏感数据。

[PDG 数据开发指南](docs/PDG数据开发.md) 说明工作流编辑、批量选择、基线告警、查询、运维和本地案例导入。

单独打包前端时，进入 `web-open-engine`，执行 `pnpm run build`。构建会按锁文件补齐依赖。启动开发服务器时，执行 `pnpm install --frozen-lockfile` 和 `pnpm run dev`。测试和预览命令见[前端开发](docs/开发指南.md#前端开发)。

项目产品、技术和后续开发文档统一维护在 [docs/](docs/README.md)。汇报、预算与行业报告见 [数据方案](数据方案/AGENTS.md)。
