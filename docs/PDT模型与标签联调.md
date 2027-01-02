<!--
[INPUT]: 本机 StarRocks、PDS 表与列名单、真实任务调度和 PDD 版本订阅。
[OUTPUT]: 说明模型采集、AI 标签修订与口径确认、双向血缘、日月组合、固定批次发布和独立 SQL 验算。
[POS]: PDT 实库验收手册。与 StarRocks 本机联调和指标执行手册共同使用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# PDT 模型与标签联调

## 跑通一份城市成交差额月报

本例的源表粒度是城市每天的成交额、城市每月的计划额。
两张表分别汇总到城市和月份，再计算差额。直接按城市连接会让计划重复计入。

| 城市 | 月份 | 成交额（元） | 计划额（元） | 成交额 − 计划额（元） |
| --- | --- | ---: | ---: | ---: |
| 安顺 | 2026-11 | 42.19 | 40.00 | 2.19 |
| 安顺 | 2026-12 | 0.01 | 2.01 | -2.00 |
| 昆明 | 2026-12 | 9007199254740993.17 | 9007199254740993.10 | 0.07 |
| 贵阳 | 2026-11 | 200.01 | 220.00 | -19.99 |
| 贵阳 | 2026-12 | 150.00 | 100.00 | 50.00 |

### 准备

先按 [StarRocks 本机联调](StarRocks本机联调.md)启动 8089。
使用专用开发账号 `alice`。先运行 `test:starrocks --quick` 建立基础口径和映射。
模型接入依赖 `metrics` 的环境库和 `identity.catalogs` 的可见表清单。PDQ 查询模式设为 `starrocks`。
需要本地 AI 时，先按 [AI 小数与公共 Agent](AI小数与公共Agent.md)启用模型。

### 在界面操作

