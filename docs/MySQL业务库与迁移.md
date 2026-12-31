<!--
[INPUT]: 顶层 environments、data.mysql、.env.example、两套 DDL 和旧数据。
[OUTPUT]: 说明公共库、各环境业务库、升级顺序、授权边界、检索与恢复。
[POS]: 主程序与独立模块遵守同一份分库约定。上线操作见 PDG 协作手册。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# MySQL 业务库与迁移

[文档中心](README.md) · [DDL 目录](../backend/common-open-engine/storage/ddl/) · [PDG 打包与 PDS 上线单](PDG协作发布与联调.md)

## 部署与分库

同一 MySQL 实例保留一个平台公共库。每个启用的环境另用一个业务库。集成验证使用 MySQL 8.0.29、InnoDB 和 utf8mb4。

| 配置 | 默认库 | 数据归属 |
| --- | --- | --- |
| `data.mysql.database` / `MYSQL_DATABASE` | `pda` | 登录、账号、基础角色、环境登记、平台任务配置、跨库上线单和审计 |
| `environments.databases.dev` / `MYSQL_DATABASE_DEV` | `pda_dev` | 开发业务数据、授权、申请 |
| `environments.databases.pre` / `MYSQL_DATABASE_PRE` | `pda_pre` | 预发业务数据、授权、申请 |
| `environments.databases.prod` / `MYSQL_DATABASE_PROD` | `pda_prod` | 生产业务数据、授权、申请 |

1. 首次接入旧数据时，先按下文停写并备份。原业务库继续用作公共库。不要把旧库配到某个环境。
2. DBA 预建公共库和已启用的环境库。应用不创建数据库和账号。各库对同一应用账号授予 SELECT、INSERT、UPDATE、DELETE、CREATE、ALTER、INDEX。按实际来源主机限制连接。使用下列默认库名时，可执行对应的建库语句。

```sql
CREATE DATABASE IF NOT EXISTS pda CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
CREATE DATABASE IF NOT EXISTS pda_dev CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
CREATE DATABASE IF NOT EXISTS pda_pre CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
CREATE DATABASE IF NOT EXISTS pda_prod CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
```

3. 将 [`.env.example`](../.env.example) 复制为 YAML 同目录的 `.env`。填写 `MYSQL_ADDRESS`、`MYSQL_USERNAME`、`MYSQL_PASSWORD` 和上表的库名。仅用 1 至 64 位英文字母、数字和下划线。库名不能重复、只靠大小写区分或指向系统库。
4. 在 [config.yaml](../config.yaml) 设置顶层环境。默认启用 `[dev, pre, prod]`。下例只需公共库、预发库、生产库。预发负责开发，生产接收上线。

```yaml
environments:
  enabled: [pre, prod]
  runtime: "${APP_ENV:-}"
  databases:
    pre: "${MYSQL_DATABASE_PRE:-pda_pre}"
    prod: "${MYSQL_DATABASE_PROD:-pda_prod}"
```

