<!--
[INPUT]: config.yaml、.env.example、启动变量、storage/ddl 版本脚本与 PDG 原始数据目录。
[OUTPUT]: 说明按环境启动、新库接入、登录诊断、PDS 账号、授权与申请表、旧库迁移、缓存边界、升级和故障恢复。
[POS]: 主程序与独立模块的共享启动约定。上线操作见 PDG 协作手册。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# MySQL 业务库与迁移

[文档中心](README.md) · [DDL 目录](../backend/common-open-engine/storage/ddl/) · [PDG 打包与 PDS 上线单](PDG协作发布与联调.md)

## 启动前准备

1. 准备 MySQL 业务库和应用账号。仓库默认库名与账号均为 `pda`。使用 InnoDB、utf8mb4。集成测试使用 MySQL 8.0.29。
2. 在业务库范围内授予读写表、建表、修改表和建索引所需权限。应用不创建数据库和账号。程序通过 `GET_LOCK` 串行执行结构变更。
3. 首次配置时将 [`.env.example`](../.env.example) 复制到 `config.yaml` 同目录，命名为 `.env`。在副本中填写 `MYSQL_ADDRESS`、`MYSQL_USERNAME`、`MYSQL_DATABASE` 和 `MYSQL_PASSWORD`。库名只允许 1 至 64 位英文字母、数字和下划线。
4. 填写 `REDIS_ADDRESS`。按实例配置 `REDIS_USERNAME` 和 `REDIS_PASSWORD`。默认 Redis 使用 DB 0。主程序与独立服务应连接同一套业务库和缓存。

