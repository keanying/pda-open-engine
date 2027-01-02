# pda-open-engine - 数据平台引擎

Go 1.26.0 语言版本 + yaml.v3 3.0.1 + Vue 3.5.48 + Vite 7.3.8
本机构建使用 Go 1.27.4、Node 22.22.0 和 pnpm 10.28.0。
数据客户端使用 go-sql-driver/mysql 1.9.3、go-redis 9.17.2 和 franz-go 1.18.1。
执行服务使用 go-sqlite3 0.26.3 和 cron/v3 3.0.1。
腾讯云 Go SDK 的 common 和 dlc 为 1.3.240。oceanus 为 1.3.232。
账号使用 x/crypto 0.56.0。终端设密使用 x/term 0.45.0。日志使用 zerolog 1.35.1。
AI 小数使用 CloudWeGo Eino 0.9.24 和 eino-ext/components/model/openai 0.1.13。

## 目录

- backend/ 存放 Go 服务。业务模块通过 common.Service 声明接口。公共 server 负责进程启动。
  - test/ 集中放置 Go 用例和测试辅助包。用例按 `_cases/模块/包/` 分目录，新增文件须登记 `overlay.json`。保留 `go test ./...` 入口。
  - test/starrocks/ 显式启动单节点联调。使用独立的回环端口、数据库、账号和样本。启动说明见 docs/StarRocks本机联调.md。
  - common-open-engine/ 分为 agent、auth、config、data、execution、logging、metrics、records、server 和 storage。storage 在监听前按库迁移。records 分环境保存账号的业务记录。日志使用 zerolog。控制台输出可读文本，文件按日追加 JSON 行。
  - common-open-engine/agent/ 用 Eino 编排环境模型与只读工具。PDQ 检索授权模型、字段、指标、血缘与已发布 API，再规划查询。PDT 限定所选表的授权列。业务层持有 PDS 权限和编译器。模型不能运行 SQL、订阅或发布。见 docs/AI小数与公共Agent.md。
  - pda-open-engine-app/ 组合五个服务，编译时嵌入 Vue 构建产物。
  - pdd-open-engine/ 数据服务。普通 API 从授权模型、共享指标或只读 SQL 取数。草稿修订与发布版本分开。普通与指标 API 共用环境密钥，按发布版本订阅。见 docs/普通API执行与联调.md。开发会话可预览已订阅的响应。按返回路径钻取，固定批次沿用响应批次号。PDS 单独记录预览。
  - pdt-open-engine/ 标签中心。按 PDS 范围采集 StarRocks 物理表。按业务域、数据域归档，登记共享指标、业务本体和计算任务。PDG 按环境刷新，PDQ 与 PDD 复用同一批次。
  - metrics 位于 common-open-engine/。跨模型分组和筛选固定 PDT 确认的概念版本。PDQ 与 PDD 共用映射及单位校验。时间概念可声明来源粒度。共同周期同时约束分组和筛选。PDQ 可将单次模型聚合与登记标签按确认的本体对齐。临时列仅用于查询。见 docs/业务本体与指标语义.md。
  - PDT 可检查对照表，人工确认上下级单链。指标草稿可试算各层，预览与登记核对依赖版本。PDQ 与 PDD 只开放所有指标支持的层级。按各层分别聚合，固定批次一次切换。见 docs/本体关系画布与层级查询.md。
  - 指标刷新在切换批次前，按片号回读结果并比对原文。校验失败保留上次成功批次。
  - pdq-open-engine/ editor 负责 SQL 词法与排版。query 按环境隔离只读执行、并发、取消与快照分页。StarRocks 模式由 metrics 绑定 PDS 授权，PDQ 查询复用 PDD 的只读 SQL 编译器。
  - pdk-open-engine/ 知识服务。
  - pdg-open-engine/ api 接收请求。domain 校验工作区与嵌套依赖。按子工作流的入口和出口展开任务图。空节点保留前后依赖。repository 保存元数据。release 对比相邻环境，核对主流程覆盖并冻结上线单。scheduler 为每个环境独立派发计划并保留完整运行摘要。基线时钟独立检查保障时间。按环境记录个人消息和已读版本。重跑复用原时点。补数整批入队，按时点串行执行。历史实例不计入今日基线和上线凭据。
