<!--
[INPUT]: PDQ 查询协议、StarRocks 联调配置、PDS 角色、指标目录和 PDD 调用契约。
[OUTPUT]: 用同一批样本复验检索重连、分享标识、SQL 缺权申请、对话选源与多轮钻取、SQL、模型、跨粒度指标与转 API。给出可核对的结果与权限边界。
[POS]: 从即席分析进入数据服务的操作与回归手册。环境启动见 StarRocks本机联调.md。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
# PDQ 即席分析与 API 联调

启动[本机联调环境](StarRocks本机联调.md)。使用开发环境 `dev`。
先按该手册初始化共享指标和授权。打开[即席查询](http://127.0.0.1:8089/#/query)。
左侧保留一棵 SQL 文件树。文件只在已有 `shared: true` 时标注「已分享」。
文件名、目录和更新时间显示在编辑器上方。窄屏优先保留文件名。
从工具栏打开「模型查询」或「指标查询」。右侧为 AI 小数。
授权模型、指标和计算任务在原位标记其他账号登记的条目。
操作权限由 PDS 判定。
执行成功后，检查结果栏的数据来源为 StarRocks。

## 配置和权限

根配置保留 `local`。该模式没有预置业务表。
[专用配置](../backend/test/starrocks/config.yaml)使用 `starrocks`。
已有环境按以下顺序接入。

1. 启用 MySQL 业务库。配置 `data.starrocks` 的连接。
2. 令 `metrics.dev.database` 指向开发环境的分析库。
3. 在 `identity.catalogs.dev` 登记模型、字段与标签。授予账号所需的模型、字段、行和标签范围。
4. 设置 `execution.stages.dev.pdq.mode: starrocks`。仅配置运行环境时也可用 `execution.pdq.mode`。重启进程。
5. 核对 `GET /api/pdq/queries/options`。环境头为 `X-PDA-Environment: dev`。`mode` 应为 `starrocks`。`models` 只列出可查的模型名和字段。他人登记的模型额外返回 `shared: true`，不返回负责人账号。

缺少分析库绑定时，服务拒绝启动。查询失败不会回退到本地数据。
PDG「数据查询」复用同一执行入口。工作流的执行器由 PDG 单独配置。

| 角色 | 业务入口和本次检查 |
| --- | --- |
| 普通 | 工作台和本人申请。直接访问查询接口返回 403 |
| 开发 | PDA、PDT、PDQ、PDD、PDG。可查询、转接口和打包上线。上线单须他人审批 |
| 运营、产品、分析师 | 工作台、PDT、PDQ。可发起本人申请。无 PDD 转接口权限 |
| 管理员 | 全部业务模块。日常授权、数据审批、上线审批和发布、审计 |
| 超级管理员 | 全部业务模块和管理权限。未授予数据时，模型目录仍为空 |
| 运维 | 全部业务模块。仅运维审批。不能审批上线、发布或创建 API |

角色给出功能上限。账号授权可以进一步收窄范围。
转接口要求 PDD、查询和开发功能。导出单独授权，所有等级均须审批。
见[安全中心](PDS安全中心.md)和[角色定义](../shared/permissions.json)。

## 手写 SQL 缺权申请

使用联调开发账号。该账号可查 `ticket` 的 `poi`、`cents` 两列。
打开自己的 SQL 文件。工具栏无常驻申请按钮。
逐条输入并按 Ctrl+Enter 运行。

| 当前语句 | 预期操作 |
| --- | --- |
| `SELECT poi FROM ticket` | 显示授权行。无弹窗 |
| `SELECT missing FROM ticket` 或 `SELECT FROM ticket` | 只在查询日志显示错误 |
| `SELECT buyer FROM ticket` | 弹窗预选未授权的 `buyer`。保持原行范围。按 Esc 取消并返回编辑器 |
| `SELECT city FROM day_trade` | 若未获该模型权限，弹窗预选 `city`。可限定行。选 30 天，填用途，提交后留在原文件 |

弹窗只响应当前 SQL 执行返回的 `access`。不从错误文案猜测权限。
首次申请模型或追加字段都走 [PDS 本人申请](PDS安全中心.md#申请审批与回收)。
每张申请单对应一个模型。多表同时缺权时先申请当前提示的模型。
StarRocks 预选显式引用且未获授权的列。整表计数等未指定列的查询需自行勾选。
本地只读模式只定位模型，字段由申请人选择。审批通过后主动重跑。
切换文件、修改查询、浏览历史、模型选列或对话生成均不触发申请。
联调后撤回本次测试单，保留账号原有范围。
角色脚本在 `bin/starrocks-local/screens/analysis/` 保存补列、首次申请和 375 像素窄屏的弹窗图。

## 单独启动 PDQ

[本机联调](StarRocks本机联调.md)已生成配置和环境变量后，在根目录执行以下命令。
独立实例只监听 `127.0.0.1:8083`。主入口和前端继续使用 8089。
从提交到读取结果均访问同一实例。

```powershell
go build -o bin/starrocks-local/pdq.exe ./backend/pdq-open-engine/cmd
Push-Location .\bin\starrocks-local
try { .\pdq.exe -config config.yaml -env .env } finally { Pop-Location }
```

## AI 辅助查询

先配置 [AI 小数](AI小数与公共Agent.md)。在「查询范围」选 `day_trade` 生成城市汇总，采用后运行。核对三行成交额，点击撤销。多语句文件按光标定位。
点「新对话」，保持自动选择，逐句发送下列问题。每次点击「运行查询」才读取结果。提问和钻取不改当前 SQL 文件。

| 问题 | 联调样本的核对结果 |
| --- | --- |
| 按景区看退款金额和售票记录数 | A 为 2000 分、2 条。B 为 NULL、1 条。C 为 500 分、2 条。D 为 1000 分、1 条 |
| 改成按城市 | 先把售票点映射到景区，再按行政归属汇总。返回昆明、安顺、贵阳三行 |
| 只看贵阳 | 贵州、贵阳、2000 分、3 条。点击贵阳查看景区。上卷回城市后数值相同 |
| 加上买家数 | 保留贵阳和售票记录数，再显示 2 名去重买家 |

在浏览器运行 `pnpm --dir web-open-engine run test:starrocks:pdt:browser --ai`。脚本用 `COUNT(poi)` 核对非空字段计数。第四轮仅传最近两问和上轮方案。用独立 SQL 的 `COUNT(DISTINCT buyer)` 核对城市去重。修改临时列名或标签版本的副本后重试，均应返回 409。脚本不更改真实版本。对话示例、追问与下钻截图保存在 `bin/starrocks-local/screens/pdt/`。

若要从物理表开始验算，[PDT 模型与标签联调](PDT模型与标签联调.md)给出五个城市月份的独立 SQL。

## SQL 查询到普通 API

新建 SQL 文件，输入以下语句。金额单位为分。

```sql
SELECT c.scenic AS scenic,
       SUM(t.cents) AS revenue_cents,
       COUNT(DISTINCT t.buyer) AS buyers
FROM ticket t JOIN codes c ON t.poi = c.poi
GROUP BY c.scenic
ORDER BY revenue_cents DESC
```

| 景区 | 售票额（分） | 去重买家数 |
| --- | ---: | ---: |
| A | 15000 | 2 |
| C | 8000 | 2 |
| B | 7000 | 1 |
| D | 4000 | 1 |

1. 在语句内按 Ctrl+Enter。含多条语句时，只运行光标所在的一条。
2. 点击「转为 API」。PDD 带入最后一次成功执行的语句。只移动光标不会更换来源。改动正文后须重新运行。
3. 选 GET，填写名称和未占用的路径。核对三个输出列，保存草稿。
4. 进入「调试」点「试运行」。核对上表后发布并订阅该版本。
5. 按[普通 API 契约](普通API执行与联调.md)调用发布路径。传入 `apiId`、环境头和当前环境的 `xpftkey`。请求不带平台会话。POST 使用 JSON 请求体。

PDQ 和 PDD 共用受限 SQL 编译器。支持单条 SELECT、非递归 WITH、受支持的关联、分组、排序及整数 LIMIT。
每张表先按授权限制行和字段，再关联聚合。编译器只使用授权标识符和绑定值。
SQL 正文最长 32 KiB，最多 2048 个词法单元和 128 个输出列。
建议为表达式显式指定唯一别名。缺省时使用 `column_序号`。
并列行在 LIMIT 前按输出列补齐排序。跨页不读取隐藏列作为排序键。

## 模型查询

有 PDA、PDT 和 PDQ 查询权限时，在顶栏搜索 `ticket`。
点击「模型查询」。PDQ 按编码预选模型。连接失败后点「重新连接」。
没有 SQL 文件也能重试。连接成功时不新建文件，不发起查询。

选择「门票售票明细」并取消勾选 `buyer`。

| 选择 | 结果 | 转入 PDD 的来源 |
| --- | --- | --- |
| `poi`、`cents` | 6 行，保留编号前导零 | 模型，仅选这两列 |
| 仅 `cents` | 3000、4000、5000、5000、7000、10000 | 模型，按金额排列 |
| 上述两列，金额至少 5000，降序 | 001/10000、003/7000、002/5000、004/5000 | 自定义 SQL，保留固定条件和排序 |

条件值选择「数字」或「文本」。编号用文本。多条条件同时满足。
「转 SQL」将生成的语句保存为新查询文件。
PDQ 使用分页快照。普通 API 每次调用按调用方权限重新查询。
核对时保持源表、条件和权限一致。大额数据按十进制原文对账，如 `9007199254740993.17`。

## 跨粒度指标转服务

1. 打开「指标查询」，勾选实际成交额、月度计划和计划差额。
2. 选择景区行政归属。按经营日期分组，周期选择月。筛选 `2026-11`。
3. 点击「查询指标」，从贵州下钻到城市。成交额先按日汇总到月，再与月度计划对齐。
4. 点击「转为指标 API」。复核实时计算、城市层级、贵州和月份。固定条件不作为开放参数。
5. 发布并为当前版本授权订阅。返回原查询时保留先前的下钻位置。
6. 若选择「引用计算任务」，沿用任务版本。下钻到局部范围后须先回到完整批次再发布，避免误放大范围。

| 区域 | 实际成交（元） | 计划（元） | 差额（元） |
| --- | ---: | ---: | ---: |
| 贵州 | 242.20 | 260.00 | -17.80 |
| 贵阳 | 200.01 | 220.00 | -19.99 |
| 安顺 | 42.19 | 40.00 | 2.19 |

联调脚本的首次发布使用 `pdq_nov_city`。向 `POST /api/pdd/invoke` 提交以下请求体。沿用环境头和调用密钥。

```json
{"apiId":"pdq_nov_city"}
```

核对 `code` 等于 0，`total` 等于 2。以下为 `data` 的关键列。

```json
[
  {"city":"安顺","biz_date":"2026-11","trade":42.19,"budget":40,"balance":2.19},
  {"city":"贵阳","biz_date":"2026-11","trade":200.01,"budget":220,"balance":-19.99}
]
```

按省份上卷，仍只返回贵州。跨省下钻或改写固定月份均返回 `4002`。
日粒度与月计划不兼容。此组合只能按月或年汇总，不能把月计划拆到每一天。
完整查询协议见[运行手册](PDG与PDQ运行手册.md#pdq-查询协议)。指标版本和重算见[指标执行与发布](指标执行与发布.md)。

## 截断、导出和权限回收

使用单独的测试业务库和测试账号。保留本机演示账号的授权。
将 `execution.pdq.max_rows` 设为 2，启用 StarRocks。授予以下范围。

- 允许查询和申请导出。模型为 `ticket`，字段为 `poi`、`cents`。
- 行范围为售票点 `001`、`002`、`003`。

执行 `SELECT * FROM ticket ORDER BY cents DESC`。
快照返回 `001/10000`、`003/7000`。核对 `truncated` 为真。
向 `POST /api/pdq/queries/{id}/exports` 只提交第 0 列。

```json
{"columns":[0],"format":"CSV","reason":"只核对售票点编号"}
```

审批前禁止下载。申请人不能自审。管理员审批后，只有申请人可以下载。
文件只含 `poi`。重复提交同一列应返回 422。
回收业务数据权限后，旧快照返回 404，下载返回 403。本人申请状态为 `invalid`。

## 场景回归

只在 [8089 专用实例](StarRocks本机联调.md)执行。安装仓库前端依赖和本机 Chrome。
在根目录逐项运行，避免与修改样本的脚本同时执行。

```powershell
pnpm --dir web-open-engine run test:starrocks:pdq
pnpm --dir web-open-engine run test:starrocks:pdq:browser
pnpm --dir web-open-engine run test:starrocks:roles --setup
pnpm --dir web-open-engine run test:starrocks:roles
```

- [接口对账](../web-open-engine/test/analysisScenarios.js)复核授权、分页、空值、精度、排序与独立 SQL。回收本次普通 API。
- [页面操作](../web-open-engine/test/analysisBrowser.js)检查选择、保存、调试、发布、订阅和正式发送。首次发布城市指标示例，后续核对已有版本。截图在 `bin/starrocks-local/screens/analysis/`。
- [八类角色](../web-open-engine/test/roleScenarios.js)逐一核对入口、审批和数据范围。开发账号还从 PDG 预览同一张表。验证窄屏选择期限、取消与原地申请，只撤回本次提交的测试单。
- `--setup` 仅首次使用。脚本复用专用超级管理员，创建其余七类 `pdq_it_*` 账号。随机密码仅写入 `bin/starrocks-local/*.local`。请勿将联调账号、密钥或运行记录提交到仓库。
- [全量回归](开发指南.md)覆盖公共库、环境分库、前端与原有浏览器场景。分库用例需要临时空库。见[隔离库配置](MySQL业务库与迁移.md)。