5. 按实例填写 `REDIS_ADDRESS`、`REDIS_USERNAME` 和 `REDIS_PASSWORD`。主程序和独立服务共用库名映射、启用顺序和缓存。先执行一次 `-check-data`，再从仓库根目录启动服务。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe -config .\config.yaml -check-data
.\bin\pda-open-engine-app.exe -config .\config.yaml
```

普通启动先在只读事务中检查公共库和所有启用的环境库，核对可见性及已有的双向绑定。再按库升级并完成首次数据复制。全部成功后开放 HTTP 服务。日志「MySQL 业务表已就绪」按库输出版本和执行数。再次启动且版本未变化时，`applied` 为 0。

`-check-data` 执行上述只读检查，也探测 StarRocks、Redis 和 Kafka。任何检查失败都返回非零退出码。它不执行 DDL，不能证明有建表权限。`-check-dlc` 的使用见 [运行手册](PDG与PDQ运行手册.md)。

## 选择环境与运行进程

后端只读取一个变量文件。默认读取所选 YAML 同目录的 `.env`。省略 `-env` 时允许该文件不存在。显式指定的文件必须可读。`-config` 和 `-env` 的相对路径都从启动工作目录解析。

在 IDEA 或 GoLand 的「运行 → 编辑配置」中将工作目录设为仓库根目录。「程序参数」可填 `-config .\config.yaml -env .\.env.pre`。需要时将各环境存成不同的运行配置。不要在程序参数中填密码。

一份配置即可支持所有启用环境。若分别部署调度进程，每个进程选用一份变量文件，并配置独立的监听地址。

```powershell
.\bin\pda-open-engine-app.exe -env .\.env.dev
.\bin\pda-open-engine-app.exe -env .\.env.pre
.\bin\pda-open-engine-app.exe -env .\.env.prod
```

文件名只决定读取哪份配置。`APP_ENV` 选择本进程负责的定时调度和云执行环境。留空取 `environments.enabled` 首项。列表按 dev、pre、prod 的顺序选择，首项只能为 dev 或 pre。旧 YAML 未声明顶层 `environments` 时，沿用 `execution.pdg.environments` 和 `runtime`，环境库默认名为 `公共库名_环境编码`。请勿同时声明新旧两处配置。

用户在全局搜索旁选择环境。切换前保存个人记录及待提交的本地草稿，退出当前工作区，重新读取会话和目标环境权限。各标签页独立选择环境。请求头 `X-PDA-Environment` 只接受已启用的环境编码，未传时使用首项。空值、未启用的环境和重复请求头会被拒绝。服务端依据配置选择库。切换页面不改变调度进程和云凭据。部署前配置正式身份和执行模式，见 [PDG 协作发布与联调](PDG协作发布与联调.md)。

- 进程变量优先于选定文件。进程中显式空值也覆盖文件。`${变量名:-默认值}` 在值为空或缺失时取默认值。`${变量名}` 需要非空值。后端只替换指定字段的整值，不改写 YAML。
- 兼容旧配置的 `password_env` 字段。与 `password` 二选一。默认模板也接受旧变量 `PDA_MYSQL_PASSWORD`、`PDA_STARROCKS_PASSWORD` 和 `PDA_REDIS_PASSWORD`。同一来源优先使用新名称。切换环境时检查 IDE 中是否残留旧变量。
- 使用 UTF-8 和每行一个 `KEY=value`。空行和以 `#` 开头的注释行会跳过。含空格、`#`、`$`、`=` 或反斜杠的值建议用单引号包住。单引号内保留原文。双引号支持转义。文件内不展开变量。重复变量会阻止启动。
- 环境文件只供后端读取。限制文件读取权限。不要把密码写入模板、构建产物或前端目录。修改变量文件后重启对应后端进程。

## 启动时报 MySQL 1045

默认配置下，缺少密码会在连接前提示 `缺少非空环境变量 MYSQL_PASSWORD`。检查 `-config`、`-env`、工作目录以及进程中是否有同名空变量。

- `using password: NO` 表示本次连接没有使用密码。在 IDEA 或 GoLand 的「运行 → 编辑配置」中选择实际启动后端的配置，在「环境变量」中设置对应变量，重新启动。避免把密码写入共享运行配置或提交到 Git。
- `using password: YES` 表示连接携带了密码。核对目标实例、账号密码和 MySQL 允许该账号连接的来源主机。

在同一运行配置中临时添加程序参数 `-check-data`。看到 `client=mysql` 的「连接正常」即可确认登录。其他数据源的失败单独排查。移除参数后再正常启动。

## 从旧版本迁移

等待任务完成，关闭编辑窗口，确认不再续租。停止所有旧版写入进程。备份同一时点的公共库和环境库、配置以及完整的 `services.pdg.storage` 目录。升级期间不要混跑新旧程序。

### 已使用单库 MySQL

- 先用一个进程启动。公共库保留旧表和登录会话。按原账号的最新授权版本提取全局基础角色。未标环境的旧业务授权、导出及普通申请仅归 dev。运维单按原申请的目标环境分配。只开 pre 和 prod 时，旧开发授权不自动转给预发，请按环境核对并重新授权。
- 首次绑定按原环境复制工作区、版本、对象、流作业回执。按工作区归属复制历史实例、调度进度和基线结果。不同环境共用同一旧工作区编号、仍有有效租约或活动实例时停止复制。先在原系统核对归属和终态。
- 复制和双向绑定共用一个 InnoDB 事务。任一步失败则回滚该批业务写入。已完成的 DDL 仍然保留。重启时已有绑定的库不再导入。停用环境不会删除库。修改已绑定的库名或将库交换使用会阻止启动。
- 在 PDS 分别核对账号角色、各环境授权和申请。核对 PDG 工作区版本及实例后再恢复写入。回退版本时，应一起恢复升级前备份。旧表只保留迁移时的数据，无法反映升级后的写入。

### 从离线目录首次导入

1. 将 `services.pdg.storage` 指向旧目录。相对路径从配置文件所在目录解析。默认值是 `.pda-data/pdg-demo`。首个启动的 PDG 进程决定导入来源。
2. 先用一个主程序或独立 PDG 进程启动。第一次初始化工作区时，优先读取 `metadata.db` 和同目录已有的 `runs.db`。导入工作区、版本、对象、单据、审批、审计、作业回执、执行记录、调度分钟与基线摘要。若 `runs.db` 有 `run_checks` 表，同时导入归档的完整运行摘要。若原库有 `task_policy` 表，同时导入各版新建任务配置。无历史配置时默认全部启用。
3. 缺少 `metadata.db` 时，从 `projects.json` 读取工作区。案例元数据取自 `seed.json` 或内嵌脱敏样例。没有工作区文件时按案例初始化。新启用的后续环境从空目录开始。
4. 重新登录。在 PDG 核对任务、工作流、版本和运行历史。在 PDS 核对历史上线单。确认后再启用其余服务。

