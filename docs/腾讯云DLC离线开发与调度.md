<!--
[INPUT]: 腾讯云 DLC API、Go SDK、3.0 腾讯云方案和 MODULES.md。
[OUTPUT]: 本地编排、云端执行、取数与验收方案。
[POS]: docs 下的选型调研。接口字段见同目录索引。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# 腾讯云 DLC 离线开发、调度与查询接入方案

2026-12-27 · PDA 数据平台引擎 · API 版本 `2021-01-25` · 方案评估，未开通或调用云资源

**可行。** 我们的服务器保存代码版本、依赖图和运行记录，决定何时执行、失败后怎么办。每次运行把 SQL 和必要的执行参数发给 DLC。写入任务在云端落表，查询任务按任务 ID 取回结果。无需把定时计划、整个项目或每份脚本预先登记到 DLC。[提交 SQL](https://cloud.tencent.com/document/api/1342/59274) · [取回结果](https://cloud.tencent.com/document/api/1342/66644)

**首轮验证**用隔离库跑通 `SELECT 1`、日期维表、依赖它的汇总查询和一次失败重跑。先接 4 个运行接口，再补 5 个引擎和元数据接口。财务核对通过后，才分批迁移。

[Oceanus 与 DLC 的接口对照](腾讯云Oceanus与DLC执行和查询API.md) · [当前运行手册](PDG与PDQ运行手册.md)

[打开可搜索的完整接口索引](腾讯云DLC接口索引.html) · [原腾讯云方案](../数据方案/3.0腾讯云方案.html) · [平台模块与授权规则](MODULES.md)

## 1. 哪些留在我们这里

| 场景 | 我们的服务器 | 提交给 DLC 或配套云服务 |
|---|---|---|
| SQL 开发、发布 | 编辑、评审、Git 版本、参数模板、回滚 | 运行时传渲染后的 SQL、目标库、引擎和资源组 |
| 周期调度、补数 | 业务日期、日历、上下游依赖、并发、重试、超时、告警 | 每个就绪节点提交一次，返回批次与任务 ID |
| 离线数仓 | 校验输入、产出和分区，记录运行批次 | Spark 读取可访问的数据源，将结果写入目标表或对象存储 |
| 即席查数 | PDQ 做授权、限量、分页和取消 | 新提交 `SELECT`，查状态，取行集 |
| 报表和数据 API | PDD 读已发布的 StarRocks 汇总表 | 定期产出数据。业务请求无需逐次启动 Spark |
| Python、JAR | 代码、构建、版本和发布记录 | 常规批作业先上传版本化制品，再提交路径。交互式 Python 可走会话接口 |

**“只传代码”的前提**是数据已对 DLC 可见。需预先配置地域、引擎、资源组、数据目录、存储、角色和网络。云侧仍会接收 SQL、参数和运行信息，且有任务历史与结果留存。禁止把业务凭据拼进脚本。见 [DLC 产品与 API](https://cloud.tencent.com/document/api/1342/53786)、[数据访问授权](https://cloud.tencent.com/document/product/1342/71250) 和 [作业配置](https://cloud.tencent.com/document/product/1342/74584)。

```text
我们的服务器
  开发与版本库 ── 发布固定版本 ── 业务日历 / DAG / 补数
                                     │
  PDQ 即席查询 ── PDS 授权 ──── Go 执行器 ── MySQL 保存实例、尝试、任务 ID
                                     │        ↑ 轮询、取消、日志、审计
                                     ▼        │
腾讯云                           DLC Spark ────┘
  81 张源表 ── 同步或快照 ──→ 湖上输入 ──→ 227 张离线表 ──→ 发布至 StarRocks
                                            │                    │
                                   限量查询 / 审批导出       PDD / 报表 / 大屏
```

### 与现有 3.0 方案的关系

- **227 张离线表**。先验证现有 Spark/Hive SQL 的函数、时区、分区覆盖、文件格式和跨表依赖。先迁移财务范围 61 张，再评估余下 166 张。表数与任务数分开统计。DLC 是原 EMR 离线计算的候选替代，实时 CKafka、Oceanus 链路保持原方案。
- **81 张业务表**。原方案交给 WeData 同步。可以先保留同步，仅把计算编排迁回本地。若要完全退出 WeData，需要自建全量快照或增量采集，维护水位、删除事件、补采和对账。[CreateDatasourceConnection](https://cloud.tencent.com/document/api/1342/127660) 可登记数据源，网络连通后可试联邦查询。[CreateImportTask](https://cloud.tencent.com/document/api/1342/71476) 负责 COS 到托管存储的导入。这两项均不能独立完成 MySQL 增量同步。[网络连接](https://cloud.tencent.com/document/product/1342/80433)
- **StarRocks**。优先验证 DLC 将批次文件写入 COS，StarRocks 按批次导入，核对成功后切换报表。若使用同地域的腾讯云 EMR StarRocks，可另测外部目录读表。先开启外部访问、绑定 VPC，逐表核实存储路径。官方说明旧的 `lakefs://` 存量原生表受限。自建 StarRocks 单独验证适配性。[COS 批量导入](https://docs.starrocks.io/zh/docs/loading/objectstorage/tencent/) · [腾讯云 StarRocks 接入 DLC](https://cloud.tencent.com/document/product/1342/108369)
### 自建调度的三种接法

| 接法 | 更适合的需求 | 要维护的内容 |
|---|---|---|
| PDA 的 Go 后端直调 DLC 云 API | 在现有平台内统一发布、审批、查看进度、取消和分页取数 | 本地任务实例、定时触发、依赖判断、失败恢复 |
| 自托管 [DolphinScheduler](https://cloud.tencent.com/document/product/1342/112643) | 需要图形化编排、跨系统依赖和批量补数 | 自建调度集群。标准 Spark 可配 Kyuubi 或 Spark 数据源 |
| 自托管 [Airflow](https://cloud.tencent.com/document/product/1342/112642) | 团队习惯用 Python 维护 DAG | Python 运行环境、DAG 发布、驱动及网络 |

**建议先用 Go SDK 验证执行和取数，再定调度工具。** 若需要现成的图形化调度，可让 DolphinScheduler 调用我们的 Go 执行器，统一保存任务 ID 和审计记录。若直接用 JDBC，提前验证从服务器到网关的网络、驱动版本、取消与日志关联。参见[标准引擎私有连接](https://cloud.tencent.com/document/product/1342/106005)。同一工作流只设一个触发方。

## 2. 首批 9 个接口

先由管理员准备测试资源。下表按实施顺序排列。每个接口名都链接到腾讯云原文。限频采用[官方概览](https://cloud.tencent.com/document/product/1342/53787)的默认值，按接口、接入地域和子账号区分。计算并发另受引擎和资源组限制。

| 用途 | Action | 请求要点 | 取回并保存 | 次/秒 |
|---|---|---|---|---:|
| 提交 SQL | [CreateTasks](https://cloud.tencent.com/document/api/1342/59274) | `DatabaseName`、`Tasks`，指定引擎及资源组 | `BatchId`、顺序排列的 `TaskIdSet` | 20 |
| 批查状态 | [DescribeTasks](https://cloud.tencent.com/document/api/1342/53771) | `Filters` 按 `task-id`，每组至多 50 个 | `TaskList[].Id`、`State`、错误信息 | 1000 |
| 预览与分页 | [DescribeTaskResult](https://cloud.tencent.com/document/api/1342/66644) | `TaskId`、`MaxResults`、`NextToken` | `TaskInfo` 中的列、数据和下一页游标 | 40 |
| 取消 | [CancelTask](https://cloud.tencent.com/document/api/1342/58476) | `TaskId` | 记录请求并继续核对任务终态 | 20 |
| 检查引擎 | [DescribeDataEngine](https://cloud.tencent.com/document/api/1342/99274) | `DataEngineName` | `DataEngine` 的类型与状态 | 20 |
| 检查资源组 | [DescribeStandardEngineResourceGroups](https://cloud.tencent.com/document/api/1342/122134) | 按 `data-engine-name` 筛选，分页 | `UserEngineResourceGroupInfos`、`Total` | 20 |
| 选库 | [DescribeDatabases](https://cloud.tencent.com/document/api/1342/53773) | 指定数据源，分页 | `DatabaseList` | 20 |
| 选表 | [DescribeTables](https://cloud.tencent.com/document/api/1342/53767) | 按库、数据源、名称筛选 | `TableList` | 20 |
| 查结构 | [DescribeTable](https://cloud.tencent.com/document/api/1342/53768) | 指定库、表和数据源 | 列名、类型、分区及描述 | 40 |

普通 SQL 路径优先使用 [CreateTasks](https://cloud.tencent.com/document/api/1342/59274)。[CreateTask](https://cloud.tencent.com/document/api/1342/53775) 文档推荐使用复数接口。[CreateTasksInOrder](https://cloud.tencent.com/document/api/1342/59238) 已标记预下线。[CreateScript](https://cloud.tencent.com/document/api/1342/53776) 只在决定把脚本另存到云端时使用。定时触发、重跑和跨任务依赖由本地调度器维护。

### 引擎选择

新账号先验证 **Spark 标准引擎的 SQL 分析资源组**。配置网关并确认资源组可用。常规调度、历史补数和即席查询分开限制并发，避免补数挤占查询。作业资源组由系统创建，不能按 SQL 组的方式自建。Spark 作业逐一验证引擎支持范围。[标准引擎与网关](https://cloud.tencent.com/document/product/1342/106001) · [资源组](https://cloud.tencent.com/document/product/1342/106003)

[计费说明](https://cloud.tencent.com/document/product/1342/50371)列明共享引擎、SuperSQL、Presto 面向存量用户。原方案的 Presto 需求需另验 SQL 兼容性。按真实日批、补数、即席并发分别测排队、启动、执行、存储、网关和数据传输成本，再与 EMR 比较。

## 3. 从提交到分页取数

使用后端 [Go SDK](https://github.com/TencentCloud/tencentcloud-sdk-go/tree/42afd347326e9f17a49ff9096d08ddfadd5119a7/tencentcloud/dlc/v20210125)。请求发往 `https://dlc.tencentcloudapi.com/`，由 SDK 处理 TC3 签名、`Action`、`Version`、`Region` 等公共参数。以下 JSON 只表示业务参数。`pda_poc`、引擎、资源组、对象路径、角色和各类 ID 都是示例，联调时替换。[请求结构与大小限制](https://cloud.tencent.com/document/product/1342/53780)

### 3.1 执行一条 Spark SQL

#### CreateTasks

```json
{
  "DatabaseName": "pda_poc",
  "DatasourceConnectionName": "DataLakeCatalog",
  "DataEngineName": "pda_spark",
  "ResourceGroupName": "pda_sql",
  "Tasks": {
    "TaskType": "SparkSQLTask",
    "FailureTolerance": "Terminate",
    "SQL": "U0VMRUNUIDE="
  }
}
```

- `SQL` 是 `SELECT 1` 的 UTF-8 字节做标准 Base64 编码。编码只改变传输形式。使用签名 v3 时，POST 请求整体上限为 10 MB，单条 SQL 还要实测引擎限制。
- `DatabaseName` 必填。建库语句按文档传空字符串。若 SQL 写明库名，以 SQL 为准，授权和目标库检查必须覆盖完整表名。
- 多条 SQL 以分号分隔，整段编码，至多 50 条，按序执行。`Terminate` 在失败或取消后停止余下任务。`Proceed` 允许继续。批量执行没有跨语句原子性保证。建议一个可独立重跑的节点只写一个目标分区。不要用字符串切分器处理引号或注释内的分号。
- `Tasks.Config` 和 `Tasks.Params` 都是键值对。若使用 `IsMultiStatement`，先实测语句拆分、临时视图可见性和 ID 映射。依赖同一会话的脚本单独测试。
- 服务端返回 `Response.BatchId`、`Response.TaskIdSet[]` 和 `Response.RequestId`。保存每条语句的序号与 ID。`RequestId` 用于定位接口调用，`TaskId` 用于跟踪执行。拿到 ID 只表示已提交。

### 3.2 轮询与取消

#### DescribeTasks

```json
{
  "Filters": [{"Name": "task-id", "Values": ["<task-id>"]}],
  "Limit": 50,
  "Offset": 0
}
```

按 `Response.TaskList[].Id` 与本地 ID 逐个匹配。读 `OutputMessage` 和进度，兼容字段为空。默认只返回 10 行，单页最多 100 行。批量 ID 查询要显式设置 `Limit` 并核对返回集合。历史查询支持最近 45 天，显式时间窗口最多 30 天。长期审计保存到本地。

| 普通任务 State | 本地处理 |
|---|---|
| `0` 初始化、`4` 排队、`1` 运行、`3` 写入 | 继续轮询。尤其写入中不能触发下游 |
| `2` 成功 | 读查询结果，或核对写入分区、行数和金额 |
| `-1` 失败 | 保留失败原因，分类后决定是否重试 |
| `-3` 取消 | 记录取消，检查是否已经写入部分产物 |
| 缺少任务、未知值、请求超时 | 转待核对，重查同一 ID。阻止下游和重复写入 |

#### CancelTask

```json
{"TaskId": "<task-id>"}
```

多条同时取消用 [CancelTasks](https://cloud.tencent.com/document/api/1342/120822)，字段仍叫 `TaskId`，值为数组。先置本地“取消中”，再按对应接口轮询。取消与成功会竞态，按远端终态记账，按本地取消意图暂停后续发布。停止本地 HTTP 请求不会自动停止远端 Spark 任务。

### 3.3 查看某张表的数据

**查表结构**走 `DescribeTable`。**查表里的行**重新发 `CreateTasks`，将下面的 SQL 编码。**翻已有结果的下一页**沿用任务 ID 和游标，无需再次执行 SQL。

```sql
SELECT date_code, date_no
FROM pda_poc.dim_opr_date_f
ORDER BY date_code
LIMIT 1200
```

#### DescribeTaskResult

```json
{"TaskId": "<select-task-id>", "MaxResults": 500}
```

1. 读取 `Response.TaskInfo`，为空先查任务可见性与生命周期。仅在 `State = 2` 时消费行集。写入语句成功后没有行集是正常情况。
2. 按 `ResultSchema` 的列顺序解析 `ResultSet`。后者是字符串，官方示例中内容为二维 JSON 数组，需要再解析一次。SDK 还定义 `ResultSetEncode`，若实际返回此编码字段，按 Base64 解码后解析。保留 NULL、大整数和金额精度。
3. 首次省略 `NextToken`。后续原样传回 `TaskInfo.NextToken`，直到为空。单页最多 1,000 行。若游标重复、过期或解析失败，停止并提示，避免死循环。页面“上一页”用本地保存的游标或短时缓存实现。
4. 后端把本地查询 ID 绑定到用户、授权版本和云任务。每一次读页都校验权限。禁止前端传任意云 `TaskId` 读取他人数据。
5. **只支持 30 天内的任务，结果接近 50 MB 会被截断。** 分页结束只能说明接口没有下一页。需要完整明细时，走落表或文件路径并独立对账。[取数限制](https://cloud.tencent.com/document/api/1342/66644)

另一入口 [QueryResult](https://cloud.tencent.com/document/api/1342/98524) 将 `ResultSet`、`ResultSchema` 和 `NextToken` 放在 `Response` 直接子级，入参没有 `MaxResults`。两套游标分开保存。不能凭此接口推断可以绕过截断或留存限制。

### 3.4 导出和大批量交付

| 需求 | 路径 | 完成条件 |
|---|---|---|
| 用户导出已有小结果 | [CreateResultDownload](https://cloud.tencent.com/document/api/1342/82008) → [DescribeResultDownload](https://cloud.tencent.com/document/api/1342/82007) | 按 `DownloadId` 轮询到 `success`，后端读取 `Path`，授权后交付 |
| 把任务结果或托管文件导出到 COS | [CreateExportTask](https://cloud.tencent.com/document/api/1342/71477) → 跟踪返回的新 `TaskId` | 核对导出任务、对象列表、记录数、字段和目标路径 |
| 读取 LakeFS 上的结果 | [DescribeLakeFsTaskResult](https://cloud.tencent.com/document/api/1342/100446) | 根据 `FsPath` 取得访问信息。令牌只交给受控后端 |
| 离线宽表、整日分区、批量进 StarRocks | SQL 直接写目标表或指定批次文件目录 | 写入成功后，独立查记录数、业务主键、金额和批次，再发布 |

#### CreateResultDownload

```json
{"TaskId": "<select-task-id>", "Format": "CSV"}
```

#### DescribeResultDownload

```json
{"DownloadId": "<download-id>"}
```

`init / queue / format / compress` 继续等待，`timeout / error` 读取 `Reason`。只在后两种状态考虑用 `Force` 重新生成。返回的临时凭据不写日志、不入库、不发给浏览器。

#### CreateExportTask

```json
{
  "InputType": "taskResult",
  "InputConf": [{"Key": "taskId", "Value": "<select-task-id>"}],
  "OutputType": "cos",
  "OutputConf": [{"Key": "path", "Value": "cosn://<bucket-appid>/exports/<run-id>/"}]
}
```

`InputType` 也支持 `lakefsStorage`，按该来源单独配置输入。先验证下载或导出能否拿到完整原始结果。生产大结果从生成时就直接写表或文件，避免依赖查询预览的生命周期。

### 3.5 引擎、元数据和开发辅助

#### DescribeDataEngine

```json
{"DataEngineName": "pda_spark"}
```

#### DescribeStandardEngineResourceGroups

```json
{"Filters": [{"Name": "data-engine-name", "Values": ["pda_spark"]}], "Limit": 20, "Offset": 0}
```

#### DescribeDatabases

```json
{"DatasourceConnectionName": "DataLakeCatalog", "Limit": 50, "Offset": 0}
```

#### DescribeTables

```json
{"DatasourceConnectionName": "DataLakeCatalog", "DatabaseName": "pda_poc", "Limit": 50, "Offset": 0}
```

#### DescribeTable

```json
{"DatasourceConnectionName": "DataLakeCatalog", "DatabaseName": "pda_poc", "TableName": "dim_opr_date_f"}
```

使用 `DatabaseList`、`TableList`、`Table.Columns` 和 `Table.Partitions` 构建授权范围内的选库、选表、字段提示。列表按 `Limit / Offset` 遍历。PDT 只按产品规则导入选中的物理表，人工指定业务域和数据域。元数据缓存按身份与环境隔离。

[CreateDatabase](https://cloud.tencent.com/document/api/1342/53777) 和 [CreateTable](https://cloud.tencent.com/document/api/1342/53769) 返回 `Execution` 中的建库、建表 SQL。经审核后另行提交，并重查元数据确认生效。[CreateInternalTable](https://cloud.tencent.com/document/api/1342/86255) 已标记废弃。建湖表时另看 [CreateTcIcebergTable](https://cloud.tencent.com/document/api/1342/122963) 的格式和存储要求。

## 4. 什么时候换提交方式

| 场景 | 提交入口 | 调度器保存的关联键 | 状态与结果 |
|---|---|---|---|
| 普通 SQL、日批落表、即席 SELECT | [CreateTasks](https://cloud.tencent.com/document/api/1342/59274) | `BatchId`、`TaskIdSet[]` | `DescribeTasks`、`DescribeTaskResult` |
| 需要 Spark 作业引擎或会话的批 SQL | [CreateSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/92838) | `BatchId`、`Statements[].TaskId`、自定义键 | [DescribeSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/98747) |
| 单次 PySpark、JAR 或作业型 SQL | [CreateSparkSubmitTask](https://cloud.tencent.com/document/api/1342/117422) | `BatchId`、`TaskId` | 用任务 ID 跟踪状态，核对作业输出 |
| 长期复用的云端作业定义 | [CreateSparkApp](https://cloud.tencent.com/document/api/1342/74538) → [CreateSparkAppTask](https://cloud.tencent.com/document/api/1342/74537) | 定义 ID、作业名、批次 ID、实例 ID | [DescribeSparkAppTasks](https://cloud.tencent.com/document/api/1342/74533) |
| 临时调试、交互式 Python 或 SQL | [CreateNotebookSession](https://cloud.tencent.com/document/api/1342/86113) → [CreateNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86315) | `SessionId`、`StatementId`、可用时保存 `TaskId` | [DescribeNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86311)，SQL 另取结果 |

### 4.1 Spark 会话批 SQL

#### CreateSparkSessionBatchSQL

```json
{
  "DataEngineName": "pda_spark_job",
  "ExecuteSQL": "U0VMRUNUIDE=",
  "CustomKey": "poc-date-20261226-attempt-01",
  "TimeoutInSecond": 3600
}
```

`ExecuteSQL` 用 Base64。`CustomKey` 每次尝试唯一，可辅助查询，文档未承诺重复提交返回同一结果。`TimeoutInSecond` 是会话超时。业务截止时间由本地另设。查询仍保留必填的 `BatchId`。

**此路径的批次状态与普通 SQL 不同。** `0` 运行、`1` 成功、`2` 失败、`3` 取消、`4` 超时。`Tasks` 仅含已完成子任务，失败后的子任务可能缺失。`Event` 用于定位资源或调度等异常。

- 日志用 [DescribeSparkSessionBatchSqlLog](https://cloud.tencent.com/document/api/1342/92837)，注意 `Sql` 的大小写。按批次取消用 [CancelSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/92839)。按批次归集消耗用 [DescribeSparkSessionBatchSQLCost](https://cloud.tencent.com/document/api/1342/107549)。
- 对保存了结果且支持交互式取数的子任务，试用 [DescribeNotebookSessionStatementSqlResult](https://cloud.tencent.com/document/api/1342/86307)，传子任务 `TaskId` 与分页参数。生产批处理优先落表，随后独立提交普通 `SELECT`。不能假设任意批次都返回可分页的行集。

### 4.2 Python、JAR 和作业型 SQL

#### CreateSparkSubmitTask

```json
{
  "TaskName": "poc_date_20261226_01",
  "TaskType": 1,
  "DataEngineName": "pda_spark_job",
  "PackagePath": "cosn://<bucket-appid>/releases/<version>/etl.py",
  "RoleArn": 12345,
  "IsInherit": 1,
  "CmdArgs": [{"Key": "MAINARGS", "Value": "--bizdate 2026-12-26"}]
}
```

- 该接口要求 Spark 批作业集群。`TaskType=1` 提交 JAR 或 Python 文件路径。先用 [COS SDK](https://cloud.tencent.com/document/product/436/65644) 上传版本化文件，校验内容并授予运行角色只读权限。同一版本可复用。JAR 另传 `MainClass`。依赖包按 `CmdArgs` 配置。
- `RoleArn` 在此接口是整数。先用 [DescribeUserRoles](https://cloud.tencent.com/document/api/1342/96019) 核对实际角色 ID。`IsInherit=1` 继承集群资源。若设置 `MAXRETRIES`，将引擎重试计入总预算，避免本地与云端同时无限重试。
- `TaskType=4` 提交 SQL 时，`PackagePath` 传空字符串，将 Base64 SQL 放到 `CmdArgs` 的 `MAINARGS`。`TaskType=2` 属于流处理，本次离线方案不使用。
- 若复用云端定义，创建返回 `SparkAppId`，运行接口传 `JobName`，查询实例传 `JobId` 并可带 `TaskId`。记录定义和实例的对应关系。读取 `SparkAppTasks`，避免接入已废弃的 `Tasks`。参见[作业实例](https://cloud.tencent.com/document/product/1342/74585)。

### 4.3 交互开发

1. [CreateNotebookSession](https://cloud.tencent.com/document/api/1342/86113) 指定 `Name`、`Kind`、`DataEngineName`。用 [DescribeNotebookSession](https://cloud.tencent.com/document/api/1342/86112) 等到 `idle`。
2. [CreateNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86315) 的 `Code` 直接传代码文本，`Kind` 支持 `pyspark`、`spark`、`sparkr`、`sql`。多语句 SQL 另用 [CreateNotebookSessionStatementSupportBatchSQL](https://cloud.tencent.com/document/api/1342/86314)，明确指定 `SessionId`、`Code`、`Kind=sql` 和 `SaveResult`。
3. 用 `SessionId + StatementId` 查语句。遇到 `available` 仍需检查语句输出和错误。用 [DescribeNotebookSessionLog](https://cloud.tencent.com/document/api/1342/86312) 定位会话问题。取消语句用 [CancelNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86317)，会话结束调用 [DeleteNotebookSession](https://cloud.tencent.com/document/api/1342/86313) 回收资源。
4. 会话按用户和项目隔离。周期任务不要依赖开发人员留下的临时状态。另有 [Python DB-API](https://cloud.tencent.com/document/product/1342/94198) 可供脚本使用。若有 COS 读权限，可评估 `download=True` 和 `STREAM` 模式流式读取。仍须执行平台导出审批和总量校验。

## 5. 本地调度器怎么落地

以下为目标设计。已实现的接口与限制见[运行手册](PDG与PDQ运行手册.md)。

| 本地对象 | 必须记录的信息 | 用途 |
|---|---|---|
| 任务版本 | 代码版本、依赖、输入、目标分区、参数类型、时区、执行身份 | 发布后冻结。补数可指定旧版本 |
| 调度实例 | 工作流、节点、业务日期、分区、触发来源、授权主体 | 区分日常调度、手动执行、历史补数 |
| 执行尝试 | 尝试号、提交方式、地域、引擎、请求摘要、云 ID、原始状态 | 进程重启后按原 ID 续查 |
| 子任务 | 语句序号、任务 ID、进度、输出、失败原因、起止时间 | 发现部分失败，避免覆盖已成功步骤 |
| 产出与交付 | 目标表、批次目录、校验值、导入标识、发布状态、审批单号 | 确认下游读到正确批次 |

### 5.1 运行、补数与恢复

1. **触发**。按业务时区生成 `bizdate`。例如业务日 D 的次日等待 D 的数据到齐。先检查源表水位，再按同一业务日的依赖放行。调度时间和业务日期分别记录。
2. **抢占**。MySQL 事务锁定待执行尝试。同一环境、目标表、目标分区只允许一个写入者。整表覆盖锁整表。可用 Redis 辅助限流，Kafka 传递事件，MySQL 保存可恢复的事实记录。
3. **提交**。先记录提交意图、代码摘要和尝试号，再调用对应 Action。成功立刻落库所有云 ID。调度器实例重启时恢复轮询，禁止直接重发未核实的写入。
4. **核对**。提交超时但未收到 ID 时，状态记为“提交待核对”。结合引擎、执行身份、时间窗、SQL 标识、任务历史和目标批次核对。遇到多条候选或无法确认时，冻结本次写入并告警。不能假定 `CreateTasks` 天然幂等。
5. **轮询**。建议初始 2 秒，逐步退避至 15 秒并加随机抖动。将同地域、同身份、同接口的任务分组批查。状态查询失败只重试查询。限流和瞬时错误退避，语法、权限、缺表错误由任务负责人修正。
6. **验收**。全部预期子任务成功后核对产出。分区表只覆盖经校验的业务日期，追加写入需去重。文件先写独立批次目录。核对通过后再提交 StarRocks 导入，使用稳定的导入标签并查明既有导入结果。发布成功才触发下游。[DLC 覆盖写入](https://cloud.tencent.com/document/product/1342/61990)
7. **补数**。按日期拆实例，限制同时运行数。涉及滚动窗口时，重算受影响的后续分区。发布失败只重试发布步骤，避免重跑已确认的上游计算。

### 5.2 平台调用边界

下面给出本地接口草案。路径相对 `config.yaml` 的 API 前缀。浏览器始终使用本地 ID。

| 本地操作 | 交给后端的参数 | 后端行为 |
|---|---|---|
| `POST /offline/runs` | 已发布版本、业务日、参数、幂等键 | 返回 `runId`，后台按依赖提交 |
| `GET /offline/runs/{id}` | 本地实例 | 返回节点、进度、尝试、脱敏后的异常和产出 |
| `POST /offline/runs/{id}/cancel` | 取消原因 | 停止派发，对仍在执行的任务请求取消 |
| `POST /offline/backfills` | 节点、起止业务日、版本、并发上限 | 预估受影响分区，经授权后按日期排队 |
| `POST /queries` | SQL 或已授权查询方案、参数、行数上限 | 检查权限，返回 `queryId` |
| `GET /queries/{id}/rows` | 本地游标、页大小 | 校验归属与权限，取回字段、脱敏行集和下一页 |
| `POST /queries/{id}/exports` | 审批单号、字段、格式、用途 | 校验审批范围和有效期，异步生成可控下载 |
| `GET /catalog/tables` | 已授权数据源、库、关键词 | 查询可见表。详情单独获取列和分区 |

### 5.3 对接现有页面

| 现有入口 | 建议的数据来源和交互 |
|---|---|
| PDQ 即席查询 | 运行时创建本地查询实例。结果面板按游标取行，日志面板显示排队、执行、写入和错误。收起面板不取消任务 |
| PDQ 查询历史 | 每次运行独立留档。可见范围内保留 SQL、耗时和日志。结果过期后标明“结果已过期”，用户重跑生成新实例 |
| PDQ 导出记录 | 申请带入字段和行数，审批通过后才生成文件。CSV 优先验证云下载接口。Excel 由后端按批准范围生成，单独验证行数与字段类型 |
| PDD 创建 API | 从 PDQ 带入 SQL 定义，重新校验调用应用的范围和参数。高频查询先物化到 StarRocks。PDD 的分页参数和 API Key 由平台处理，云端游标和凭据留在后端 |

### 5.4 日志、历史和费用

- [DescribeTaskLog](https://cloud.tencent.com/document/api/1342/106509) 针对 Spark 作业。时间戳用毫秒，每页最多 1,000 条，透传 `Context`，其有效期 1 小时，总计最多 10,000 条。[ListTaskJobLogName](https://cloud.tencent.com/document/api/1342/106581) 与 [ListTaskJobLogDetail](https://cloud.tencent.com/document/api/1342/75645) 用于按日志文件排障。
- [DescribeTaskList](https://cloud.tencent.com/document/api/1342/125917) 与 [DescribeTaskDetail](https://cloud.tencent.com/document/api/1342/133415) 适合追溯历史。详情和 [DescribeTaskResourceUsage](https://cloud.tencent.com/document/api/1342/123808) 用 `TaskInstanceId`。单独存储历史实例 ID，与提交返回的 ID 分开。
- 查询消耗可评估 [DescribeTasksCostInfo](https://cloud.tencent.com/document/api/1342/106547) 和 [QueryTaskCostDetail](https://cloud.tencent.com/document/api/1342/104596)。两者当前文档均只列北京和新加坡。其他地域需先确认可用接口。补充记录排队时长、执行时长、扫描量、失败次数和引擎账单。计算指标不能直接代替账单。

## 6. 账号、数据权限与存储

| 检查 | 接入要求 |
|---|---|
| CAM 身份 | 为定时写入、交互只读、审批导出分别限定可用 Action。优先用服务角色或临时凭据。浏览器不保存云密钥 |
| DLC 授权 | 核实引擎、资源组、数据目录、库、表、列及运行角色。开发账号与生产写入账号分离 |
| 网络与存储 | 确认 API 地域、VPC 连通、COS 输入前缀读权限、结果目录写权限与过期策略，按接口详情核对支持地域 |
| 项目授权 | F1 全部登录用户可查看，F2 至 F4 先申请。常规授权时长为 7 日、30 日、90 日或 N 年，最长 3 年。F2、F3 明文查看须额外审批，仅 7 或 30 日。F4 不提供明文。所有用户导出均须审批，包括 F1 |
| SQL 与结果 | 对交互 SQL 限制写操作和外部路径。按真实执行身份限制可见表与列。对别名、嵌套查询、通配列和结果下载同样执行授权 |
| 审计 | 关联用户、服务身份、代码版本、业务日期、审批单、云请求 ID、任务 ID、处理行数与耗时。过滤凭据、SQL 字面值及敏感结果 |

上线前分三层测试。CAM 决定能否调云 API，DLC 与存储权限限定实际可读写的数据，PDS 判断平台用户的用途与范围。多人共享服务账号时，明确每一次请求的最终用户，不能依赖前端隐藏列实现隔离。[权限说明](https://cloud.tencent.com/document/faq/1342/95595) · [DLC 数据访问](https://cloud.tencent.com/document/product/1342/71250)

接入时继续使用项目 `config.yaml`。按环境设置地域、服务域名、数据源、默认库、引擎、资源组、时区、超时、轮询上限、允许的输出前缀和凭据引用。云凭据由服务器运行环境提供。[DescribeDatasourceConnection](https://cloud.tencent.com/document/api/1342/98586)、[DescribeNetworkConnections](https://cloud.tencent.com/document/api/1342/122146)、[DescribeAdvancedStoreLocation](https://cloud.tencent.com/document/api/1342/100578)、[DescribeStoreLocation](https://cloud.tencent.com/document/api/1342/58471) 可作为预检补充。生产任务账号无需购买、删除或升级引擎的权限。

## 7. 用仓库现有 SQL 验收

[日期维表 SQL](../数据方案/sql/dim_opr_date_f.sql) 含 `INSERT OVERWRITE TABLE dim.dim_opr_date_f`，会覆盖整张表。只在副本里改写目标为 `pda_poc.dim_opr_date_f`。先按列顺序和类型准备隔离表，测试身份禁止写入正式库。保留原文件。

| 步骤 | 测试 | 通过标准 |
|---|---|---|
| 1. 最小权限 | 列引擎、资源组、测试库表，尝试读写未授权目标 | 测试资源可用，越权操作被拒绝 |
| 2. 首次执行 | 发送 `SELECT 1`，用任务 ID 查状态和结果 | 得到一行一个值，能从本地追溯云请求 |
| 3. 日期维表 | 在隔离库执行改写后的脚本。成功后再发下方校验 SQL | 总数和去重数均为 1,826，日期从 2023-01-01 到 2027-12-31 |
| 4. 分页 | 执行第 3.3 节查询，设置每页 500 行 | 依次读到 500、500、200 行，无重复或遗漏 |
| 5. 执行依赖 | 让汇总依赖维表，故意提交错误列名，再修正重跑 | 写入未完成或失败时不放行，重跑后目标无重复 |
| 6. 恢复和取消 | 提交后重启本地执行器。模拟回包丢失、限流和运行中取消 | 已知 ID 恢复轮询，未知提交进入核对，取消后无意外发布 |
| 7. 审批与大结果 | 测试跨用户取数、过期授权、未审批导出。用合成数据验证大结果 | 越权被拒绝，审批交付可追溯，落盘总量与表内统计一致 |
| 8. 财务试点 | 选一个真实业务日，在隔离环境重跑输入、明细、汇总、StarRocks 发布 | 逐表核对行数、主键、金额和业务日。记录时延、并发和实际费用 |

```sql
SELECT COUNT(*) AS rows_total,
       COUNT(DISTINCT date_code) AS days_total,
       MIN(date_code) AS first_day,
       MAX(date_code) AS last_day
FROM pda_poc.dim_opr_date_f
```

**本地验证结果**

- 用工作区原始日期 SQL 做序列化测试，325,303 字节编码后为 433,740 字节。仅含库名和最小 `Tasks` 的 SDK 请求为 433,842 字节。解码与原始字节一致。
- 将样例的 `date_code` 和 `date_no` 导入 SQLite 内存库，执行文中两条 SELECT。核对出 1,826 个连续日期，首尾日期符合预期。限量查询读取 500、500、200 行。此项仅验证样例和读数逻辑，未运行 Spark 写入或测试云端游标。

**仍需真实环境验证**。当前租户可用地域、标准引擎与作业接口兼容性、网络、SQL 方言、批次结果保存、取消时的落盘行为、完整导出、实际性能与账单均待联调。先按上表通过测试，再决定是否替换 EMR 和 WeData 各自承担的部分。

## 8. 全量 API 覆盖与核验方式

[离线接口索引](腾讯云DLC接口索引.html) 是单文件，下载后直接用浏览器打开。默认展示非 AI 分组，支持按中文用途、Action、字段、官方分组及接入建议检索。点开接口查看必填项、嵌套结构、响应字段和官网链接。CSV 导出接口清单。JSON 导出所选接口的请求、响应和引用到的嵌套结构。

| 统计范围 | 数量 | 在本项目的用途 |
|---|---:|---|
| 任务 | 56 | 提交、实例、停止、日志、监控、成本、下载 |
| 数据表、元数据、数据库、元数据目录 | 16 + 35 + 4 + 1 | 选库选表、分区、表定义、查询结果、目录 |
| 服务配置、数据源连接 | 24 + 8 | 网络、存储、数据源及配置 |
| 数据引擎、标准引擎资源组、资源监控 | 14 + 12 + 1 | 引擎检查、资源隔离和运维 |
| 权限管理、数据优化、Ray | 27 + 3 + 1 | 授权、优化和相邻能力 |
| 非 AI 分组合计 | **202** | 含运维、旧接口和相邻能力，按用途选择 |
| AI DLC 的 19 个分组 | **178** | 保留查阅，首版离线数仓无需接入 |
| 全部 32 个官方分组 | **380** | 统计单位为公开 Action，未重复计入各语言 SDK 方法 |

### 任务分组的 56 个 Action

下表按调用场景重新排列。部分读取结果的接口在官网归入“数据表”，第 3、4 节已单列。

| 场景 | 官方接口 |
|---|---|
| 日常 SQL 与取消 | [CreateTasks](https://cloud.tencent.com/document/api/1342/59274)、[DescribeTasks](https://cloud.tencent.com/document/api/1342/53771)、[DescribeTaskResult](https://cloud.tencent.com/document/api/1342/66644)、[CancelTask](https://cloud.tencent.com/document/api/1342/58476)、[CancelTasks](https://cloud.tencent.com/document/api/1342/120822) |
| 脚本与旧入口 | [CreateScript](https://cloud.tencent.com/document/api/1342/53776)、[DescribeScripts](https://cloud.tencent.com/document/api/1342/53772)、[DeleteScript](https://cloud.tencent.com/document/api/1342/53774)、[CreateTask](https://cloud.tencent.com/document/api/1342/53775)、[CreateTasksInOrder](https://cloud.tencent.com/document/api/1342/59238) |
| 数据转移与下载 | [CreateImportTask](https://cloud.tencent.com/document/api/1342/71476)、[CreateExportTask](https://cloud.tencent.com/document/api/1342/71477)、[CreateResultDownload](https://cloud.tencent.com/document/api/1342/82008)、[DescribeResultDownload](https://cloud.tencent.com/document/api/1342/82007) |
| Spark 批 SQL | [CreateSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/92838)、[DescribeSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/98747)、[DescribeSparkSessionBatchSqlLog](https://cloud.tencent.com/document/api/1342/92837)、[CancelSparkSessionBatchSQL](https://cloud.tencent.com/document/api/1342/92839)、[DescribeSparkSessionBatchSQLCost](https://cloud.tencent.com/document/api/1342/107549) |
| 单次提交与作业实例 | [CreateSparkSubmitTask](https://cloud.tencent.com/document/api/1342/117422)、[CreateSparkAppTask](https://cloud.tencent.com/document/api/1342/74537)、[DescribeSparkAppTasks](https://cloud.tencent.com/document/api/1342/74533) |
| Spark 作业定义 | [CreateSparkApp](https://cloud.tencent.com/document/api/1342/74538)、[DescribeSparkAppJob](https://cloud.tencent.com/document/api/1342/74535)、[DescribeSparkAppJobs](https://cloud.tencent.com/document/api/1342/74534)、[ModifySparkApp](https://cloud.tencent.com/document/api/1342/74532)、[ModifySparkAppBatch](https://cloud.tencent.com/document/api/1342/93213)、[DeleteSparkApp](https://cloud.tencent.com/document/api/1342/74536) |
| TDLC 专用 | [CreateSparkAppForTDLC](https://cloud.tencent.com/document/api/1342/135114)、[ModifySparkAppForTDLC](https://cloud.tencent.com/document/api/1342/135113) |
| 会话生命周期 | [CreateNotebookSession](https://cloud.tencent.com/document/api/1342/86113)、[DescribeNotebookSession](https://cloud.tencent.com/document/api/1342/86112)、[DescribeNotebookSessions](https://cloud.tencent.com/document/api/1342/86309)、[DescribeNotebookSessionLog](https://cloud.tencent.com/document/api/1342/86312)、[DeleteNotebookSession](https://cloud.tencent.com/document/api/1342/86313) |
| 会话语句 | [CreateNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86315)、[CreateNotebookSessionStatementSupportBatchSQL](https://cloud.tencent.com/document/api/1342/86314)、[DescribeNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86311)、[DescribeNotebookSessionStatements](https://cloud.tencent.com/document/api/1342/86310)、[CancelNotebookSessionStatement](https://cloud.tencent.com/document/api/1342/86317)、[CancelNotebookSessionStatementBatch](https://cloud.tencent.com/document/api/1342/86316) |
| 任务检索和日志 | [DescribeTaskList](https://cloud.tencent.com/document/api/1342/125917)、[DescribeTaskDetail](https://cloud.tencent.com/document/api/1342/133415)、[DescribeTaskLog](https://cloud.tencent.com/document/api/1342/106509)、[ListTaskJobLogName](https://cloud.tencent.com/document/api/1342/106581)、[ListTaskJobLogDetail](https://cloud.tencent.com/document/api/1342/75645) |
| 监控和统计 | [DescribeTasksOverview](https://cloud.tencent.com/document/api/1342/107503)、[DescribeTasksAnalysis](https://cloud.tencent.com/document/api/1342/111587)、[DescribeClusterMonitorInfos](https://cloud.tencent.com/document/api/1342/118246)、[DescribeEngineNodeSpec](https://cloud.tencent.com/document/api/1342/122150)、[DescribeTaskMonitorInfos](https://cloud.tencent.com/document/api/1342/116877)、[DescribeEngineUsageInfo](https://cloud.tencent.com/document/api/1342/87876) |
| 消耗与费用 | [DescribeTaskResourceUsage](https://cloud.tencent.com/document/api/1342/123808)、[DescribeTasksCostInfo](https://cloud.tencent.com/document/api/1342/106547)、[QueryTaskCostDetail](https://cloud.tencent.com/document/api/1342/104596) |
| MCP | [DescribeMCPTask](https://cloud.tencent.com/document/api/1342/134617) |

### 核验记录

- 以 [DLC API 概览](https://cloud.tencent.com/document/product/1342/53787) 的 2026-12-11 版本为分组、接口链接和默认限频基线。对照 [腾讯云 Go SDK v1.3.240](https://github.com/TencentCloud/tencentcloud-sdk-go/tree/42afd347326e9f17a49ff9096d08ddfadd5119a7/tencentcloud/dlc/v20210125) 与 [腾讯云 CLI 3.1.229.1](https://pypi.org/project/tccli/3.1.229.1/)，三个来源的 380 个 Action 名称集合一致。
- 核对 380 个请求、380 个响应和 287 个嵌套结构，共 1,047 个模型、6,404 个字段。索引显示 CLI 类型和必填声明。Go 模型中的浮点数和日期时间存在语言映射差异。业务条件以接口详情为准。
- 本文 14 个 JSON 示例经上述 SDK 请求模型反序列化和再序列化核对。检验覆盖字段名、数据类型、顶层必填项和 SQL 编码。此项无法验证实际资源、角色权限或服务端业务校验。
- “首批”等接入建议由本项目划分。概览、单接口文档和 SDK 若出现限频差异，先按低值限流并以目标账号实测为准。接口存在不代表新账号、所有地域和任意引擎都可以使用。
