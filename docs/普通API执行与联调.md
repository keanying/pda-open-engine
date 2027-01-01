<!--
[INPUT]: PDD 普通接口、PDS 环境授权、metrics 执行器和独立联调样本。
[OUTPUT]: 说明修订校验、SQL 参数识别和从草稿到应用调用的操作。提供 SQL、请求、预期结果和异常排查。
[POS]: 服务开发者和调用方共用。部署见 StarRocks 本机联调。批次与层级见指标执行与发布。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
# 普通 API 执行与联调

[文档中心](README.md) · [本机 StarRocks](StarRocks本机联调.md) · [指标 API](指标执行与发布.md)

## 开始前

按[本机联调](StarRocks本机联调.md)启动独立实例并运行快速模式。
打开 [PDD → API 目录](http://127.0.0.1:8089/#/endpoints)。
确认环境为开发，目录右上角显示 `StarRocks`。

- 主程序与独立 PDD 复用同一个执行入口。`config.yaml` 的 `data.starrocks` 指定连接，`metrics.dev.database` 指定开发环境分析库。目录与版本保存在环境业务库。
- `identity.catalogs` 声明可授权的模型、字段和标签。账号需有 PDD 和 `query`。新建、试运行和发布还需 `develop`。编辑已有接口限所有者或具备 `system` 的开发者。
- 配置离线文件的环境显示 `SQLite`。未配置分析库时保留个人预览，个人记录和预览密钥不会自动迁移。服务端请求失败时页面显示错误。
- 普通 API 实时取数。需要引用计算任务、固定批次、上卷或下钻时，使用[指标 API](指标执行与发布.md)。

编辑已有接口时，页面记录打开时的服务端修订号。只恢复同一修订的本机草稿。从 PDQ 转入时还要匹配查询编号。没有编号时匹配转入的 SQL 原文。旧窗口遇到新修订的本机草稿时会停止写入并提示。其他窗口保存新修订后，重新打开接口核对内容。

SQL 参数识别忽略单引号、双引号、反引号和注释内的文本。例如 `/* :page */` 不会新增分页参数。试运行与保存均向服务端提交 SQL 原文。

## 从新建到正式调用

1. 点击「新建 API」，输入「景区售票收入」，选 GET，路径填 `/api/v1/tickets/revenue`。选择「自定义 SQL」并粘贴下方查询。
2. 识别参数。将 `scenic` 设为可空的 string。确认输出 `scenic`、`revenue_cents` 和 `buyers`，开启分页，点击「保存草稿」。
3. 打开「调试」，填 `A` 并点击「试运行」。应返回一行，收入 15000 分，买家 2 人。清空参数后应返回四行。试运行使用当前登录会话和数据权限。
4. 发布草稿，确认版本为 v1。打开详情或「订阅管理」，订阅当前版本。调用者须自行订阅，订阅不会扩大数据范围。
5. 在调试窗口切到「正式调用」。首次使用点「创建 API Key」，在关闭弹窗前复制并妥善保管。已有密钥时直接粘贴。点击「发送请求」。
6. 对照表格与响应 JSON。在[调用监控](http://127.0.0.1:8089/#/monitoring)核对 `traceId`。在接口文档下载当前线上版本的 OpenAPI。

```sql
SELECT c.scenic AS scenic,
       SUM(t.cents) AS revenue_cents,
       COUNT(DISTINCT t.buyer) AS buyers
FROM ticket t
JOIN codes c ON t.poi = c.poi
WHERE c.scenic = :scenic
GROUP BY c.scenic
ORDER BY revenue_cents DESC
```

在 StarRocks 客户端直接对账时，去掉 `WHERE` 行得到全量汇总。
只查景区 A 时，改为 `WHERE c.scenic = 'A'`。

| 景区 | 售票收入（分） | 去重买家数 |
| --- | ---: | ---: |
| A | 15000 | 2 |
| C | 8000 | 2 |
| B | 7000 | 1 |
| D | 4000 | 1 |

合计 34000 分。买家按景区去重，不能把四行买家数相加当作全域去重人数。
每页两行时，第二页返回 B、D，`total` 仍为 4。

### 独立 GET 请求

以下示例使用默认 API 前缀 `/api`。从详情复制 API ID，设置调用端环境变量
`PDA_API_ID` 与 `PDA_API_KEY`。PowerShell 示例不需要登录 Cookie。

```powershell
$headers = @{ 'X-PDA-Environment' = 'dev'; xpftkey = $env:PDA_API_KEY }
$uri = "http://127.0.0.1:8089/api/v1/tickets/revenue?apiId=$($env:PDA_API_ID)&page=2&pageSize=2"
(Invoke-WebRequest -UseBasicParsing -Uri $uri -Headers $headers).Content
```

响应示例中的追踪号为占位值。正式请求用自己的 `traceId` 对账。

```json
{
  "code": 0,
  "msg": "成功",
  "schemaVersion": "1.0.0",
  "traceId": "<traceId>",
  "version": 1,
  "page": 2,
  "pageSize": 2,
  "total": 4,
  "data": [
    {"scenic": "B", "revenue_cents": 7000, "buyers": 1},
    {"scenic": "D", "revenue_cents": 4000, "buyers": 1}
  ]
}
```

### POST 组合标签与对象数组

新建 POST 接口 `/api/v1/tickets/plan`，选择共享标签 `trade`、`budget`、`balance`。
分组选择经营日期 `biz_date` 和城市 `city`。共同周期选月。
配置对象数组 `pairs`。子参数 `month` 映射 `biz_date`，`city` 映射同名分组，均为必填字符串。
保留两个分组与三个标签，发布并订阅。请求体使用此接口自己的 ID。

```json
{
  "apiId": "<apiId>",
  "pairs": [
    {"month": "2026-11", "city": "贵阳"},
    {"month": "2026-12", "city": "安顺"}
  ]
}
```

| 月份 | 城市 | 日成交按月汇总（元） | 月度计划（元） | 差额（元） |
| --- | --- | ---: | ---: | ---: |
| 2026-11 | 贵阳 | 200.01 | 220.00 | -19.99 |
| 2026-12 | 安顺 | 0.01 | 2.01 | -2.00 |

同一对象内取交集，数组元素间取并集。两个来源各自筛选、聚合，再按完整键对齐。
该请求不应返回 11 月安顺或 12 月贵阳。传 `2026-11-30` 应返回 `4002`。
金额以 JSON 数值返回。遇到 `9007199254740993.17` 等大额时，读取响应原文或使用十进制解析器。

## 接口约定

| 来源 | 支持范围 |
| --- | --- |
| 数据模型 | 选择一个授权主模型。最多追加 8 个 LEFT JOIN。多对关联键同时匹配。每张表先按调用者的字段和行权限裁剪。 |
| 数据标签 | 使用已登记指标和确认的概念版本。保留所有分组及至少一个标签。多个模型须支持同一粒度。 |
| 自定义 SQL | 单条只读 SELECT，可用非递归 WITH、INNER/LEFT JOIN、WHERE、GROUP BY、HAVING、ORDER BY 和整数 LIMIT。建议用 AS 指定唯一列名。无名称的表达式按列序号命名。只支持执行器允许的函数和语法。 |

- [从 PDQ 转入](PDQ即席分析与API联调.md)时核对已选字段。显式排序优先。执行器按输出列补齐 LIMIT 与分页顺序。
- SQL 最长 32 KiB。使用 `:min`、`:filters.city`、`IN (:ids)` 或 `IN (:items[].city)` 绑定值。可空槽位仅用于 WHERE、HAVING。缺值时省略对应条件。SQL 数组槽位逐列展开。需要按对象成组匹配时选择模型或标签来源。
- GET 只接收 URL 中的简单参数。POST 只接收 `application/json` 对象。禁止重复名称和未声明的参数。最多定义 128 个参数，子参数最多嵌套 6 层。请求体上限 256 KiB。
- `apiId` 必填。启用分页时 `page` 默认 1，`pageSize` 默认 50、最大 500。普通 API 各页重新查询。模型和 SQL 单次最多返回 10000 行，行数据合计不超过 4 MiB。
- 正式请求同时校验环境、密钥、方法、路径、ID、当前版本订阅与数据权限。每个账号在同一环境的普通和指标 API 共用密钥。轮换或撤销会影响两类调用。服务端只留摘要。
- 编辑草稿只推进 `revision`，不改变线上内容。发布成功才推进 `version`，订阅方需重新订阅。下线后停止调用，删除前先下线。再次发布同样产生新版本。

### 管理接口

以下路径相对 `config.yaml` 的 API 前缀。管理操作使用登录会话和 `X-PDA-Environment`。
`spec.path` 只存 `/v1/tickets/revenue` 这样的相对业务路径，页面展示时加上前缀。

| 方法及路径 | 输入与效果 |
| --- | --- |
| GET `/pdd/endpoints` | 当前引擎、可见模型、草稿、线上版本、本人订阅和密钥状态 |
| POST `/pdd/endpoints/inspect` | 传 `spec`，识别可选返回列 |
| POST `/pdd/endpoints/save` | 传 `{spec,revision,publish}`。新建修订号填 0。`publish: true` 保存并上线 |
| POST `/pdd/endpoints/debug` | 传 `{apiId,revision,published,args}`。`args` 包含 `apiId`。用 `published` 指定线上定义 |
| POST `/pdd/endpoints/publish`、`disable`、`delete` | 各操作均传 `{apiId,revision}`。修订冲突时先刷新 |
| POST `/pdd/endpoints/subscription` | 传 `{apiId,version}`。取消时追加 `remove: true` |
| POST `/pdd/metrics/key` | `action` 可取 `create`、`rotate` 或 `revoke`。已有凭据时 `create` 返回冲突 |
| GET `/pdd/metrics/history` | 普通账号只看本人的 `invoke`。具备 `audit` 权限后可按 `endpoint.debug` 查试运行 |

### 故障定位

先核对 HTTP 状态，再检查响应体的 `code`。错误响应不返回结果行。

| 返回值 | 检查项 |
| --- | --- |
| HTTP 401 / 4011 | 密钥缺失、撤销或环境不符。登录 Cookie 不能代替 `xpftkey` |
| HTTP 409 | 修订号或订阅版本落后。刷新后重新核对变更 |
| 3001 | 查询结果为空或已超过末页，查看 `total` |
| 4001、4002、4005 | 必填项、参数路径与类型、请求方法 |
| 4031、4041 | 订阅和当前授权，或路径、接口编号与上线状态 |
| 4091、5001 | 本体依赖变化，或执行失败。按追踪号核对后再发布或重试 |

## 自动回归

只在专用联调实例执行。完成快速初始化后依次运行。

```powershell
pnpm --dir web-open-engine run test:starrocks:endpoints
pnpm --dir web-open-engine run test:starrocks:endpoints:browser
```

[接口脚本](../web-open-engine/test/endpointScenarios.js)覆盖三种来源、金额、参数、受限账号、换版、取消订阅和独立 SQL 对账。
[浏览器脚本](../web-open-engine/test/endpointBrowser.js)从目录进入并发送正式请求。截图保存在 `bin/starrocks-local/screens/endpoints/`。
两项脚本只清理本轮创建的临时普通接口。`scope_a` 专用于行权限测试，运行后撤销其临时凭据。
