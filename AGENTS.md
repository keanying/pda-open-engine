# pda-open-engine - 数据平台引擎

Go 1.23.0 语言版本 + yaml.v3 3.0.1 + Vue 3.5.48 + Vite 7.3.8
本机构建使用 Go 1.27.4、Node 22.22.0 和 npm 10.9.4。

## 目录

- internal/platform/ 提供配置、HTTP 路由和服务启动。
- pdd-open-engine/ 提供数据服务。
- pdt-open-engine/ 提供标签中心。
- pdq-open-engine/ 提供即席分析。
- pdk-open-engine/ 提供知识服务。
- pdk-open-engine-app/ 组合四个服务和前端文件系统。
- web-open-engine/ 构建 Vue 前端，提供独立代理和 Go 嵌入接口。
- bin/ 存放本机构建产物，Git 忽略此目录。

## 配置与构建

- config.yaml 统一声明服务地址、API 前缀和前端代理模式。
- go.mod 和 go.sum 定义模块路径并校验依赖。
- build.ps1 先构建前端，再编译五个程序。
- README.md 说明启动、配置和验证步骤。
- .gitignore 排除生成文件和 IDE 配置。

业务包通过 Service.Register 扩展子路由。独立入口与主入口共享业务包。
修改代码后核对文件头、模块地图和本文件。