旧文件原地保留。登录会话和编辑租约不跨库复制。发现 `.writing`、未过期租约或活动实例时停止导入。先在原系统核实任务终态与写入状态。导入数据和首次初始化标志共用一个事务，失败后修复原因再启动。

MySQL 已有初始化记录时，不再从目录覆盖工作区。切换案例另配一套空库。上传的 JAR 仍放在 `jars/`。多进程共享同一份程序包。备份和恢复时保持库与程序包版本一致。

## 表与字段

按项目规范使用 `分层_业务域_实体_粒度`。平台业务记录属于源层，归入运营域，使用非分区全量后缀。模板写成 `pda.src_opr_实体_f`。运行时只替换已校验的库名。所有 MySQL 业务 SQL 使用库名限定表名。 `pda.` 在模板中表示当前路由库，`platform.` 固定表示公共库。跨环境发布使用同一连接上的跨库事务。应用不执行 `USE`。

字段使用英文小写与下划线。按实体和属性命名，代码用 `_code`，编号用 `_no`，状态用 `_status`，时间用 `_time`。表、字段均有中文注释。状态、类别在注释中列明取值。当前业务表不分区。后续时间分区按约定使用 `travel_date`，格式为 `YYYYMMDD`。

### 公共库

| 表 | 用途 |
| --- | --- |
| `pda.src_opr_pda_schema_version_f` | 版本、脚本名、内容摘要、迁移状态、完成时间 |
| `pda.src_opr_pds_session_f` | 登录令牌摘要、账号、身份来源和过期时间 |
| `pda.src_opr_pds_account_f` | PDS 新增账号。主键为登录方式和账号，平台模式仅保存密码哈希 |
| `pda.src_opr_pda_environment_f` | 登记环境编码与唯一库名。和环境库内的绑定行相互校验 |
| `pda.src_opr_pds_role_f` | 账号全局基础角色、角色版本、授权序号、操作人和时间 |
| `pda.src_opr_pds_task_policy_f` | 新建任务配置版本、启用类型和 SQL 引擎、修改人和时间 |
| `pda.src_opr_pdg_origin_f` | 工作区初始案例和写事务的互斥行 |
| `pda.src_opr_pdg_stage_f` | 已初始化的环境 |
| `pda.src_opr_pdg_release_f` | 源与目标环境、单据、审批轨迹和冻结上线包 |
| `pda.src_opr_pdg_audit_f` | 操作账号、环境、对象与动作 |

公共库内仍保留旧版迁移脚本创建的业务表，供首次复制和旧目录导入使用。排查当前业务数据时，请查对应环境库。

### 环境库

以下以开发库为例。预发和生产使用相同表结构，独立记录结构版本。

| 表 | 用途 |
| --- | --- |
| `pda_dev.src_opr_pda_schema_version_f` | 版本、脚本名、内容摘要、迁移状态、完成时间 |
| `pda_dev.src_opr_pds_access_f` | 按登录方式、账号、版本追加授权快照，记录操作人和时间 |
| `pda_dev.src_opr_pds_request_f` | 按登录方式、账号与授权版本保存申请、审批轨迹和到期时间。仅导出单保存受限快照 |
| `pda_dev.src_opr_pdg_workspace_f` | 当前环境的开发、运维和查询快照 |
| `pda_dev.src_opr_pdg_version_f` | 已提交版本、提交人和内容 |
| `pda_dev.src_opr_pdg_object_f` | 目录、任务和工作流索引 |
| `pda_dev.src_opr_pdg_lease_f` | 编辑租约、占锁账号、时间和客户端 |
| `pda_dev.src_opr_pdg_stream_f` | Oceanus 作业回执及绑定版本 |
| `pda_dev.src_opr_pdg_run_f` | 实例进度、心跳、停止请求和日志 |
| `pda_dev.src_opr_pdg_run_check_f` | 上线预检按工作区、执行模式与目标保留移出日志的最近完整运行摘要 |
| `pda_dev.src_opr_pdg_outcome_f` | 已移出完整记录的当日基线结果 |
| `pda_dev.src_opr_pdg_tick_f` | 各调度计划已领取的最近逻辑分钟 |
| `pda_dev.src_opr_pda_binding_f` | 标识本库唯一的所属公共库和环境 |
| `pda_dev.src_opr_pda_collection_f` | 按身份来源、账号、模块和集合保存结构版本、内容版本与记录数 |
| `pda_dev.src_opr_pda_record_f` | 按记录拆行。标识、名称、排序、创建时间、修改时间独立检索，JSON 保留模块属性 |

