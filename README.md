# pda-open-engine · 数据平台引擎

[产品模块规划 V1.0](MODULES.md) 包含六个模块的功能分组、职责边界、操作路径和权限状态。

Go 主入口在同一个进程内运行四个模块并提供 Vue 页面。每个模块也有独立入口。

## 前端演示

Vue 3 工作区包含 PDA 8 页、PDT 10 页、PDQ 10 页、PDD 11 页、PDS 15 页。PDK 首版预留。页面来自 UX Pilot 导出稿，质量管理页取自分享画布。字体、图标与图表均由前端构建打包。

- 从工作台搜索“支付金额”，筛选资产，打开分析或权限申请。Ctrl+K 聚焦搜索。
- 在 SQL 工作台编辑示例，按 Ctrl+Enter 查看固定模拟结果。可保存方案、转入 API 草稿或申请导出。
- 在权限申请中选择操作和期限，填写用途后提交。在“我的记录”中模拟通过、驳回或撤回。API 草稿可编辑并模拟发布。
- “我的记录”使用当前浏览器的 localStorage，键为 pda.mock.v1。仅填写演示数据，勿输入生产 SQL、凭证或真实敏感信息。
- 头部服务状态按钮读取真实健康检查。其余业务使用本地 Mock。页面中的样例列表、统计、审批链和部分操作仅供设计预览，不执行真实查询、授权、文件导出或 API 发布。PDS 暂无后端。

## Windows 一体运行

在仓库根目录使用 PowerShell。已验证 Go 1.27.4、Node 22.22.0 和 npm 10.9.4。

```powershell
.\build.ps1
.\bin\pdk-open-engine-app.exe
```

打开 http://127.0.0.1:8089 。启动后无需 Node 或独立服务进程。
构建脚本执行 npm ci 和 npm run build，再编译全部入口。
修改 Vue 源码后重新构建。仅修改配置时重启进程。

程序默认读取工作目录下的 config.yaml。使用 -config 指定其他路径。
单独部署时将 bin 中的主程序和 config.yaml 一起复制到目标目录，在该目录启动。
每次构建会用根配置覆盖 bin 中的配置副本。

## 独立运行

在仓库根目录按需执行。每条命令占用一个终端。

| 模块 | 命令 | 默认端口 | 健康检查 |
| --- | --- | --- | --- |
| 数据服务 | `go run ./pdd-open-engine/cmd` | 8081 | /api/pdd/health |
| 标签中心 | `go run ./pdt-open-engine/cmd` | 8082 | /api/pdt/health |
| 即席分析 | `go run ./pdq-open-engine/cmd` | 8083 | /api/pdq/health |
| 知识服务 | `go run ./pdk-open-engine/cmd` | 8084 | /api/pdk/health |

也可直接运行 bin 下对应的 exe。GoLand 打开仓库根目录，运行配置的工作目录选仓库根目录。
首次运行 `go run ./pdk-open-engine-app` 前先构建 Vue。

## 前端开发

```powershell
Set-Location web-open-engine
npm ci
npm run dev
```

访问 http://127.0.0.1:5173 。构建后可用 npm run preview 预览，先关闭占用同一端口的开发服务。

根目录 config.yaml 是配置源。domain 使用 http://主机:端口，主机必须能在本机监听。外部 HTTPS 域名可通过反向代理指向主入口。

- app.domain 指定统一服务地址。
- services 下各模块的 domain 指定独立服务地址。
- web.domain 指定 Vite 地址。
- web.proxy 设为 app 时请求主入口。设为 services 时按模块请求独立服务。未启动的模块显示不可用。
- api 指定统一前缀，例如 /api 或 /v1/api。修改后重启前后端。

浏览器从 /runtime-config.json 读取前缀与模块列表。API 请求始终使用同源路径。
一体模式由 Go 直接分发请求。独立前端由 Vite 代理请求。

## 本地数据连接

根配置的 `data` 节点只供后端使用。默认值用于本地开发。

| 用途 | 客户端 | 默认地址 | 密码环境变量 |
| --- | --- | --- | --- |
| 源库 | MySQL | 127.0.0.1:3306 | PDA_MYSQL_PASSWORD |
| 缓存 | Redis DB 0 | 127.0.0.1:6379 | PDA_REDIS_PASSWORD |
| 队列 | Kafka 明文 broker | 127.0.0.1:9092 | 无 |
| 分析库 | StarRocks FE | 127.0.0.1:9030 | PDA_STARROCKS_PASSWORD |

两套 SQL 连接池默认使用 pda 用户和 pda 库。按本地实例修改地址、用户名和库名。
password_env 填环境变量名。未设置变量时客户端使用空密码。启动程序前在本机设置密码，勿提交密码。
程序不会创建库、用户或 Kafka 主题。Kafka 的主题和消费组由具体业务确定。

构建后运行 `.\bin\pdk-open-engine-app.exe -check-data` 逐项检查连接。任一失败时退出码非零。
普通启动按需连接。模块的 /health 只表示 HTTP 服务可用。
data.timeout 控制连接和单项检查超时。业务查询使用请求上下文设置截止时间。

## 开发验证

路由注册函数签名为 `func(*http.ServeMux, *common.Clients)`。
从 common-open-engine 获取共享的 MySQL、StarRocks、Redis 和 Kafka 客户端。
同一进程的模块共用连接池。由启动入口统一关闭。响应可调用 `common.WriteJSON(w, value)`。

在各模块的 module.go 中为 Service.Register 指定路由注册函数。子路由使用相对模块根的路径，例如 /items。平台统一添加 API 前缀和模块标识。

```powershell
go test ./...
go vet ./...
```
