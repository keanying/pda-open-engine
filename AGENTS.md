# pda-open-engine - 数据平台引擎

Go 1.23.0 语言版本 + yaml.v3 3.0.1 + Vue 3.5.48 + Vite 7.3.8
本机构建使用 Go 1.27.4、Node 22.22.0 和 npm 10.9.4。
数据客户端使用 go-sql-driver/mysql 1.9.3、go-redis 9.17.2 和 franz-go 1.18.1。

## 目录

- common-open-engine/ 提供数据连接、连通性检查和 JSON 响应函数。

- pdd-open-engine/ 提供数据服务。
- pdt-open-engine/ 提供标签中心。
- pdq-open-engine/ 提供即席分析。
- pdk-open-engine/ 提供知识服务。
- pda-open-engine-app/ 组合四个服务和前端，提供 HTTP 启动逻辑。
- web-open-engine/ 构建 36 个 Vue 页面（源码在 src/，页面按模块分目录），提供本地列表、模拟查询和审批、独立代理和 Go 嵌入接口。
- 数据方案/ 存放指标组合查询规则与 API 输出设计稿、实时数据方案、双数仓年度预算、经营分析方案、两份行业报告、企业大屏样例、腾讯云 DLC 离线调度调研和 API 索引，不参与构建。
- bin/ 存放本机构建产物，Git 忽略此目录。

## 配置与构建

- config.yaml 声明服务地址、API 前缀、前端代理和后端数据连接。
- go.mod 和 go.sum 定义模块路径并校验依赖。
- build.ps1 先构建前端，再编译五个程序。
- README.md 说明启动、配置和验证步骤。
- MODULES.md 记录 V1.0 模块定位、功能分组、职责边界、操作路径和已确认的产品规则。
- .gitignore 排除生成文件和 IDE 配置。

业务包通过 Service.Register 扩展子路由。独立入口与主入口共享业务包。
每次修改前先检查工作区，在 dev 分支执行 `git pull --ff-only origin dev`。同步时保留本地未提交的改动。
修改代码后核对文件头、模块地图和本文件。
每次完成改动并通过验证后，提交本次变更并直接推送到 origin/dev。核对远端提交。

- prototype.html 提供独立的单文件交互原型。数据只存于当前浏览器。