个人记录包括工作台收藏、查询文件与历史、标签业务域和模型、服务目录与接口。服务端校验登录账号、模块权限、环境和集合版本。多集合保存发生版本冲突时整批回滚。查询结果行集和 API Key 不写入个人记录。开发环境兼容无环境前缀的本地草稿。

授权、申请、工作区和运行快照保留原始内容。生成列提供常用检索字段。比如查看工作区版本及最近运行人，无需在客户端解析快照。

```sql
SELECT workspace_id, workspace_name, revision_no, ops_revision_no, query_revision_no, task_count, flow_count
FROM pda_dev.src_opr_pdg_workspace_f;
SELECT run_id, target_id, run_status, initiator_id, started_time, finished_time
FROM pda_dev.src_opr_pdg_run_f ORDER BY run_no DESC LIMIT 20;
```

上线核验合并最近 60 条运行记录与归档摘要。摘要保留版本、状态、任务标识和结束时间，不含脚本、参数或日志。升级前已移出运行记录的实例没有摘要，重新整体运行后再申请上线。

## 后续变更

结构脚本随 Go 二进制发布。启动时在同一连接上获取库级锁，等待上限为 30 秒。启动迁移整体限时两分钟。按以下约定维护 [storage/ddl](../backend/common-open-engine/storage/ddl/)。

- 公共库和环境库都用 `0000_history.sql` 引导独立的版本表。公共库 `0001` 至 `0008` 保留历史结构，`0009` 增加环境登记、基础角色与上线单索引。环境库脚本在 [ddl/environment](../backend/common-open-engine/storage/ddl/environment/)。`0001` 至 `0005` 依次建立授权与申请、开发、运维、业务记录和检索列。
- 已发布的文件名和内容保持不变。新增变更使用下一个连续编号，公共库从 `0010` 起，环境库从 `0006` 起。使用仓库脚本文件头，更新目录地图并重新编译。多条语句之间单独一行写 `-- +statement`。
- 执行前校验历史文件名、编号和 SHA-256 摘要。摘要统一去除 UTF-8 BOM 和 Windows 换行差异。版本跳号、历史改写、使用旧程序连接新库均会阻止启动。
- 脚本执行前记为 `applying`，全部语句成功后记为 `applied`。MySQL 的 DDL 会隐式提交。中途失败时可能已有部分结构变化。保留日志和现场，核对失败脚本与实际表结构。优先恢复到变更前的整库备份，再使用匹配版本启动。不要直接删除版本记录或把未完成脚本标为成功。

可用以下只读查询复核版本。使用自定义库名时相应替换 `pda`。

```sql
SELECT version_no, script_name, migration_status, applied_time
FROM pda.src_opr_pda_schema_version_f
ORDER BY version_no;
```

## 缓存与离线模式

Redis 缓存相邻环境的对象差异摘要，保留五分钟。键包含库、环境、工作区标识、版本与更新时间的摘要。任一侧版本变化都会换键。缓存不含脚本正文、配置、凭据或审批决定。Redis 不可用时，按 MySQL 中的同一份版本快照计算。预检、提交、审批和发布均读取业务库。

仅本机离线演示可在 `.env` 设置 `DATA_BUSINESS=sqlite`。只允许回环监听，不能开启真实 DLC 或 Oceanus。此时会话在 `identity.storage`，元数据和实例在 `services.pdg.storage`。该模式不回写 MySQL。PDQ 的 `local` 仍在内存 SQLite 上只读查询脱敏样例，与业务库独立。

## 集成测试

常规 `go test ./...` 没有指定测试库时跳过 MySQL 集成项。单独准备三个可丢弃的空库，名称以 `pda_test_` 开头，分别赋给 `PDA_TEST_MYSQL_DATABASE`、`PDA_TEST_PDG_DATABASE` 和 `PDA_TEST_PDS_DATABASE`，依次用于版本迁移、运行日志和跨服务账号授权。测试账号固定为 `tester`。在测试进程设置 `PDA_TEST_MYSQL_ADDR` 为 `127.0.0.1:端口`，用 `PDA_TEST_MYSQL_PASSWORD` 注入测试密码。测试会写入数据和模拟失败版本，不可指向应用库。

设置 `PDA_TEST_SCHEMA_PREFIX` 后同时测试分库。为每个用例预建 `前缀_用例_库标识` 四个空库。用例为 `access`、`assets`、`legacy`、`release`。库标识为 `platform`、`dev`、`pre`、`prod`。例如 `pda_test_01_access_platform`。每次改用未使用的测试库。

```powershell
go test -overlay backend/test/overlay.json -count=1 -v -run TestMySQL ./backend/common-open-engine/auth ./backend/common-open-engine/storage ./backend/pdg-open-engine/scheduler ./backend/pdg-open-engine/api
```
