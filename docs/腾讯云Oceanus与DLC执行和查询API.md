<!--
[INPUT]: 腾讯云 Oceanus 与 DLC 的 API 概览、数据结构和单接口文档。
[OUTPUT]: 区分作业、SQL 会话、任务状态、行结果和导出。给出调用顺序与验收条件。
[POS]: PDA 执行端选型与接入依据。运行配置见 PDG 与 PDQ 运行手册。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# PDG 和 PDQ 如何使用 Oceanus 与 DLC

2026-12-28 核对官方文档。本文区分目标方案与[当前实现](PDG与PDQ运行手册.md)。

[协作发布与联调](PDG协作发布与联调.md) 给出本仓库的执行范围。DLC 可从命令行验证离线提交、查态和取数。Oceanus 绑定已有作业，按版本启动、查态、暂停、恢复和停止。下文的资源创建、保存点和跨版本恢复属于接入方案。
本次未创建云资源。下列示例只展示请求体，不含签名或用户数据。

## 先选正确的接口

| 业务问题 | 谁负责 | 云端调用 | 成功依据 |
| --- | --- | --- | --- |
| 每天 7 点按依赖跑门店日报 | PDG 保存代码、计算业务日、排队和调度 | DLC 按就绪节点提交 SQL | 每个任务到达成功终态，业务校验通过 |
| 订单变更持续写入实时汇总表 | PDG 发布和运维 Flink 作业 | Oceanus 创建作业、配置版本、启动 | 指定版本在运行，延迟与产出正常 |
| 查最近一天门店销售额 | PDQ 校验权限、记录查询、分页 | DLC 执行一次查询，随后取结果 | 收到列定义与行数据，空集也有效 |
| 检查 Flink 会话中的库和表 | PDG 做 SQL Gateway 调试 | Oceanus 执行语句、取下一批 | 根据返回类型、错误和结果游标判断 |
| 看实时计算的业务明细 | PDQ 读取作业写入的目标表 | 写入 DLC 可见表后以 DLC 查询，写入 StarRocks 则用对应只读连接 | 业务表水位达到目标时间 |
| 下载全量数据 | PDS 审批，PDQ 创建导出记录 | DLC 单独的结果下载接口 | 审批仍有效，文件生成成功且接收者匹配 |

**编排留在 PDA。** 工作流、目录、草稿、版本、定时计划、依赖和重跑决策由我们的服务器保存。云端仍要有可用的地域、引擎或集群、网络、数据源、权限和依赖。纯 SQL 可以按次传代码。Flink 常驻作业需要维护云上版本与状态，JAR 或 Python 包需要另行准备资源。

不要把作业日志、库表元数据、行结果和下载地址放进同一个字段。查询历史只查看当时的结果。重新执行必须创建一次新的查询。

## Oceanus · 实时作业