- shared/permissions.json 定义八类角色的业务模块、功能上限和超级管理员全量数据权限。Go 嵌入同一份定义，Vue 直接引用。
- shared/samples/ 只供测试显式载入脱敏工作流、查询表、标签与景区指标 SQL。应用不嵌入样例。
- web-open-engine/ 构建 42 个 Vue 页面（源码在 src/，页面按模块分目录），提供统一登录、跨环境上线审批、只读查询和独立代理。
  PDA 顶栏搜索已授权模型和标签。联机时复用 PDT 的领域树与来源。按编码打开 PDQ 模型查询。
  全局搜索旁统一选择环境。链接用 ?env=dev、?env=pre、?env=prod 区分环境。旧链接沿用账号在该标签页选择的环境。跨模块新开标签页。模块内沿用当前页。所有业务请求携带 X-PDA-Environment。切换前保存原工作区，重载后按目标环境鉴权。
  test/ 集中放置前端测试。执行 `pnpm --dir web-open-engine test`。`pnpm --dir web-open-engine test:metrics` 另用 playwright-core 1.55.1 验证指标钻取、标签与普通 API 的浏览器流程。
  `test:pdg` 通过 backend/test/pdg 启动隔离的开发、预发和生产样本环境。验证八种角色、工作流、离线 DLC 回执、分钟调度、审批发布、跨账号告警、重跑恢复和补数。见 docs/PDG协作发布与联调.md。
  `test:starrocks:pdt`、`test:starrocks:pdt:browser` 复验模型、AI 标签、定时计算、单项授权与发布。见 docs/PDT模型与标签联调.md。
  `test:starrocks:pdt:ai` 跟踪同一 AI 标签。核对追问、试算、定时批次、跨月组合和已订阅调用。
  `test:starrocks` 对账实际调度和订阅调用。`test:starrocks:browser` 操作 8089 本机联调页面。
  `test:starrocks:endpoints` 验证普通 API 的独立调用。`test:starrocks:endpoints:browser` 在页面验证三种来源。
  `test:starrocks:pdq`、`test:starrocks:pdq:browser` 和 `test:starrocks:roles` 对账 SQL、模型、组合指标转 API 和八种角色。见 docs/PDQ即席分析与API联调.md。 角色脚本加 `--ai` 复核五类检索和文件历史。
  `test:starrocks:pds` 验证 PDQ 缺权原页申请、管理员审批、重查、按列导出、回收与审计。复用八类角色的管理员和运维。
  `test:starrocks:stages` 复核 8089 三环境分库与两次发布。仅显式 --publish 才执行本机 PDG 预演和首次打包。
  路由入口放 pages/。专用视图放 modules/。共享控件放 components/。请求归 api/。跨页状态归 store/。
  PDQ 仅在当前 SQL 执行返回缺权目标时弹出 PDS 申请。追加字段保留原行范围。审批后由本人重跑。
  PDQ 问数运行后，按当前层级和筛选转为普通 SQL 接口。PDD 按调用账号复核数据范围。
  PDQ、PDT、PDD 在原列表标识他人登记且可见的资产。分享标识不影响 PDS 授权。
  PDT 与 PDD 在未配置数仓时共用本机多维预览。已配置数仓时，PDD 目录与订阅读取服务端版本。PDA 检索和 PDT 引用按接口编号定位。
  PDT 本体关系画布与 PDG 工作流共用坐标、缩放和环路检测。PDQ 与 PDD 共用层级选择和结果导航。刷新目录保留表单，固定批次翻页核对批次号。
  PDT 模型与标签、PDQ 的 AI 小数共用口径与双向血缘。逐次核对可见定义、依赖版本和发布引用。问口径不查业务数据。见 docs/PDT模型与标签联调.md。
  PDT、PDQ 与 PDD 共用指标结果表。金额保留精确文本。目录与单项操作分开显示。PDD 的表格、请求示例与响应原文按需切换。
  PDT 标签目录和 PDQ 查询页的即席目录、PDD 服务目录收起时对齐 PDG 开发目录。
  PDG 数据开发与 PDQ 即席查询共用 CodeMirror 编辑快捷键。PDD 和 PDT 复用 PDQ editor 的词表与排版，保留各模块的授权边界。
  PDG 新建 SQL、Python 和 Shell 与 PDQ 新建 SQL 共用文件头。
  自动填写文件名、作者和创建日期。用途、说明和变更记录由用户手填。
  PDQ 自动保存查询文件。PDD 和 PDT 的 SQL 编辑器自动保存本地草稿。PDD 恢复时核对来源查询和接口修订号。旧窗口不能覆盖新修订的本机草稿。三处都支持 Ctrl+S。
  PDQ 按文件保存和恢复 AI 小数对话与计算步骤。服务端校验后逐段写入 SQL。本机追问可复用未改动的 AI 草稿。手写内容需确认。重跑复核权限和口径版本。
  PDS 超级管理员配置新建任务类型和 SQL 引擎。全局开关只限制新增任务。Flink SQL 和 Flink JAR 固定实时。
  PDS 功能授权页按角色展示默认模块和功能。点击角色名称筛选账号。
  新账号默认为普通角色。业务模块仅可访问工作台。PDS 另按功能开放，非审批人只看本人记录。
  所有角色的 PDA 工作台均不展示模块卡片。模块切换由顶栏和导航抽屉提供。
  管理员负责日常授权、数据与导出审批及上线。运维仅处理运维审批。超级管理员分配高权限角色。
  超级管理员在各环境固定拥有全部模块、功能和目录数据权限。管理员保留全部业务模块和日常管理权限。其余账号含管理员按环境授权模型、字段、行、标签、导出和 DLC。所有导出均需审批。
  common-open-engine/auth 持久化账号、授权版本、申请轨迹和导出快照。访问审计分开发操作、查询与审批、授权变更、指标与服务。按环境写入查询、审批、回收和下载摘要。
  PDA 消息、PDQ 导出记录、PDG 临时运维与 PDS 审批共用申请单。上线单由 PDG 独立保存。PDS 和 PDA 的「我的申请」按类型合并本人记录。
  PDG 直达数据开发。开发者进入空闲任务时自动加锁。持锁窗口隐藏自己的锁，右键页签可释放。其他窗口显示闭合锁，只读查看，确认抢锁后才能编辑。工作流允许多人协作，仅受上线锁限制。
  PDG 单独同步新文件和新增画布成员。目录与画布约每 2 秒检查版本。工作流按成员合并，任务以云端更新为准，保留独立草稿。
  提交多页签草稿时，仅为新增或修改的空闲任务批量补锁。主动释放后须重新进入。提交不会抢占他人的锁。
  打包时预选新增和变更任务，支持逐项勾选与按搜索结果全选。核验来源版本的完整运行。PDS 的 releases 面向审批或发布人员。沿用全站环境，展示审批链路和当前处理人，审核和发布上线单。Ctrl+S 提交开发草稿。数据基线与数据运维共用运维版本。
  打包冻结任务和工作流参数、绑定调度与数据基线。提交及上线时复核受影响的周期计划。审批时间和运行依据使用来源时区。配置对比按类型展示字段和变量差异。发布合并目标配置，保留目标自建基线。实例、查询与告警确认按环境隔离。
  提单成功后，源环境锁定所属主流程、子流程和任务。提交人和管理员都不能抢锁或解锁。审批驳回、发布成功或提交人撤回后自动解锁。
  上线单禁止自审。审批通过后，保留 PDG 与打包权限的开发可发布本人单据。有发布权限的管理员和超级管理员也可发布，包括审批人本人。审批通过后直接点击目标环境发布按钮。
  PDS 对缺少运行依据的待审批旧单核对原包与提交前的完整运行。审批通过后单独保存补验依据，保留原包。
  services.pdg.storage 保留 .pda-data/pdg-demo 以兼容程序包。新库默认创建空工作区。仅首次显式开启 services.pdg.import_legacy 时导入旧文件。
  开发目录最多五层。工作流内可混排任务和子工作流。单击选中节点，双击打开任务或子工作流。运行前自检当前目标和依赖。提交前检查整个工作区。修复草稿可撤销。运行进度和日志来自服务端。运维列表与详情显示手动发起人，定时派发显示系统。基线按完整实例计算任务与子工作流结果。基线按账号通知负责人。PDA 消息中心按调度时区展示告警和恢复。新标签页定位依赖图和节点日志。运维详情区分排队、运行、上游阻塞和重跑来源。旧 projectQuery 地址转 PDQ。PDG 保留已有查询快照。
  本机导入数据不进入 Git 或构建产物。
