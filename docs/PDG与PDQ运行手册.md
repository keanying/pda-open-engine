<!--
[INPUT]: config.yaml、公共库和各环境业务库、PDG 工作区和运行实例、PDQ 执行接口与 Vue 页面。
[OUTPUT]: 提供登录、分环境调度与执行配置、嵌套工作流选区、运行人、实例日志、空节点统计、上线核验、账号授权与查询边界、DLC 探针和 Oceanus 入口。
[POS]: 当前实现说明。候选能力与云 API 差异见同目录接口调研。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# PDG 与 PDQ 运行手册

[文档中心](README.md) · [开发和启动](开发指南.md) · [界面操作](PDG数据开发.md) · [Oceanus 与 DLC 调研](腾讯云Oceanus与DLC执行和查询API.md)

## 先跑本地样例

首次从旧版本升级时，先停止旧服务并备份数据目录。默认本机选择「林晓」进入。后续请求携带平台会话。应用和独立模块共用同一套 [MySQL 分库配置](MySQL业务库与迁移.md)。仅离线演示时共用 `identity.storage`。登录、环境、锁、分角色发布与运行日志见[协作发布与联调](PDG协作发布与联调.md)。

运行根目录的 `.\build.ps1`，成功后启动 `.\bin\pda-open-engine-app.exe`。默认入口是 [8089](http://127.0.0.1:8089/)。前端开发使用 pnpm。独立部署时需同时启动 PDG 和 PDQ，才能从数据开发进入数据查询。默认运行需要 MySQL，暂未配置时可在本机显式设置 `data.business: sqlite`。默认执行模式无需腾讯云、Kafka 或 StarRocks 凭据。

在全局搜索旁选择环境。各标签页独立保存选择。查询文件、历史、快照、取消和导出按当前账号与环境校验。切换后原环境的实例仍归原环境。在目标环境按该库的授权读数。PDQ 本地模式查询内置脱敏样例，各库初始样例允许相同。真实 DLC 需要为相应环境启用并绑定引擎。

| 页面 | 默认行为 | 验证方式 |
| --- | --- | --- |
| [数据开发](http://127.0.0.1:8089/#/development) | `preview` 在 Go 服务调度依赖，校验单条 SQL、参数、脚本正文和 JAR 配置 | 选中「门店日报」，点「运行」。到齐检查后并行推进订单和门店节点。打开底部日志，核对 5 个节点与业务日。 |
| [数据运维](http://127.0.0.1:8089/#/operations) | 每分钟检查启用的计划。只用最新提交版本 | 看运行实例及节点详情。用独立的测试目录，将样例调度设为 `* * * * *`，关闭浏览器后到下个整分钟再打开。检查只产生一个定时实例。验证后恢复原计划。 |
| [数据基线](http://127.0.0.1:8089/#/baselines) | 对当前运行模式，按服务时钟和 `execution.pdg.timezone` 比较当天的保障时间 | 选择门店日报。仅已提交、完整且未跳过的实例参与。草稿和局部成功不能解除告警。告警在页面显示。 |
| [即席查询](http://127.0.0.1:8089/#/query) | `local` 在服务端内存 SQLite 查询脱敏样例 | 运行下方 SQL，上海金额为 1548。查看日志和查询历史。切换历史、刷新、翻页均不重新提交。 |
| [开发中的数据查询](http://127.0.0.1:8089/#/projectQuery) | 使用与 PDQ 相同的只读接口，独立维护查询文件与历史 | 选区优先。无选区时运行全文中的单条 SQL。编辑器方言仅用于编辑。Ctrl+S 保存到工作区，历史最多 40 条。导入表可另选「数仓字段模拟」。 |

```sql
SELECT s.city, SUM(o.pay_amt) AS amount
FROM dwd_order_detail o
JOIN dim_store s ON s.store_id = o.store_id
WHERE o.pay_status = 'SUCCESS'
GROUP BY s.city
ORDER BY amount DESC;
```

`preview` 不执行任务脚本，不调用操作系统或提交云任务。校验成功只说明编排和输入检查通过。SQL 词法检查无法替代目的引擎的语义分析。`local` 只读内嵌的 `shared/samples/pdq.json`。新增模型、真实业务表和导入案例不会自动进入 SQLite。导入表模拟使用字段定义生成样例行，必须显式选择。服务端失败不会改用模拟行。

## 独立调度与执行配置

默认一个进程同时负责所有启用环境。全局搜索旁的环境选择只影响当前标签页，切换页面不会暂停后台计划。每个环境有自己的调度循环、执行器、并发额度、实例、取消、业务时区和基线。一个环境的计划不占用其他环境的执行名额。

| 设置 | 作用 |
| --- | --- |
| `environments.enabled` | 声明启用顺序。关闭的环境没有调度循环 |
| `execution.pdg.scheduler` | 所有循环的总开关。关闭后仍可按权限手动运行 |
| `PDA_PDG_SCHEDULER_SCOPE=all` | 默认值。所有启用环境分别派发 |
| `PDA_PDG_SCHEDULER_SCOPE=runtime` | 每个进程仅派发 `APP_ENV` 的计划。为空取首个启用环境 |
| `PDA_PDG_SCHEDULER_DEV`、`PDA_PDG_SCHEDULER_PRE`、`PDA_PDG_SCHEDULER_PROD` | 三个独立开关，分别取 `true` 或 `false`。只能缩小以上范围 |

**升级前核对各环境原有计划。** 旧配置缺省范围为 `all`。若之前按环境部署多个进程，先把每个进程的 `scheduler_scope` 设为 `runtime`，明确指定 `APP_ENV`，再启用。旧 YAML 没有变量引用时，先把仓库模板中的引用加入 YAML。多进程使用同一环境库时，按工作区、计划与逻辑分钟去重。每个进程都应使用一致的环境和执行器映射。若要求一个进程故障不影响其他环境，按环境分进程，并使用独立连接和单独的服务地址。

示例只运行预发和生产。预发暂停周期任务，仍可手动校验。合并下列字段，保留各库的连接映射。

```yaml
environments:
  enabled: [pre, prod]
  runtime: prod
execution:
  pdg:
    scheduler: true
    scheduler_scope: all
    timezone: Asia/Shanghai
    mode: preview
  stages:
    pre:
      pdg:
        scheduler: false
        timezone: UTC
      pdq:
        mode: local
        max_rows: 200
        timeout_seconds: 30
        ttl_minutes: 5
    prod:
      pdg:
        scheduler: true
        timezone: Asia/Shanghai
```

- `execution.stages.<环境>.pdg` 可指定 `mode`、`timezone`、`scheduler`、`dlc` 和 `oceanus`。`pdq` 可指定 `mode`、`max_rows`、`timeout_seconds`、`ttl_minutes` 和 `dlc`。同环境的 PDQ 查询使用该环境的 PDG 时区。
- 顶层云执行配置只属于 `environments.runtime` 指定的环境。其他环境默认为 PDG `preview` 和 PDQ `local`。显式启用云端时，在对应环境填完整的连接块、环境专属库、引擎和凭据变量名。环境覆盖替换整个云连接块。Oceanus 每个环境绑定独立作业。`-check-dlc` 按 `APP_ENV` 选择配置。
- 上线包中的任务参数和调度规则不含服务器连接配置。新建调度使用当前环境的 IANA 时区。编辑和发布时沿用计划自身的时区。执行方式不匹配时，变更的调度不能发布。未修改的旧计划也不会自动转换模式。
- 在「数据运维」核对当前环境、执行方式与定时开关。用同一个计划在各环境核对实例的 `environment`、`revision`、`opsRevision` 和 `planned`。MySQL 领取时锁定当前工作区。若配置刚被更新，重新读取一次本分钟计划。
- Redis 是可选摘要缓存。实例去重、权限、基线和发布的最终决定均保存在业务库。参见[分库配置](MySQL业务库与迁移.md#缓存与离线模式)。

## PDG 运行与调度

[新建任务配置](PDS安全中心.md) 限制任务类型和 SQL 引擎。Flink SQL 和 Flink JAR 固定实时。PDS 开关不改变执行服务、云端引擎或已提交任务。

下列路径相对默认前缀 `/api/pdg`。POST 和 PUT 发送 JSON。先用 `GET /workspace` 读 `id` 和 `revision`。勿将 `opsRevision` 或 `queryRevision` 当开发版本。

| 方法 | 路径 | 内容 |
| --- | --- | --- |
| GET | `/workspace/{id}/runs` | `mode`、`scheduler`、`timezone`、服务时间 `now`、最多 60 条 `runs` 和当日已移出列表的基线摘要 `earlier`。已结束节点的独立日志只在单实例接口返回 |
| POST | `/workspace/{id}/runs` | `target`、`revision`、`mode`。可选 `selection`、`draft` 或 `scheduleId`。接受后返回 HTTP 202 与 `id` |
| GET | `/workspace/{id}/runs/{run}` | 本地状态、逻辑时间、节点顺序、依赖、开始和结束毫秒、尝试次数、日志及云端回执标识 |
| POST | `/workspace/{id}/runs/{run}/cancel` | 传 `{}`。停止派发并请求取消进行中节点。继续查状态，不能以 HTTP 成功作为云端已停的依据 |

以默认演示为例，实际标识与版本以工作区响应为准。

```json
{"target":"flow_day","revision":1,"mode":"preview"}
```

- PDG 工作流的 `nodes` 可以混排 `{"taskId":"ready","x":40,"y":80}` 和 `{"flowId":"ods","x":300,"y":80}`。每个节点只填写一种标识。`edges` 与分组 `ids` 使用当前画布的直接节点标识。例如 `[["ready","ods"]]` 表示先运行 ready，再运行 ODS。
- 手动预览按目标及依赖校验。提交仍校验整个工作区。节点缺失或重复返回 HTTP 422，提示工作流、节点序号与标识。在开发页点「自检」核对修复方案。若自检正常但仍收到旧提示「节点缺失或重复」，核对前后端版本并重启提供 PDG 接口的进程。
- 不带 `selection` 时运行全部节点。传 `["ods"]` 时展开所选子工作流。选区只接受当前画布的直接节点标识。实例的 `subflows` 记录各子工作流的直接成员。`order` 和 `nodes` 只列实际任务。旧实例无需迁移。
- 运行实例列表和详情按触发时的身份显示运行人。手动运行的 `initiator.id`、`initiator.name` 来自登录会话。提交运行请求时不能指定运行人。点击周期任务的「立即校验」或「运行 DLC」仍算手动运行。
- 自动派发（`trigger=schedule`）显示「系统」。缺少发起人信息的旧手动记录显示「未记录」。列表可搜索姓名或账号。停止他人实例不改变原运行人。
- 新实例的 `kind` 区分 `workflow` 和 `task`。`flowNames` 记录子工作流名称。按 `nodes[id].parents` 还原本次依赖，按 `nodes[id].log` 查看该任务的日志。旧记录只用可唯一归属的事件。
- `ignored` 按节点标识记录空内容的跳过原因。没有空内容时可省略。运行计划跨过空节点连接有效前驱，保留失败阻断。全部为空时实例状态为 `skipped`，`order` 为空数组，不下发云端，也不参与基线。有效任务因上游失败而跳过时仍记录在 `nodes`。
- 打包前清空选区，整体运行来源环境已提交的主工作流。选区即使覆盖全部任务也不计入完整运行。草稿或其他执行模式下的成功记录不能用于上线。详见[运行依据](PDG协作发布与联调.md#核对来源环境的运行依据)。
- 选区仅保留选中节点之间的边。仅开发端手工预览可带 `draft`。受控环境、云端或跨对象依赖必须运行完整计划。按调度立即运行传 `scheduleId`。周期和云端运行只用提交版本。
- 单条 SQL 支持 `${bizdate}` 等值槽位。参数由总工作流逐层传入子工作流。同名时，任务优先，其次取最近一层工作流的值。数字和布尔值保留原类型，文本和日期作为单引号值。禁止替换表名或语法片段。日志只显示推算时间，不回显普通参数。
- 以触发时刻冻结参数。`T-1` 表示所选单位的前一周期。按月偏移遇到短月取月末。兼容 `$[yyyyMMdd-1]`。计划用自身时区，手工执行和数据查询用本环境时区，未指定时使用 `execution.pdg.timezone`。
- `execution.pdg.scheduler` 默认开启，按分钟解释五段 Cron。生效时间含起点，失效时间不含终点。默认演示在上海时间 07:00 校验。发布会带入关联调度与基线。每个启用调度的环境按自己的计划派发。进程停机不补跑。有执行内容的流任务及包含它们的工作流不参加周期调度。
- 同一计划可选 `skip`、`queue`、`parallel`。同一工作区限制 16 个活动实例，普通手动运行同时只允许一个。每个实例最多 4 个并发节点，每个进程中每个环境最多 8 个。超时包含排队。未设超时时按 240 分钟处理。
- 上游失败、停止或待核对时阻断依赖分支。只对云端明确返回失败的只读 SQL 按计划重试。写入任务和提交结果不明的任务不重放。实例日志保留最近 240 条。每个任务独立保留最近 120 条。
- 主入口与独立 PDG 按环境访问相同的 MySQL 业务库，按工作区、调度标识与逻辑分钟去重。停止信号可跨进程传递。心跳中断超过 45 秒记为待核对。重启后不会接管或重放旧任务。离线模式在同机共享 `runs.db`。
- 运维优先显示活动实例，剩余位置展示最近的终态。完整记录移出列表时，每个目标按运行模式保留当天最近一次完整提交运行的结果摘要。跨日重新判断。
- 各环境库保存工作区和版本。实例包含版本号和节点摘要。备份或迁移前，停止所有写入进程，同步备份公共库、环境库、程序包与配置。

## PDQ 查询协议

普通账号无 PDQ 权限。获准进入 PDQ 且具备执行查询功能后，先运行 `SELECT 1`。由管理员在 [PDS](PDS安全中心.md#数据权限) 开通本地模型、字段与行范围。PDG 的数据查询也使用 PDQ 只读接口。
本地执行在关联和聚合前筛行。引用禁用字段会使查询失败。授权版本变更后，旧查询的状态和结果接口返回 404。DLC 需要单独开通查询能力，数据范围由云端控制。

路径相对 `/api/pdq`。使用同一浏览器会话或同一可信用户。浏览器只传本地查询标识。所有状态与结果都由创建该实例的 PDQ 进程提供。跨实例负载均衡需保持会话黏性。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/queries/options` | 查询 `mode`、`engine`、`timezone`、`maxRows`、`ttlMinutes`。先显示数据来源 |
| POST | `/queries` | 传 `sql`、`mode`，可选 `parameters`。HTTP 202 返回本地 `id` 与初始状态 |
| GET | `/queries/{id}` | `running`、`canceling`、`success`、`failed`、`canceled` 或 `unknown`。含日志、耗时、`total` 和 `truncated` |
| GET | `/queries/{id}/rows?offset=0&limit=10` | 成功后读取 `columns` 和二维 `rows`。偏移从 0 开始，每页 1 至 1000 行 |
| POST | `/queries/{id}/cancel` | 发送 `{}`，轮询终态。取消和执行完成可能同时到达 |

```json
{
  "mode": "local",
  "sql": "SELECT order_id, pay_amt FROM dwd_order_detail WHERE store_id = ${store} ORDER BY order_id",
  "parameters": [{"name":"store","type":"string","value":"SH001"}]
}
```

- 只允许单条 `SELECT` 或只读 `WITH`。SQL 正文与文件头合计不超过 512 KiB。PDQ 编辑器从多语句文件中选出光标所在的一条。取消和失败时不保留旧结果。
- 默认预览 1000 行，超时 60 秒，终态快照最多 10 分钟。`execution.pdq.max_rows`、`timeout_seconds`、`ttl_minutes` 上限依次为 10000、3600、60。单个预览最多 128 列，行数据累计最多 2 MiB。`total` 表示预览行数。`truncated` 为真时不能当作完整计数。
- 同一进程的每个环境最多 8 个活动查询。每个会话或可信用户在每个环境最多 2 个。各环境分别保留最多 32 个实例，满时优先淘汰较早完成的快照。关闭页面不会重放查询。PDG 数据查询离开时对未完成的预览发送停止请求。PDQ 可在查询历史继续查看。
- 本地通过 HttpOnly 会话 Cookie 隔离查询。过期、重启、切换会话或被淘汰均可能导致 404。历史保留 SQL 和摘要，不持久化结果行。刷新历史不会重新计费。输入 SQL、草稿和历史不得含密钥或真实敏感值。
- HTTP 409 表示版本、模式或状态有变化。422 表示开发配置未通过检查。429 表示活动查询已满。`unknown` 表示云端状态待核对，先查回执与产出再决定是否重试。

## 仅在隔离环境联调 DLC

根配置中 `execution.pdg` 和 `execution.pdq` 独立选择 `mode: dlc`。默认不启用。先用 `-check-dlc pdg` 和 `-check-dlc pdq` 验证离线请求。显式增加 `-live` 才会发送云端探针。Flink、JAR、Python、Shell、Hive 专用任务或混合工作流不会作为 DLC SQL 下发。已绑定的 Flink SQL、Flink JAR 从[Oceanus 作业入口](PDG协作发布与联调.md#oceanus-作业)操作。

1. 使用隔离库、专用引擎和脱敏测试表。PDQ 只授予受控视图的只读权限，PDG 使用另一套身份。启用 `platform` 或 `gateway`，配置受信代理、权限和同源检查。后端只对该网关开放。云端和本地使用不同存储目录，不共用浏览器站点。
2. 在模块的 `dlc` 下设置 `region`、`database`、`engine`、`catalog` 与 `task_type`。Presto 选 `SQLTask`，Spark 选 `SparkSQLTask`。只有 Spark 可填 `resource_group`。PDG 的任务引擎须匹配。首轮关闭自动调度，手工运行隔离查询。
3. `secret_id_env`、`secret_key_env`、可选 `token_env`、`gateway_key_env` 填环境变量名称。通过受信任的运行环境注入值。网关密钥独立且至少 32 字节。短期凭据更新后重新启动服务。不能将密钥放进前端、Git 或 SQL。
4. 网关清除外部身份和执行授权头。按授权注入对应模块的 `X-PDA-Gateway-Key`。只有企业身份模式需要网关额外注入 `X-PDA-User` 与 `X-PDA-SSO-Key`。平台模式由统一会话确定账号。DLC 模式额外保护 PDG 工作区与 PDQ 的执行及结果路由。
5. 重启后检查显示的模式。提交请求必须与服务模式匹配。旧的本地计划不会自动转为付费任务。先用 `SELECT 1` 验证提交、查状态和取数，再验证取消、空集、权限拒绝及跨页。云端单条 SQL 去除结束符后不能再含分号或反斜线。核对费用与产出后再按需保存新模式的周期计划。
6. 错误时用 PDG 节点回执或 PDQ 服务端查询标识关联云端任务。网络超时不能证明提交失败。先查云端再重跑。本版不自动补数、恢复 DLC 任务或下载云结果文件。平台会话和 PDG 发布审批走服务端。PDQ 本地查询按授权筛选行列。导出须通过 PDS 审批。DLC 另行核对云端身份和受控视图。
