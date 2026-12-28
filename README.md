# pda-open-engine - 数据平台引擎

Go 主入口组合数据服务、标签中心、即席分析、知识服务和 Vue 前端。各业务服务也能独立运行。

**[文档中心](docs/README.md)** · [产品模块规划](docs/MODULES.md) · [开发指南](docs/开发指南.md) · [标签计算与多粒度存储](docs/标签计算与多粒度存储.md)

## Windows 快速启动

前端使用 pnpm 10.28.0。准备好 Go、Node.js 和 pnpm 后，在仓库根目录使用 PowerShell。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe
```

访问 [本地工作台](http://127.0.0.1:8089/)。前端业务流程使用本地 Mock，勿输入真实凭证或敏感数据。

单独开发前端时，进入 `web-open-engine`，执行 `pnpm install --frozen-lockfile` 和 `pnpm run dev`。测试和预览命令见[前端开发](docs/开发指南.md#前端开发)。

项目产品、技术和后续开发文档统一维护在 [docs/](docs/README.md)。汇报、预算与行业报告见 [数据方案](数据方案/AGENTS.md)。