- docs/ 集中存放产品、技术与后续开发文档。新增文档同步维护 docs/README.md 和 docs/AGENTS.md。
- 数据方案/ 存放汇报、预算、经营分析、行业报告和大屏样例，不参与构建。
- bin/ 存放本机构建产物，Git 忽略此目录。

## 配置与构建

- metrics 按环境绑定 StarRocks 库或只读离线文件。独立分析账号成对声明 username 和 password 引用。离线来源按文件身份排重。默认不注入数据。指标执行与发布见 docs/指标执行与发布.md。
- config.yaml 声明地址、API 前缀、前端代理、连接、日志和身份来源。agent 按环境读取模型地址、名称、密钥引用和 tool_calling 工具协议。空配置停用。默认平台密码登录。
- 首次在终端执行 `go run ./backend/pda-open-engine-app -init-admin`。只向指定变量文件追加 admin 的 bcrypt 哈希。未设置密码时拒绝启动。
- identity.catalogs 按环境声明授权元数据。缺省为空，不提供数据行。前端不为服务端空集合补记录。
- .env.example 是后端变量模板。config/ 优先读进程变量，再读 YAML 同目录的 .env。-env 指定的文件取代默认文件。MySQL 模式要求 MYSQL_PASSWORD，兼容 PDA_MYSQL_PASSWORD。
- data.business 默认 mysql。data.mysql 指向平台公共库。各环境独立分库，可跨实例部署。账号、基础角色、会话、全局配置、审计和跨环境上线单共用。业务授权、申请、数据和执行记录按环境分库。data.redis.databases 为启用环境分配独立逻辑库。环境差异摘要只进源环境 Redis。
- backend/common-open-engine/storage/ddl/ 定义公共库。ddl/environment/ 定义各环境库。两套脚本各自按编号追加。表名用 src_opr_实体_f，SQL 使用库名限定表名。读 docs/MySQL业务库与迁移.md。
- identity.storage 仅供离线 sqlite 使用。services.pdg.storage 保存程序包和旧数据。协作规则见 docs/PDG协作发布与联调.md。
- environments.enabled 控制全站可用环境和上线顺序。首项承担开发。environments.databases 指定各环境库名。environments.connections 按环境指定独立地址、账号和密码引用。整组留空沿用公共池。
- 同连接写入使用本地事务。跨实例写入由公共库记录决策，环境库使用 XA 分支。独立连接要求 MySQL 8.0.29+ 且开启 xa_detach_on_prepare。
- execution.pdg.scheduler_scope 默认 all。启用环境各有调度循环、执行额度和时区。execution.stages 可单独关闭调度或配置执行器。
- environments.runtime 指定旧版顶层云配置与探针所属环境。分进程部署可设 scheduler_scope 为 runtime。Oceanus 默认关闭。
- execution.pdg 默认 preview，按分钟编排与校验。execution.pdq 默认 local，不含业务表。starrocks 模式要求 MySQL 业务库和环境分析库。两个服务按需独立启用 dlc。见 docs/PDG与PDQ运行手册.md。
- go.mod 声明唯一 Go 模块 `pda-open-engine`。内部导入统一使用 `pda-open-engine/backend/...` 和 `pda-open-engine/shared/...`。go.sum 校验第三方依赖。
- build.ps1 调用 `pnpm run build` 同步锁定的依赖并构建前端，再编译六个程序。
- README.md 提供快速启动和文档入口。
- docs/MODULES.md 记录 V1.0 模块定位、功能分组、职责边界、操作路径和已确认的产品规则。
- .gitignore 排除本地变量文件、生成文件和 IDE 配置。保留根目录 .env.example。

业务包通过 common.Service.Register 扩展子路由。独立入口与主入口共享业务包。
业务包不依赖主应用。前端不导入后端源码。新增代码按职责放入已有层。

产品、架构、开发和测试按 [团队分工与验收](docs/开发指南.md#团队分工与验收) 交接。优先复用既有流程。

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
