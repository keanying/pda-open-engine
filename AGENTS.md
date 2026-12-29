# pda-open-engine - 数据平台引擎

Go 1.23.0 语言版本 + yaml.v3 3.0.1 + Vue 3.5.48 + Vite 7.3.8
本机构建使用 Go 1.27.4、Node 22.22.0 和 pnpm 10.28.0。
数据客户端使用 go-sql-driver/mysql 1.9.3、go-redis 9.17.2 和 franz-go 1.18.1。
执行服务使用 go-sqlite3 0.26.3 和 cron/v3 3.0.1。
腾讯云 Go SDK 的 common 和 dlc 为 1.3.240。oceanus 为 1.3.232。
账号使用 x/crypto 0.39.0。日志使用 logoru 0.0.0-20260101185750-406f23a8901c。

## 目录

- common-open-engine/ 提供数据连接、统一登录、个人会话和 JSON 响应。execution/ 封装 SQL、参数、DLC 探针与执行、结果边界和 Oceanus 作业控制。
- pdd-open-engine/ 提供数据服务。
- pdt-open-engine/ 提供标签中心。
- pdq-open-engine/ 提供 SQL 编辑、异步查询、取消与快照分页。默认在内存 SQLite 查询内嵌脱敏样例。
- pdk-open-engine/ 提供知识服务。
- pdg-open-engine/ 按环境保存工作区、对象索引、编辑锁与上线单。校验依赖并冻结审批版本。运行环境负责批调度和 Oceanus 作业。
- pda-open-engine-app/ 组合五个服务和前端。主进程与独立进程共用登录、日志和联调入口。
- web-open-engine/ 构建 40 个 Vue 页面（源码在 src/，页面按模块分目录），提供统一登录、跨环境上线审批、只读查询、独立代理和 Go 嵌入接口。
  PDG 数据开发、数据查询与 PDQ 即席查询共用 CodeMirror 编辑快捷键。
  PDG 新建 SQL、Python 和 Shell 与 PDQ 新建 SQL 共用文件头。
  自动填写文件名、作者和创建日期。用途、说明和变更记录由用户手填。
  PDQ 自动保存查询文件。PDD 和 PDT 的 SQL 编辑器自动保存本地草稿。三处都支持 Ctrl+S。
  PDG 直达数据开发。Ctrl+S 提交开发或查询草稿。数据基线与数据运维共用运维版本。
  services.pdg.storage 默认使用 .pda-data/pdg-demo。原 .pda-data/pdg 保留本机案例。
  开发目录最多五层。运行进度和日志来自服务端。PDG 数据查询与 PDQ 即席查询共用只读接口。
  本机导入数据不进入 Git 或构建产物。
- docs/ 集中存放产品、技术与后续开发文档。新增文档同步维护 docs/README.md 和 docs/AGENTS.md。
- 数据方案/ 存放汇报、预算、经营分析、行业报告和大屏样例，不参与构建。
- bin/ 存放本机构建产物，Git 忽略此目录。

## 配置与构建

- config.yaml 声明地址、API 前缀、前端代理、连接、日志和身份来源。默认仅本机演示。
- identity.storage 保存同机共享会话。PDG 使用 metadata.db 和 runs.db。迁移与接入见 docs/PDG协作发布与联调.md。
- execution.pdg.environments 决定上线顺序。首个环境负责开发。runtime 指定运行环境。Oceanus 默认关闭。
- execution.pdg 默认 preview，按分钟编排与校验。execution.pdq 默认 local。两个服务按需独立启用 dlc。见 docs/PDG与PDQ运行手册.md。
- go.mod 和 go.sum 定义模块路径并校验依赖。
- build.ps1 调用 `pnpm run build` 同步锁定的依赖并构建前端，再编译六个程序。
- README.md 提供快速启动和文档入口。
- docs/MODULES.md 记录 V1.0 模块定位、功能分组、职责边界、操作路径和已确认的产品规则。
- .gitignore 排除生成文件和 IDE 配置。

业务包通过 Service.Register 扩展子路由。独立入口与主入口共享业务包。

## Git 提交规范

每次修改前先检查工作区，在 dev 分支执行 `git pull --ff-only origin dev`。同步时保留本地未提交的改动。
修改代码后核对文件头、模块地图和本文件。
提交说明使用 `模块标识：具体改动` 格式，采用中文全角冒号。
按功能所属模块标注，写清哪个页面或功能发生了什么变化。
同一提交涉及多个模块时，每个模块单独一行。

多模块提交示例

```text
PDA：主页新增最近访问的查询列表
PDQ：新建 SQL 文件时自动填写文件名、作者和日期
```

每次完成改动并通过验证后，提交本次变更并直接推送到 origin/dev。核对远端提交。