服务为 `oceanus.tencentcloudapi.com`，API 版本为 `2019-04-22`。[请求结构](https://cloud.tencent.com/document/api/849/52012) · [接口总览](https://cloud.tencent.com/document/api/849/52019) · [结构字典](https://cloud.tencent.com/document/api/849/52010)

1. 先用 `DescribeWorkSpaces` 和 [DescribeClusters](https://cloud.tencent.com/document/api/849/76832) 核实服务账号可见的工作空间、集群与运行版本。记录地域、`WorkSpaceId`、`ClusterId`。这是部署绑定，PDG 用户仍直接进入数据开发。
2. 首次发布调用 [CreateJob](https://cloud.tencent.com/document/product/849/52009)。传唯一的 `Name`、`JobType`（1 为 SQL，2 为 JAR）、`ClusterType`。独享集群还要传 `ClusterId`。保存 `JobId`，后续发布复用。创建超时先查已有作业，避免重复创建。
3. 每版调用 [CreateJobConfig](https://cloud.tencent.com/document/api/849/52004)。SQL 作业示例中的 `ProgramArgs` 是序列化的 JSON **字符串**，内部 `SqlCode` 是 UTF-8 SQL 的 Base64，`Metadata` 也按该作业的引用表和变量单独编码。并行度、资源引用、日志和检查点参数随版本冻结。JAR 走 `CreateResource`、`CreateResourceConfig` 和 `ResourceRefs`。保存响应 `Version`，用 [DescribeJobConfigs](https://cloud.tencent.com/document/api/849/52875) 复核。
4. [RunJobs](https://cloud.tencent.com/document/api/849/52007) 传 `WorkSpaceId` 和 `RunJobDescriptions[]`。每个元素传 `JobId`、明确的 `JobConfigVersion` 和 `RunType`。保留 `JobRunningOrders` 与 `RequestId`。下发启动请求后继续查状态。
5. [DescribeJobs](https://cloud.tencent.com/document/api/849/52008) 按 `JobIds` 核对运行状态及实际发布版本。结合 [作业详情](https://cloud.tencent.com/document/api/849/137733)、[运行时信息](https://cloud.tencent.com/document/api/849/111554) 将作业和实例分开跟踪。指定实例时传 `JobInstanceSerialId`。启动失败看 [启动日志](https://cloud.tencent.com/document/api/849/95069)，状态迁移查 [作业事件](https://cloud.tencent.com/document/api/849/102554)。
6. 有状态升级先 [触发快照](https://cloud.tencent.com/document/api/849/75095)，再 [查询快照](https://cloud.tencent.com/document/api/849/74226) 和 [检查可用性](https://cloud.tencent.com/document/api/849/74227)。保存可恢复的 ID 或路径。调用 [StopJobs](https://cloud.tencent.com/document/api/849/52006) 后确认旧实例停止，再用新版本恢复。保留旧版本与快照，先核对算子状态兼容性、消费位点和下游写入幂等性。

**文档差异**　启动、停止接口的示例里出现了 0。按[数据结构中的 RunJobDescription、StopJobDescription](https://cloud.tencent.com/document/api/849/52010)，`RunType` 用 1 启动、2 恢复，`StopType` 用 1 停止、2 暂停。联调先用隔离作业核实，不能照抄示例中的 0。运行中的 Flink 作业不能作为已完成的离线前置任务。下游按水位或分区就绪条件触发。

### SQL Gateway 如何取数

以 `SHOW DATABASES;` 验证会话，先调 [RunSqlGatewayStatement](https://cloud.tencent.com/document/api/849/100320)。

```json
{"ClusterId":"cluster-example","Sql":"U0hPVyBEQVRBQkFTRVM7"}
```

首次可省略 `SessionId`。检查 `ErrorMessage` 后保存返回的 `SessionId` 和 `OperationHandleId`。官方页面标注线上会话默认 30 分钟。一次操作只复用本用户、本集群的会话。

再调 [FetchSqlGatewayStatementResult](https://cloud.tencent.com/document/api/849/100321)。

```json
{"ClusterId":"cluster-example","SessionId":"session-example","OperationHandleId":"operation-example"}
```

- 首次省略 `ResultUri`。下一批把 `NextResultUri` 原样放回 `ResultUri`，不在服务器上直接访问该 URI。按集群要求传 `FlinkVersion`。
- 检查 `ErrorMessage`、`ResultType`、`IsQueryResult`、`ResultKind`。有结果时读 `Results.Columns`、`RowFormat` 与 `Data[].Fields`。保留变更行的类型，不把撤回和更新都当新增。
- 等待时退避并限制总时长。明确结束才结束读取。游标长期无进展、会话过期或格式未知时提示重新发起。不能仅凭一页无数据判定完成。当前概览未列独立的 Gateway 取消接口，停止本地轮询不能宣称远端已停。
- 上线前核对目标集群支持的语句与返回类型。无界流使用限时预览或查询已落地表，不能无限轮询充当历史明细接口。

### Oceanus 接口清单

按[官方概览](https://cloud.tencent.com/document/api/849/52019)整理，覆盖核对时列出的 54 个 Action。资源购买、扩缩容、续费和删除均不属于日常提交权限。

| 分组 | Action |
| --- | --- |
| 日志相关 | `DescribeJobSubmissionLog` |
| 资源相关 | `CheckConnectorName`、`CreateResource`、`CreateVariable`、`DeleteResources`、`DescribeResourceRelatedJobs`、`DescribeResources`、`DescribeSystemResources`、`DescribeVariables`、`CreateConnector`、`ModifyConnector`、`ParseConnector` |
| 资源配置相关 | `CreateResourceConfig`、`DeleteResourceConfigs`、`DescribeResourceConfigs` |
| 元数据相关 | `CreateMetaTable`、`ModifyMetaTable`、`GetMetaTable` |
| 权限相关 | `CreateWorkSpace`、`DeleteWorkSpace`、`DescribeWorkSpaceUsers`、`ModifyWorkSpace`、`DescribeWorkSpaces` |
| 集群 | `DescribeClusters`、`CreateOceanusCluster`、`DeleteOceanusCluster`、`RenewOceanusCluster`、`ScaleOceanusCluster` |
| 其他 | `CreateFolder`、`CreateMetaDatabase`、`DeleteFolders`、`DeleteTableConfig`、`DescribeTreeJobs`、`ModifyFolder`、`DescribeTreeResources`、`DescribeFolder` |
| 作业 | `CheckSavepoint`、`CopyJobs`、`DeleteJobs`、`DescribeJobEvents`、`DescribeJobSavepoint`、`ModifyJob`、`RunJobs`、`StopJobs`、`TriggerJobSavepoint`、`CreateJob`、`DescribeJobs`、`DescribeJobDetail`、`DescribeJobRuntimeInfo`、`FetchSqlGatewayStatementResult`、`RunSqlGatewayStatement` |
| 作业配置 | `CreateJobConfig`、`DeleteJobConfigs`、`DescribeJobConfigs` |

## DLC · 离线开发和即席查询

服务为 `dlc.tencentcloudapi.com`，API 版本为 `2021-01-25`。[当前概览](https://cloud.tencent.com/document/api/1342/53787) · [任务数据结构](https://cloud.tencent.com/document/api/1342/53778) · [完整接口检索](腾讯云DLC接口索引.html) · [离线方案与隔离库用例](腾讯云DLC离线开发与调度.md)

### 提交一次，按 ID 查询

1. 先核实数据源、默认库、引擎和资源组。用 [DescribeDatabases](https://cloud.tencent.com/document/api/1342/53773)、[DescribeTables](https://cloud.tencent.com/document/api/1342/53767)、[DescribeTable](https://cloud.tencent.com/document/api/1342/53768) 获取元数据。这三个接口不返回表内的业务行。指定默认库不能限制跨库 SQL。
2. PDG 调度器在本地冻结工作区版本、节点范围和业务时间。PDQ 只提交用户当前选中的只读语句。两者按各自的服务身份调用 [CreateTasks](https://cloud.tencent.com/document/api/1342/59274)。下面的 SQL 是 `SELECT 1`。SQL 文本只编码一次。库名和引擎名需换成实有配置。

```json
{
  "DatabaseName": "pda_sandbox",
  "DatasourceConnectionName": "DataLakeCatalog",
  "DataEngineName": "pda_query",
  "Tasks": {"TaskType": "SQLTask", "FailureTolerance": "Terminate", "SQL": "U0VMRUNUIDE="}
}
```

3. Presto 用 `SQLTask`，Spark SQL 用 `SparkSQLTask`。Spark 资源组按引擎填 `ResourceGroupName`。批量上限 50 条，`Proceed` 与 `Terminate` 决定批内失败后是否继续。首版优先一个节点对应一条 SQL，便于精确重试和对账。记录 `RequestId`、`BatchId`、有序的 `TaskIdSet`。单条入口 [CreateTask](https://cloud.tencent.com/document/api/1342/53775) 的请求结构不同。
4. [DescribeTasks](https://cloud.tencent.com/document/api/1342/53771) 用 `Filters` 按 `task-id` 精确查，每批最多 50 个 ID。用返回的 `TaskList[].Id` 匹配，不按数组下标匹配。刚提交列表暂空时有限等待。不要重新提交。
5. [DescribeTaskLog](https://cloud.tencent.com/document/api/1342/106509) 传 `TaskId`、毫秒时间窗、`Limit` 和后续 `Context`。日志与行结果独立翻页。历史排查另查 [DescribeTaskDetail](https://cloud.tencent.com/document/api/1342/133415)，该接口入参叫 `TaskInstanceId`。
6. [CancelTask](https://cloud.tencent.com/document/api/1342/58476) 传单个 `TaskId`。请求被接受后仍核对终态。下游停止派发。若任务已经成功，记录真实产出，不能宣称写入已撤回。

| 云端 State | 本地处理 |
| --- | --- |
| 0、4、1、3 | 初始化、排队、运行、写入中。继续等待。 |
| 2 | 执行成功。PDG 放行满足依赖的下游，PDQ 转为读取结果。 |
| -1、-3 | 执行失败或已取消。保留原因与任务标识，停止受影响的分支。 |
| 未知、缺失或网络中断 | 限时核对。超过时限标记待核对，避免重复提交写任务。 |

### 查询业务行

首选 [DescribeTaskResult](https://cloud.tencent.com/document/api/1342/66644)。适用于 SparkSQL 和 PrestoSQL。只支持近 30 天内的任务，仍须检查结果是否已经过期。

```json
{"TaskId":"<已成功的任务 ID>","MaxResults":100}
```

- 读取 `Response.TaskInfo`，核对 ID 和状态。对象不存在与成功后返回空集必须分别表示。
- 按 `ResultSchema` 原始列顺序读取名称和类型。对 `ResultSet` 字符串再做一次 JSON 解析，得到二维数组。只有编码字段时，对 `ResultSetEncode` 先做 Base64 解码。保留 NULL、空串、同名列和大整数。
- 每次最多 1,000 行。下一次传上次的 `TaskInfo.NextToken`。空页有新游标就继续。游标重复、行宽异常、结构变化或解码失败应停止并报告。预览达到上限时标明截断，不能将预览行数当成表总量。
- [QueryResult](https://cloud.tencent.com/document/api/1342/98524) 是另一条取数路径。它接收 `TaskId` 和 `NextToken`，结果、列与游标在 `Response` 下，不支持按 `MaxResults` 控制页大小。需核实支持地域，不能混用两套游标。
- 导出全部走审批。通过后才允许 [CreateResultDownload](https://cloud.tencent.com/document/api/1342/82008) 按 `TaskId`、`Format` 发起，再用 `DownloadId` 调 [DescribeResultDownload](https://cloud.tencent.com/document/api/1342/82007)。交付文件前再核对范围与有效期。浏览器不持有云端凭据、原始游标或长期有效下载地址。

## 故障处理与验收门槛

| 场景 | 验收标准 |
| --- | --- |
| 提交超时且没有远端 ID | 记为待核对，按身份、时间窗、引擎和已有实例查证。写操作不自动重放。 |
| 离线分支失败 | 阻断其下游，独立分支可以完成。部分运行和校验不能满足生产基线。 |
| 目标表跨天 | 参数按调度时区和逻辑触发时刻展开。补数沿用原业务时间。 |
| 即席查询 0 行、跨页、长整数、空值 | 元数据仍可读，列顺序与精度不变。重复读页不重新执行。 |
| 取消与成功同时到达 | 分开记录取消意图、确认结果和任务终态。核实写入与计费。 |
| 流任务升级 | 快照可用且应用版本正确。旧实例停止后从已核实的位点恢复，检查重复和缺失。 |
| 云资源不可用 | 页面明确返回失败或待核对，禁止用本地演示数据代替云结果。 |
| 用户越权或权限过期 | 提交、查看、下载分别复核。不得信任前端传入的身份或云任务 ID。 |

接入真实数据前，PDG 写账号、PDQ 只读账号、导出账号分离。CAM 控制调用，数据源控制库表和列，PDS 负责平台用户、F1 至 F4、行范围和导出审核。仅授予必要操作，优先临时凭据。先用隔离库、脱敏视图、专用资源组和费用上限做小流量验证。日志只留受控标识与错误分类。[DLC 授权清单](https://cloud.tencent.com/document/product/598/69918) · [腾讯云 Go SDK](https://github.com/TencentCloud/tencentcloud-sdk-go)