首次接入旧数据时，先完成下一节的停写与备份。从仓库根目录启动。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe -config .\config.yaml
```

普通启动先准备业务表，再开放 HTTP 服务。日志中的「MySQL 业务表已就绪」包含库名、当前版本和本次执行的脚本数。再次启动且版本未变化时，`applied` 为 0。MySQL 连接失败或迁移失败会阻止启动。

`-check-data` 只探测 MySQL、StarRocks、Redis 与 Kafka 的连通性。检查失败会返回非零退出码。它不执行 DDL。`-check-dlc` 也不初始化业务表。

## 在不同环境启动

后端只读取一个变量文件。默认读取所选 YAML 同目录的 `.env`。省略 `-env` 时允许该文件不存在。显式指定的文件必须可读。`-config` 和 `-env` 的相对路径都从启动工作目录解析。

在 IDEA 或 GoLand 的「运行 → 编辑配置」中将工作目录设为仓库根目录。「程序参数」可填 `-config .\config.yaml -env .\.env.pre`。需要时将各环境存成不同的运行配置。不要在程序参数中填密码。

从模板分别准备各环境的完整副本。每次只执行目标环境对应的命令。

```powershell
.\bin\pda-open-engine-app.exe -env .\.env.dev
.\bin\pda-open-engine-app.exe -env .\.env.pre
.\bin\pda-open-engine-app.exe -env .\.env.prod
```

文件名只决定读取哪份配置。在文件中填写 `APP_ENV=dev`、`APP_ENV=pre` 或 `APP_ENV=prod` 指定 PDG 调度环境，留空取 `execution.pdg.environments` 的首项。运行环境必须已启用。数据库连接由 `MYSQL_*` 单独指定。部署前仍需配置正式登录与执行模式，见 [PDG 协作发布与联调](PDG协作发布与联调.md)。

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

1. 先等待任务执行完毕，关闭编辑窗口，停止所有写入旧目录的服务。备份配置和完整的 `services.pdg.storage` 目录。已有 MySQL 数据时一同备份业务库。
2. 将 `services.pdg.storage` 指向旧目录。相对路径从配置文件所在目录解析。默认值是 `.pda-data/pdg-demo`。首个启动的 PDG 进程决定导入来源。
3. 先用一个主程序或独立 PDG 进程启动。第一次初始化工作区时，优先读取 `metadata.db` 和同目录已有的 `runs.db`。导入工作区、版本、对象、单据、审批、审计、作业回执、执行记录、调度分钟与基线摘要。若 `runs.db` 有 `run_checks` 表，同时导入归档的完整运行摘要。若原库有 `task_policy` 表，同时导入各版新建任务配置。无历史配置时默认全部启用。
4. 缺少 `metadata.db` 时，从 `projects.json` 读取工作区。案例元数据取自 `seed.json` 或内嵌脱敏样例。没有工作区文件时按案例初始化。新启用的后续环境从空目录开始。
5. 重新登录。在 PDG 核对任务、工作流、版本和运行历史。在 PDS 核对历史上线单。确认后再启用其余服务。

旧文件原地保留。登录会话和编辑租约不跨库复制。发现 `.writing`、未过期租约或活动实例时停止导入。先在原系统核实任务终态与写入状态。导入数据和首次初始化标志共用一个事务，失败后修复原因再启动。

MySQL 已有初始化记录时，不再从目录覆盖工作区。切换案例请另用空业务库。上传的 JAR 仍放在 `jars/`。多个实例要访问同一份程序包。备份和恢复必须包含业务库、配置与对应的文件目录。

## 表与字段

按项目规范使用 `分层_业务域_实体_粒度`。平台业务记录属于源层，归入运营域，使用非分区全量后缀。模板写成 `pda.src_opr_实体_f`。运行时只替换已校验的库名。所有 MySQL 业务 SQL 使用库名限定表名。

字段使用英文小写与下划线。按实体和属性命名，代码用 `_code`，编号用 `_no`，状态用 `_status`，时间用 `_time`。表、字段均有中文注释。状态、类别在注释中列明取值。当前业务表不分区。后续时间分区按约定使用 `travel_date`，格式为 `YYYYMMDD`。

| 表 | 用途 |
| --- | --- |
| `pda.src_opr_pda_schema_version_f` | 版本、脚本名、内容摘要、迁移状态、完成时间 |
| `pda.src_opr_pds_session_f` | 登录令牌摘要、账号、身份来源和过期时间 |
| `pda.src_opr_pds_account_f` | PDS 新增账号。主键为登录方式和账号，平台模式仅保存密码哈希 |
| `pda.src_opr_pds_access_f` | 按登录方式、账号、版本追加授权快照，记录操作人和时间 |
| `pda.src_opr_pds_request_f` | 按登录方式、账号与授权版本保存申请、审批轨迹和到期时间。仅导出单保存受限快照 |
| `pda.src_opr_pds_task_policy_f` | 新建任务配置版本、启用类型和 SQL 引擎、修改人和时间 |
| `pda.src_opr_pdg_origin_f` | 工作区初始案例和写事务的互斥行 |
| `pda.src_opr_pdg_stage_f` | 已初始化的环境 |
| `pda.src_opr_pdg_workspace_f` | 各环境的开发、运维和查询快照 |
| `pda.src_opr_pdg_version_f` | 已提交版本、提交人和内容 |
| `pda.src_opr_pdg_object_f` | 目录、任务和工作流索引 |
| `pda.src_opr_pdg_lease_f` | 编辑租约、占锁账号、时间和客户端 |
| `pda.src_opr_pdg_release_f` | 源与目标环境、单据、审批轨迹和冻结上线包 |
| `pda.src_opr_pdg_audit_f` | 操作账号、环境、对象与动作 |
| `pda.src_opr_pdg_stream_f` | Oceanus 作业回执及绑定版本 |
| `pda.src_opr_pdg_run_f` | 实例进度、心跳、停止请求和日志 |
| `pda.src_opr_pdg_run_check_f` | 上线预检按工作区、执行模式与目标保留移出日志的最近完整运行摘要 |
| `pda.src_opr_pdg_outcome_f` | 已移出完整记录的当日基线结果 |
| `pda.src_opr_pdg_tick_f` | 各调度计划已领取的最近逻辑分钟 |

上线核验合并最近 60 条运行记录与归档摘要。摘要保留版本、状态、任务标识和结束时间，不含脚本、参数或日志。升级前已移出运行记录的实例没有摘要，重新整体运行后再申请上线。

## 后续变更

结构脚本随 Go 二进制发布。启动时在同一连接上获取库级锁，等待上限为 30 秒。启动迁移整体限时两分钟。按以下约定维护 [storage/ddl](../backend/common-open-engine/storage/ddl/)。

- `0000_history.sql` 只负责引导版本表。版本记录从 1 开始。`0001` 到 `0003` 创建业务表。`0004` 为上线单补充源环境与目标环境索引。`0005` 新增 PDS 任务配置表和按操作人读取审计的索引。`0006` 新增完整运行摘要表。`0007` 新增账号与授权版本表，保留原有预置账号。`0008_permission_requests.sql` 新增权限、运维和导出申请表。离线模式在统一会话 `sessions.db` 初始化对应表。启动时自动执行。未登记版本的同名业务表会触发建表错误，避免静默复用未知表结构。
- 已发布的文件名和内容保持不变。新增变更使用下一个连续编号，例如 `0008_release_comment.sql`。使用仓库脚本文件头，更新目录地图并重新编译。多条语句之间单独一行写 `-- +statement`。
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

```powershell
go test -overlay backend/test/overlay.json -count=1 -v -run TestMySQL ./backend/common-open-engine/auth ./backend/common-open-engine/storage ./backend/pdg-open-engine/scheduler
```
