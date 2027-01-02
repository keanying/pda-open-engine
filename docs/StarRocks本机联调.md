<!--
[INPUT]: backend/test/starrocks、本机 8089 主入口及 web-open-engine/test 下的实库脚本。
[OUTPUT]: 复现 8089 三环境分库、逐级上线、模型采集、标签计算、问数转 API、定时恢复、权限审批和浏览器验收。
[POS]: 开发联调手册。配合指标执行与发布及指标场景回归使用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
# StarRocks 本机联调

[文档中心](README.md) · [普通 API](普通API执行与联调.md) · [指标执行与发布](指标执行与发布.md) · [场景回归](指标场景回归.md)

## 先看结果

打开[开发环境即席查询](http://127.0.0.1:8089/?env=dev#/query)。使用本机账号 `alice`。
密码取自 `bin/starrocks-local/access.json` 的同名字段。
检查查询来源为 StarRocks。查询通过 Go 主入口执行。
门票、退款、目标和计划使用专用样本。

| 入口 | 操作 | 核对 |
| --- | --- | --- |
| PDT 模型管理 | 查看「业务本体」中的「经营日期」 | 每日成交按日，分月计划按月 |
| PDT 模型管理 | 打开「关系画布」，点选「城市 归属 省份」 | 景区 → 城市 → 省份。对照表为 region |
| PDQ SQL 查询 | 使用[关联聚合](PDQ即席分析与API联调.md)查询景区收入和买家 | 4 行。景区 A 收入 15000 分，买家 2 人 |
| PDQ 模型查询 | 门票售票明细选择编号和金额，按金额降序，数字条件至少 5000 分 | 返回 4 行。转为 API 后保留条件和顺序 |
| PDQ 指标查询 | 选净支付、买家数、人均净支付和景区行政归属 | 从贵州下钻到贵阳和景区，再上卷 |
| PDQ 指标查询 | 勾选实际成交额、月度计划和计划差额 | 追加经营日期分组和 `2026-11` 筛选 |
| PDT 标签计算 | 搜索 `regional`，打开「景区净支付 · 每分钟」详情 | 确认最近成功时间和批次 |
| PDQ 指标查询 | 选择「引用计算任务」，选景区净支付 | 核对批次号与省市景区各层 |
| PDD API 目录 | 按[售票示例](普通API执行与联调.md)新建 SQL 接口。试运行、发布、订阅并发送请求 | 景区 A 收入 15000 分，买家 2 人。清空景区参数后合计 34000 分 |
| PDD 指标 API | 选「11 月成交对账 · 定时」，预览后点击贵州 | 确认两层返回相同的 batch 和月份 |
| PDD 指标 API | 选「成交与月度计划」，填 `2026-11`。点「请求示例 → 看 JSON」，再点「预览响应」 | 在表格点贵州下钻。核对两座城市、月份与响应 JSON |

## 独立实例

[拓扑](../backend/test/starrocks/compose.yaml)使用 [StarRocks 官方一体镜像](https://github.com/StarRocks/starrocks/blob/main/docker/dockerfiles/allin1/README.md)。
本次单节点实测 `current_version()` 返回 `4.0.6-45fdede`。
FE 与 BE 放在同一容器。Docker Desktop 本次分配约 4 GiB。

| 服务 | 宿主机回环端口 | 职责 |
| --- | --- | --- |
| StarRocks 4.0.6 | 9030 | 三个分析库各自有七张业务表和一张结果表。仅开发库装入样本 |
| MySQL 8.4.8 | 13306 | `pda_sr` 保存账号、角色、会话、审计和上线单。各环境分库存放授权、业务记录、指标、订阅与批次指针 |
| Redis 7.4.7 | 16379 | 逻辑库 0 存平台缓存。三个环境分别使用 1、2、3 |
| PDA | 8089 | Go 主入口嵌入 Vue。环境地址显式包含 dev、pre 或 prod |

[专用配置](../backend/test/starrocks/config.yaml)独立于根目录的 `config.yaml` 和 `.env`。
普通 API、指标链路和即席查询按环境选取 StarRocks 连接池。
PDG 的通用执行器使用 preview。调度器每分钟检查到期的指标任务。
PDQ 选择 `starrocks`。SQL、模型和组合指标共用环境绑定与数仓并发额度。
平台只读查询由 PDQ 提供。本机样本的[即席查询](http://127.0.0.1:8089/?env=dev#/query)使用开发环境。需要[单独启动 PDQ](PDQ即席分析与API联调.md#单独启动-pdq)时，另留出本机 8083 端口。
此链路无需 DLC 和 Kafka。全站探针中的 Kafka 未配置为可用服务。
三个分析账号只能读取各自的库。写权限限于本库结果表的 INSERT 和 DELETE。

| 环境与入口 | MySQL 业务库 / 账号 | StarRocks 分析库 / 账号 | Redis |
| --- | --- | --- | --- |
| [开发 · 数据开发](http://127.0.0.1:8089/?env=dev#/development) | pda_sr_dev / pda_it | pda_sr_analytics / pda_metric | 1 |
| [预发 · 上线审批](http://127.0.0.1:8089/?env=pre#/releases) | pda_sr_pre / pda_it_pre | pda_sr_analytics_pre / pda_metric_pre | 2 |
| [生产 · 上线审批](http://127.0.0.1:8089/?env=prod#/releases) | pda_sr_prod / pda_it_prod | pda_sr_analytics_prod / pda_metric_prod | 3 |

同一端口使用 `X-PDA-Environment` 标明请求环境。服务端复核当前环境授权。
开发账号沿用公共库连接。预发与生产分别配置 `environments.connections`。
分析库仅指定库名时沿用公共连接。使用独立账号时，成对填写 `metrics.<环境>.username` 和 `password` 变量引用。
超级管理员可访问三个环境。其他角色的数据范围逐环境授予。
三套目录使用同一组表结构。开发环境的业务行、任务实例、权限和密钥不会随上线包复制。

## 首次运行

在项目根目录使用 PowerShell。先启动 Docker Desktop 的 Linux 容器模式。
需要 Go、Node、pnpm 和本机 Chrome。先核对上表四个端口空闲。
下列命令复用本机生成的随机凭据。不要打印或提交凭据。

```powershell
pnpm --dir web-open-engine run build
go run ./backend/test/starrocks
go build -o bin/starrocks-local/pda.exe ./backend/pda-open-engine-app
Push-Location .\bin\starrocks-local
try { .\pda.exe -config config.yaml -env .env } finally { Pop-Location }
```

启动脚本在 `bin/starrocks-local` 生成配置和变量文件。
`access.json` 保存测试账号与数据库密码。`docker.env` 仅供独立 Compose 项目使用。
`stage-access.json` 单独保存预发和生产库的密码。
更新旧联调目录时，保留原凭据和数据卷，重新执行上述初始化和构建。
初始化会重新生成专用配置。自定义配置请先备份。
`.env` 供主入口使用。此目录由 Git 忽略。保留它和对应数据卷。
请勿设置同名的 `PDA_IT_*` 进程变量。

在第二个终端运行场景。完整运行需跨越数个整分钟。
首次运行会登记指标和本体、创建任务、发布并订阅接口。
也可先用快速模式初始化。两个模式按需选择。

```powershell
pnpm --dir web-open-engine run test:starrocks --quick
pnpm --dir web-open-engine run test:starrocks
```

- [客户端](../web-open-engine/test/starrocksClient.js)分开登录管理员和开发者。应用请求不带浏览器会话。密钥只保存在本机 `xpftkey.local`。
- [快速模式](../web-open-engine/test/starrocksScenarios.js)读取真实自动批次，刷新两次预计算。它不改源表。专用账号 `scope_a` 验证行权限，测试结束后撤销其临时密钥和订阅。
- 完整模式先暂存并移除一条异常月份，再临时修改退款、日成交和编码三行，最后复原。请单独运行。执行期间不要修改样本、手工刷新任务或同时运行演示。
- 源表按景区与日月两组分别初始化。每组全空时才写入。脚本被强行中止后，先核对样本。如果确定要重写样本主键，用 `go run ./backend/test/starrocks -seed`。该命令不会移除新增行。

## 三环境逐级上线

先完成上面的快速初始化，等待其他样本测试结束。使用第二个终端。

```powershell
pnpm --dir web-open-engine run test:starrocks:roles --setup
pnpm --dir web-open-engine run test:starrocks:stages --publish
pnpm --dir web-open-engine run test:starrocks:stages
```

[验收脚本](../web-open-engine/test/stageScenarios.js)只针对本机 8089。
首次带 `--publish` 创建「三环境发布验收」。两个 SQL 节点为「来源校验 → 结果核对」。
若同名任务的内容或依赖不符，脚本终止。后续复验省略 `--publish`。

1. 开发在开发环境运行完整工作流并打包。管理员到预发环境审批，再发布。
2. 运维在预发环境运行完整工作流。开发依据这次运行提交生产上线单。
3. 管理员在生产环境审批并发布。运维在[生产数据运维](http://127.0.0.1:8089/?env=prod#/operations)核对两节点成功。
4. 复验按上线单的来源版本查找冻结实例。移动画布节点不改变已发布的运行依据。

PDG 使用本机 `preview`，只校验依赖、脚本和参数，不向腾讯 DLC 提交任务。
脚本另由 PDQ 在各自的 StarRocks 实际执行两条常量 SQL，两条均返回 42。
同时核对普通、分析师、开发、运维、管理员和超级管理员的授权。
验证开发不可直发生产，运维不可审批或发布，未审批不可发布。
带 `--publish` 时用随机样本键核对三库分离。开发查不到该键，预发读到 71，生产读到 93。
脚本结束时清理本次临时样本。跨环境的查询快照和实例应返回 404。

## PDT 模型到标签

[模型与标签联调](PDT模型与标签联调.md)从 `day_trade` 的三列开始。运行 `test:starrocks:pdt` 和 `test:starrocks:pdt:browser`。该流程核验日月组合、自动调度、单项授权、版本订阅与三页金额。
主服务统一端口为 8089。独立 PDT 使用 8082。
[本机 AI](AI小数与公共Agent.md)可选，推理服务使用 18091。浏览器专项加 `--ai`。

## PDQ 查询与转 API

按[即席分析与 API 联调](PDQ即席分析与API联调.md)运行 `test:starrocks:pdq`、`test:starrocks:pdq:browser` 和 `test:starrocks:roles`。
使用 `test:starrocks:pds` 复验[审批、重查、导出与回收](PDQ即席分析与API联调.md#权限全流程验收)。先初始化八类角色，首次运行该脚本时追加 `--setup`。
这三组用例与修改源表的完整指标回归串行执行。

## 普通 API 验收

完成上方快速模式后，依次执行两个命令。不要与其他实库脚本同时运行。

```powershell
pnpm --dir web-open-engine run test:starrocks:endpoints
pnpm --dir web-open-engine run test:starrocks:endpoints:browser
```

第一项核对授权、版本、复杂参数和精确金额。第二项在浏览器操作三种来源。
脚本下线并删除本轮临时接口，保留已有接口。手工步骤见[普通 API 执行与联调](普通API执行与联调.md)。

## 浏览器演示

完成场景初始化后执行。默认在 1440 × 940 下验证。
加 `--show` 后使用本机窗口展示点击过程。完成后窗口留在月度 API 下钻结果。
关闭演示窗口结束进程。可设置 `PDA_TEST_BROWSER=msedge` 使用 Edge。

```powershell
pnpm --dir web-open-engine run test:starrocks:browser
pnpm --dir web-open-engine run test:starrocks:browser --show
```

[页面脚本](../web-open-engine/test/starrocksBrowser.js)记录每一步。
无头截图在 `bin/starrocks-local/screens`。可见窗口截图在 `bin/starrocks-local/visible`。
脚本核对目录返回、请求参数、接口管理和响应页签。检查列名、月份、金额、层级、页面异常和弹窗溢出。
查看 `09a-接口目录.png`、`17-月度接口筛选.png` 和 `18-月度接口下钻.png` 核对列表与调试页面。

## 对账口径

[景区样本](../shared/samples/geography.sql)中，售票点 `001` 和 `002` 都属于景区 A。
[独立 SQL](../backend/test/starrocks/oracle.sql)把退款记为负数流水后重算。
引擎先按各表粒度聚合，再对齐相同键。两种算法逐行对比。

| 省份 | 城市 | 景区 | 净支付（分） | 去重买家（人） |
| --- | --- | --- | ---: | ---: |
| 贵州 | 全部 | 全部 | 27500 | 3 |
| 贵州 | 贵阳 | 全部 | 20000 | 2 |
| 贵州 | 贵阳 | A | 13000 | 2 |
| 贵州 | 贵阳 | B | 7000 | 1 |
| 贵州 | 安顺 | 全部 | 7500 | 2 |
| 贵州 | 安顺 | C | 7500 | 2 |
| 云南 | 全部 | 全部 | 3000 | 1 |
| 云南 | 昆明 | 全部 | 3000 | 1 |
| 云南 | 昆明 | D | 3000 | 1 |

- U1 在贵州两个城市都购票。省级买家重新去重后为 3 人。人均净支付为 `27500 ÷ 3 = 9166.6666666667` 分。
- 门票明细和城市目标按各自来源汇总。贵州支付 30000 分，目标 50000 分。最细只能到城市。请求景区返回 `4002`。
- `scope_a` 只获准查看 A 对应的两个售票点和 A 的退款。上卷到贵州仍只有 13000 分、2 人。该账号不能读取全量批次。撤销订阅后调用返回 `4031`。

[时间样本](../backend/test/starrocks/calendar.sql)将 DATE 日成交与 VARCHAR 月计划映射到同一经营日期。
时间粒度见[业务本体](业务本体与指标语义.md#时间概念与共同周期)。
月份筛选同时作用于两张表。按市下钻保留选中的月份。

| 时间与范围 | 成交（元） | 计划（元） | 成交减计划（元） |
| --- | ---: | ---: | ---: |
| 2026-11 贵州 | 242.20 | 260.00 | −17.80 |
| 2026-11 贵阳 | 200.01 | 220.00 | −19.99 |
| 2026-11 安顺 | 42.19 | 40.00 | 2.19 |
| 2026 全年贵州 | 392.21 | 362.01 | 30.20 |
| 2026-12 云南 | 9007199254740993.17 | 9007199254740993.10 | 0.07 |

只查成交时，`2026-11-30` 合计 118.75 元。查询原始 DATE 分组时日期不含时区后缀。
日月混合时选择日粒度，PDQ 返回 HTTP 422。月度 API 传入日值返回 `4002`。
页面表格按精确文本显示。元至少展示两位小数。正式接口返回 JSON 数值。大额对账请读取原文或用十进制解析器。

## 独立调用接口

普通 API 按发布路径调用，如 `/api/v1/tickets/revenue`。指标 API 的 `GET` 和 `POST` 统一走 `/api/pdd/invoke`。用密钥调用，无需传登录 Cookie。
开发会话点「预览响应」会单独审计。它不能代替应用调用验收。

| apiId | 方法 | 读取方式 |
| --- | --- | --- |
| `region_net` | POST | 实时净支付、买家和人均净支付 |
| `region_batch` | GET | `regional` 自动计算的固定批次 |
| `region_target` | GET | 门票与城市目标 |
| `monthly_sales` | POST | 成交与计划，可传 `params.biz_date` |
| `november_report` | GET | `november` 按 2026-11 固定筛选，每分钟计算省市两层 |
| `monthly_batch` | GET | `calendar` 手动预计算的固定批次 |

以下命令适合 PowerShell 7。直接请求本机，绕开系统代理。
`.Content` 保留原始精度。代码不打印密钥。

```powershell
$uri = 'http://127.0.0.1:8089/api/pdd/invoke'
$headers = @{
  'X-PDA-Environment' = 'dev'
  xpftkey = (Get-Content -Raw bin/starrocks-local/xpftkey.local).Trim()
}
$body = '{"apiId":"monthly_sales","level":"city","path":{"province":"贵州"},"params":{"biz_date":["2026-11"]}}'
(Invoke-WebRequest -NoProxy -Uri $uri -Method Post -Headers $headers -ContentType 'application/json; charset=utf-8' -Body $body).Content

$province = [uri]::EscapeDataString('贵州')
$city = [uri]::EscapeDataString('贵阳')
$query = "apiId=region_batch&level=scenic&path.province=$province&path.city=$city"
(Invoke-WebRequest -NoProxy -Headers $headers -Uri "${uri}?$query").Content
```

固定批次翻页或钻取时，传回首次响应的 `batch`。
跨批次返回 `4091` 时，回到第一页获取新批次。
不同层级分别计算去重和比值。禁止把下层比值相加。

## 故障与恢复

下表记录 2027-01-01 本机实测。时间使用 UTC，页面使用浏览器所在时区。
两个定时任务均由服务端按分钟触发。对账时使用接口响应中的批次号。

| UTC | 景区净支付（贵州，分） | 11 月成交（贵州，元） | 结果 |
| --- | ---: | ---: | --- |
| 03:55 | 27500 | 242.20 | 样本基线 |
| 03:56 | 27200 | 244.20 | 两项任务分别切换批次 |
| 03:57 | 27200 | 244.20 | 景区任务失败并沿用上一批。11 月任务独立换批 |
| 03:58 | 27500 | 242.20 | 数据恢复后，两项任务自动生成新批次 |

手动预计算的 11 月成交在上述三次调度中保持 242.20 元。
它与实时查询和定时结果各有独立的刷新时间。

| 连续动作 | 判定条件 |
| --- | --- |
| 临时写入 2099-13 的贵阳计划 | 按年查询返回 HTTP 422，预计算保留上一批。清理该行后恢复 |
| 把 A 的退款改为 2300 分，贵阳 11 月 30 日成交增加 2 元 | 实时净额立即为 27200 分，成交 244.20 元。原批次保留 27500 分和 242.20 元 |
| 等到下个整分钟 | 净额 27200 分。11 月贵州成交 244.20 元，贵阳 202.01 元。旧批次续页返回 `4091`，旧分片完成清理 |
| 临时清空 `001` 的景区编码 | 景区任务进入 failed，上一完整批次仍可读。不依赖售票点的 11 月对账仍能自动刷新 |
| 恢复三条样本，等待下一次整分钟计算 | 两项任务都进入 ready。贵州净额 27500 分，11 月成交回到 242.20 元 |

复测后核对七张业务表。门票 6 行，退款 3 行，售票点 5 行。
行政归属 4 行，城市目标 3 行，日成交 6 行，月计划 5 行。
确认临时月份 `2099-13` 已移除。确认售票点 `001` 仍映射到 A。
A 的退款为 2000 分。11 月 30 日贵阳成交为 76.56 元。

执行下列实库用例，核验 2200 行跨语句分片、精确回读和缺片拒读。
用例只清理自己生成的随机批次。默认测试跳过本机依赖。

```powershell
$env:PDA_TEST_STARROCKS_LOCAL = '1'
try {
  go test -count=1 -overlay backend/test/overlay.json -run '^TestStarRocksLocalParts$' -v ./backend/common-open-engine/metrics
} finally {
  Remove-Item Env:PDA_TEST_STARROCKS_LOCAL
}
```

## 保留数据后停止或重启

先停止本次启动的主入口，再从项目根目录停止容器。
不要删除卷或凭据文件。下次执行联调启动命令会沿用原卷。
若二进制仍在使用，请先停止对应进程再替换文件。

```powershell
docker compose --project-name pda-starrocks-local --env-file bin/starrocks-local/docker.env -f backend/test/starrocks/compose.yaml stop
```

## 验收边界

单节点对账覆盖真实驱动、存储和应用权限。
未验证多副本切换、生产数据量、性能上限和并发写入下的跨表快照。
StarRocks 各来源按语句读取。完整批次保证输出齐全。
若要求同一业务时点，上游需先冻结来源分区或统一水位。