1. 打开 [模型管理](http://127.0.0.1:8089/#/models)。点击「同步数据源表」。在「新建模型」中选「每日成交」`day_trade`，业务域填「景区经营」，数据域填「交易分析」。已采集时直接打开模型。
2. 核对 `sold_on`、`city` 和 `amount`。预览有六行，金额类型为 `DECIMAL(22,2)`。点击「新建标签」。
3. 标签名填「每日城市成交额」，编码 `pdt_daily_total`，单位「元」。用模型聚合选 `SUM(amount)` 和维度 `city`、`sold_on`。也可在「SQL 定义」填写下方语句，或用 AI 小数生成。预览后确认创建。
4. 打开 [标签定义](http://127.0.0.1:8089/#/definition)。新建「城市成交与计划差额」`pdt_plan_gap`，用组合公式选择「每日城市成交额」减 `budget`。后者是样本中的月计划额。先预览，再登记。
5. 在 [标签计算](http://127.0.0.1:8089/#/calculation) 建任务 `pdt_city_month`。选日成交、月计划和差额。按 `city` 和 `biz_date` 分组，选择月。保存定时任务，联调间隔 1 分钟。等待状态变成「计算成功」。
6. 点「查询结果」进入 PDQ，点「查询指标」。核对表中五行。用同样口径做实时组合查询，按月结果一致。改成日会提示调整粒度。
7. 从固定批次结果转为指标 API，编码 `pdt_city_report`，名称「城市成交差额月报」，请求方式 POST。授权应用订阅发布版本，打开 [API 目录](http://127.0.0.1:8089/#/endpoints) 的「指标 API」查看响应。

```sql
SELECT city, sold_on, SUM(amount) AS tag_value
FROM day_trade
GROUP BY city, sold_on
```

`city` 取已确认的城市概念。`biz_date` 将 `day_trade.sold_on` 的日与 `month_plan.month_key` 的月对齐。共同粒度为月或年。
参考 [业务本体与指标语义](业务本体与指标语义.md)。
若两张表只有省市映射，不能直接把计划细拆到景区。

## 目录与分享标识

「数据领域」沿用业务域和数据域树。点目录筛选右侧模型和标签。
「数据源管理」用「刷新表结构」读取授权表和字段。采集版本需另行确认。
模型、标签和任务在原列表显示。点名称看详情。
「已分享」表示当前账号获准使用其他账号登记的条目。
本人登记、尚未采集或没有归属的条目不加标识。
标识不授予编辑、查询或发布权限。草稿不会自动登记。

## 口径与双向血缘

1. 在[标签目录](http://127.0.0.1:8089/#/tags)点「人均净支付」。公式为净支付 ÷ 买家数。先按查询粒度计算，再相除。分母为零时返回空值。
2. 向上点「净支付 → 支付金额」。查看聚合 SQL 示例。样本对 `ticket.cents` 求和。点「门票售票明细」后默认筛选 `cents`。
3. 向下按 `buyer` 反查「买家数」，再点「人均净支付」。按 `poi` 则同时命中买家数和支付金额。分组列和筛选列也算依赖。返回上一步保留字段选择。
4. 展开「计算任务与 API」。样本含任务 `regional`、实时指标接口 `region_net` 和定时接口 `region_batch`。按冻结版本区分直接、间接与历史引用。普通接口只列已上线且明确引用标签计划的版本。排除草稿、停用项和无权查看的计划。自定义 SQL 不推断血缘。
5. 点「问 AI 小数」进入 [PDQ](PDQ即席分析与API联调.md#ai-辅助查询)。页面只预填问题，保留 SQL 文件。原样发送按所选编码和版本生成汇总方案。问口径直接读取授权定义。查数要先确认方案。

两个模块共用只读接口。用 `POST /api/pdt/metrics/lineage` 或 `POST /api/pdq/metrics/lineage`。携带当前环境和登录会话。

```json
{"kind":"metric","code":"per","versions":{"per":1,"net":1,"buyers":1,"paid":1,"refund":1}}
```

- 首次查看可省略 `versions`。从问数计划打开时传原版本。任一依赖改版返回 409。用户可选择查看最新口径。旧结果不自动换版本。
- `focus` 标识当前节点。`upstream` 与 `downstream` 只含直接关系。`sources` 列出实际度量列。`uses` 列出可见的任务与 API。每次点节点重新按当前身份鉴权。
- 反查模型用 `{"kind":"model","code":"ticket"}`。在 `focus.fields` 中选择列。按下游节点的 `fields` 筛选。无权查看的节点不计入下游。直接请求未授权目标返回 403。
- 模型 SQL 只演示单项聚合、定义分组和固定条件。实际查询仍由指标服务检查版本、分组、数据权限和行限制。

## 版本、权限与存储

- `GET /api/pdt/metrics/models` 只枚举当前环境已授权的物理表。读取 `information_schema` 中的列、类型、可空性和备注。模型状态分为待采集、已采集、结构变化和来源缺失。
- `POST /api/pdt/metrics/models` 接收 `code`、`stamp`、`revision`、`business`、`domain`。新建时版本为 0。服务端重新采集并比对列签名。结构或版本冲突返回 409。模型登记只写平台元数据，不建源表。
- `POST /api/pdt/metrics/models/preview` 只接收 `code`。复用只读模型编译器和 PDS 行列范围，最多返回 20 行。只授予部分字段时禁止替整表登记快照。
- 采集需要查询和开发权限。改版要求模型负责人或系统管理权限。新建共享标签还要求全部标签权限。已有授权编码仍可单独登记。新编码首版名称进入当前环境 PDS 授权目录。单项授权用户需要获得标签、来源模型和使用字段的授权。组合标签仍检查依赖。
- 环境 MySQL 的 `src_opr_pdt_plan_f` 分别存模型、标签和任务版本。标签冻结模型版本与实际引用的列类型。单位、分组和筛选按结构保存。SQL 只转换为单表聚合定义。跨表计算用组合公式和已确认的概念映射。
- 已绑定模型的标签在执行前核对依赖列。缺失或改型时拒绝重算。只调整业务域或新增无关列不影响已有口径。旧版未绑定模型的预设标签保持兼容。
- 定时任务在 StarRocks 的 `src_opr_pdt_result_f` 保存固定批次。完整回读后才切换批次。失败保留上一成功批次。PDQ 读取与 PDD 调用复核授权和行范围。版本订阅与失效规则见 [指标执行与发布](指标执行与发布.md)。

## 独立验算

在样本库运行。下列 SQL 用等值连接，因为本例的五个城市月份在两张表都有记录。一般场景应先核对两边缺失的键，不能默认缺值等于零。

```sql
SELECT d.city, d.biz_date, d.total, p.total AS plan_amount, d.total - p.total AS gap
FROM (
  SELECT city, DATE_FORMAT(sold_on, '%Y-%m') AS biz_date, SUM(amount) AS total
  FROM day_trade GROUP BY city, DATE_FORMAT(sold_on, '%Y-%m')
) d
JOIN (
  SELECT city, month_key, SUM(amount) AS total
  FROM month_plan GROUP BY city, month_key
) p ON d.city = p.city AND d.biz_date = p.month_key
ORDER BY d.city, d.biz_date
```

向 `POST /api/pdq/metrics/query` 提交下列查询。使用当前会话和 `X-PDA-Environment: dev`。核对精度时加 `X-PDA-Metric-Numbers: text`。本例省略可选版本，复验脚本用当前目录中的概念版本。

```json
{
  "query": {
    "metrics": ["pdt_daily_total", "budget", "pdt_plan_gap"],
    "group": ["city", "biz_date"],
    "periods": {"biz_date": "month"}
  }
}
```

正式服务用订阅账号的 `xpftkey`，不携带登录会话。`POST /api/pdd/invoke` 的首个请求如下。

```json
{"apiId":"pdt_city_report","page":1,"pageSize":2}
```

读取响应的 `batch`。第二、三页保持同一批次和每页条数。缺少批次时业务码为 4002，已换批时为 4091。换批后从第一页重新读取。下方节选第二页的一行，实际响应另含版本、批次和追踪号。

```json
{
  "code": 0,
  "total": 5,
  "data": [
    {"city":"昆明","biz_date":"2026-12","pdt_daily_total":9007199254740993.17,"budget":9007199254740993.10,"pdt_plan_gap":0.07}
  ]
}
```

请用十进制解析器读取正式接口。金额表格保留精确文本。公式结果省略小数末尾的零。

## 用 AI 小数验证大额成交

使用本机开发环境。先完成上面的样本准备，启动[本机模型](AI小数与公共Agent.md)。
本例将 `day_trade` 中一条记录的成交金额与 100 元比较。
它按城市、日期汇总。它不能从日汇总表还原单笔订单。

1. 打开[标签定义](http://127.0.0.1:8089/?env=dev#/definition)。新建「大额成交金额」，编码 `ai_large_trade`，单位为元。
2. 选「每日成交 → SQL 定义 → AI小数」。输入「按城市和日期合计成交金额」。核对表名和分组，再采用草稿。
3. 追问「只保留成交金额大于等于 100 元的记录，其他条件不变」。确认固定条件出现在 `WHERE` 中。采用前不能预览或提交旧语句。
4. 业务口径填「按城市和成交日期汇总金额达到 100 元的记录，含 100 元。」点击「预览前 20 行」。确认分组、筛选、单位和三行样例。
5. 可追问「把金额门槛改为 150 元，含 150 元」。试算保留两行，包含贵阳 150.00 元。撤销这次 SQL 修改，按 100 元重新试算后创建标签。若标签已登记，只做试算，保留原版本。

```sql
SELECT city, sold_on, SUM(amount) AS tag_value
FROM day_trade
WHERE amount >= 100
GROUP BY city, sold_on
```

在[标签计算](http://127.0.0.1:8089/?env=dev#/calculation)创建 `ai_large_month`。
选择大额成交金额、实际成交额、月度计划。按城市和经营日期分组。周期选月。
联调间隔为 1 分钟。等待自动计算完成。

从标签的「口径与血缘」点「问 AI 小数」。
在 [PDQ](http://127.0.0.1:8089/?env=dev#/query) 发送「查看大额成交金额」。
追问「按城市和月份分组，再加上实际成交额和月度计划」。
展开「计算过程」。仅大额成交金额带有 100 元门槛。
检查 SQL。两个成交指标先各自聚合，再与月计划对齐。
分别点「运行查询」和编辑器的「运行」。按下表核对结果。
切换到「引用计算任务」，对照最新成功批次。按天组合月计划会被拒绝。

| 城市 | 月份 | 大额成交金额（元） | 实际成交额（元） | 月度计划（元） |
| --- | --- | ---: | ---: | ---: |
| 安顺 | 2026-11 | NULL | 42.19 | 40.00 |
| 安顺 | 2026-12 | NULL | 0.01 | 2.01 |
| 昆明 | 2026-12 | 9007199254740993.17 | 9007199254740993.17 | 9007199254740993.10 |
| 贵阳 | 2026-11 | 123.45 | 200.01 | 220.00 |
| 贵阳 | 2026-12 | 150.00 | 150.00 | 100.00 |

从定时结果点「转为指标 API」，按 POST 发布 `ai_large_report`。
在 [PDD](http://127.0.0.1:8089/?env=dev#/endpoints) 的「指标 API」里打开该接口。
「接口管理」显示登录账号的订阅状态。授权回执标明目标账号和版本。
管理员给开发账号 `alice` 授权 v1 后，调用 `POST /api/pdd/invoke`。
请求头带 `X-PDA-Environment: dev` 与订阅账号的 `xpftkey`。不带会话。
首次请求可省略批次。后续页沿用响应的 `batch`。

```json
{"apiId":"ai_large_report","page":1,"pageSize":2}
```

按两行一页读三页。撤销订阅后，原密钥调用该接口返回业务码 `4031`。
重新授权后恢复。其他接口的订阅保持原状。

## 重复验证

执行完整 StarRocks 回归时会临时修改样本。请等样本恢复后，在仓库根目录依次执行。

```powershell
pnpm --dir web-open-engine run test:starrocks:pdt
pnpm --dir web-open-engine run test:starrocks:pdt:browser
```

- [服务端场景](../web-open-engine/test/pdtScenarios.js)等下一个整分钟。先比实时结果，再核对 PDQ 固定批次和三页正式调用。只补缺少的联调记录，已有版本与预期不一致时停止。
- [单项授权场景](../web-open-engine/test/pdtReader.js)使用专用分析师 `pdt_it_reader`。每次仅授权一个标签和昆明行。问数汇总仅包含昆明。草稿与计算步骤中不显示授权行规则。追加未授权的月度计划时，回复要求澄清。回收权限后复查原会话和新登录。
- [AI 标签专项](../web-open-engine/test/pdtAi.js)使用本机 `pda-coder`。在样本恢复后执行 `pnpm --dir web-open-engine run test:starrocks:pdt:ai`。首次用超级管理员创建上述样本。复跑时校验已有口径和版本。分别试算 100 元和 150 元的门槛。开发账号核对追问后的编辑器 SQL、实时查询、下一整分钟的新批次与三页调用。
- [浏览器场景](../web-open-engine/test/pdtBrowser.js)既可先创建，也可对已有标签试算。输出在 `bin/starrocks-local/screens/pdt`。需要验证本机 AI、PDQ 多语句撤销和口径追问对账时追加 `--ai`。
- 单独启动 PDT 时，使用同一份配置和变量文件，从联调运行目录运行 `pdt-open-engine.exe -config config.yaml -env .env`。独立端口为 8082。自动调度仍由 PDG 承担。
