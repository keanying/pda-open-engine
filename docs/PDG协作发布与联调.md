<!--
[INPUT]: config.yaml、账号与模块授权、统一会话、MySQL 业务库和 Redis、执行接口和前端工作区。
[OUTPUT]: 说明登录、迁移、自动加锁、按窗口显示锁、确认接管、右键释放、PDG 任务选择、完整运行核验、PDS 审批链路和发布。
[POS]: 本文描述可执行的步骤。云接口选型见同目录调研。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# PDG 协作、上线与执行联调

[文档中心](README.md) · [数据开发](PDG数据开发.md) · [运行手册](PDG与PDQ运行手册.md) · [云 API 调研](腾讯云Oceanus与DLC执行和查询API.md)

## 本机走通一次上线

按 [MySQL 业务库与迁移](MySQL业务库与迁移.md) 连接业务库，再从仓库根目录启动。服务按配置文件所在目录解析相对路径。

```powershell
.\build.ps1
.\bin\pda-open-engine-app.exe -config .\config.yaml
```

打开[数据开发](http://127.0.0.1:8089/#/development)。默认演示账号仅限本机。两个人同时测试时，用不同浏览器配置文件。普通标签页共享同一登录。

| 操作人 | 默认账号 | 在哪里操作 | 可核对的结果 |
| --- | --- | --- | --- |
| 平台管理员 | `admin` | 在 [PDS 新建任务配置](PDS安全中心.md) 中调整开关 | 开发账号新建任务时仅展示已启用的选项，审计中记录差异 |
| 林晓 | `lin` | 在开发环境打开空闲的「门店日报」和「到齐检查」 | 分别自动加锁。目录和页签均隐藏自己的锁。切回页签可直接编辑 |
| 王振宇 | `wang` | 打开同一任务，悬停目录和页签的锁图标 | 只读查看。两处均显示林晓和相同的加锁时间 |
| 王振宇 | `wang` | 点击锁图标并确认接管 | 原窗口转为只读并保留草稿。新持有人同步后可用 Ctrl+S 提交 |
| 王振宇 | `wang` | 右键页签选「释放编辑锁」，或关闭对应页签 | 林晓的窗口保持只读。重新进入空闲任务后自动加锁 |
| 林晓 | `lin` | 切回「门店日报」，清空选区后点「运行」 | 本地模式校验 5 个任务，等待全部通过 |
| 林晓 | `lin` | 点「打包上线」，保留「门店日报」，取消「实时营业额」 | 空白预发环境的 6 个任务均为新增。本次只打包日报的 5 个任务及所在目录 |
| 林晓 | `lin` | 检查依赖与变更，填写说明后提交 | 展开「运行依据」核对实例编号。到「我的上线申请」确认待审批，预发版本不变 |
| 陈辰 | `chen` | 在 [PDS 上线单](http://127.0.0.1:8089/#/releases) 选择预发环境 | 核对代码和配置后通过或驳回。驳回要填写原因 |
| 平台管理员 | `admin` | 在 PDS 选择预发，打开已通过的单据，确认发布 | 一次写入全部变更。核对版本和审批轨迹 |
| 周敏 | `zhou` | 审核开发账号在预发申请的临时运维权限 | 仅处理运维审批，无上线单入口 |
| 只读访客 | `guest` | 从工作台进入数据开发 | 普通角色看到无权限提示和授权联系人 |

陈辰切到预发，整体运行新版本的「门店日报」。成功后，开发人员从预发向生产新建单据。审批和发布都在生产完成。上线单列表只在 PDS 展示。PDA「我的申请」按身份链接到本人或全量上线单。生产发布只替换已审批的代码和配置，不会自动启动云作业。

## 单点登录

所有模块使用同一来源。切换 PDG 环境不改变身份。有账号授权权限的人员在[统一认证](http://127.0.0.1:8089/#/auth)查看登录模式和本人会话。支持退出本人其他会话。右上角退出当前会话。账号切换或会话失效后，旧窗口需重新进入。

| `identity.mode` | 身份校验 | 使用范围 |
| --- | --- | --- |
| `demo` | 从登录页选择预置或管理员新增的本机账号 | 演示。只能监听回环地址，禁止开启真实云执行。勿把演示服务或 Vite 代理暴露到外网 |
| `platform` | 预置账号从 `hash_env` 读取 bcrypt 哈希。PDS 新增账号使用业务库中的哈希 | 正式平台入口。前后端使用同源地址 |
| `gateway` | 网关覆盖 `X-PDA-User` 和 `X-PDA-SSO-Key`。服务校验网关密钥与本地账号白名单 | 预留企业身份。登录和退出交给企业网关。平台未内置企业 OIDC 客户端 |

预置账号和平台管理员在 `identity.users` 中声明。其他账号由管理员在 [PDS 组织管理](PDS安全中心.md#新增账号) 新增。示例如下，环境变量名不包含凭据值。

```yaml
identity:
  mode: platform
  storage: .pda-data/identity
  ttl_minutes: 480
  secure_cookie: true
  users:
    - {id: dev01, name: 开发人, roles: [developer], hash_env: PDA_DEV01_HASH}
    - {id: review01, name: 日常管理员, roles: [admin], hash_env: PDA_REVIEW01_HASH}
    - {id: ops01, name: 值班运维, roles: [ops], hash_env: PDA_OPS01_HASH}
    - {id: read01, name: 访客, roles: [ordinary], hash_env: PDA_READ01_HASH}
    - {id: admin01, name: 平台管理员, roles: [superadmin], hash_env: PDA_ADMIN_HASH}
```

- 在受控环境生成每个预置账号的 bcrypt 哈希，成本取 10 至 16，密码按 UTF-8 最多 72 字节。全部预置账号都要配置，缺失时服务拒绝启动。不要把密码、哈希或密钥写入配置文件和仓库。
- 正式入口使用 HTTPS 反向代理和 `secure_cookie: true`。独立服务共用配置和业务库。平台 Cookie 为 HttpOnly，SameSite 为 Strict。`pda.src_opr_pds_session_f` 只保留令牌摘要、身份来源、账号和到期时间。有效期 5 至 1440 分钟。
- 网关模式用 `identity.gateway_key_env` 指定独立密钥的环境变量名，值至少 32 字节。网关剥离外部传入的同名头，只向后端注入已认证身份。禁止外部绕过网关直连。云执行网关密钥与企业身份密钥分别配置。
- 登录接口用 `GET /api/pdg/session` 恢复，`POST` 传 `id` 和 `password`，`DELETE` 退出。独立入口可替换模块前缀。`GET /session/active` 只列本人会话，`DELETE /session/active/{id}` 退出另一会话。会话接口不返回哈希、存储位置或网关密钥。
- `GET /session/accounts` 受账号授权功能限制。新账号默认普通。业务模块只开放工作台。开发角色还须具备 PDG 和编辑开发功能才可修改工作区。
- 服务端核对[业务模块、功能与数据范围](PDS安全中心.md#账号与访问范围)。超级管理员修改新建任务配置。日常管理员能授予普通业务角色、审批数据与导出、审批或发布上线单。运维审批不能用于上线。
- 临时运维申请只覆盖指定的受控环境。开发账号从基线或运维页面发起，运维或超级管理员审批，有效期 1 日或 7 日。

## 环境和数据目录

```yaml
execution:
  pdg:
    environments: [pre, prod]
    runtime: prod
    mode: preview
    scheduler: true
    timezone: Asia/Shanghai
```

只覆盖相应配置项，保留同级的 `dlc` 和 `oceanus` 等设置。

| 启用顺序 | 编辑端 | 上线路径 |
| --- | --- | --- |
| `[dev, pre, prod]` | 开发 | 开发 → 预发 → 生产 |
| `[pre, prod]` | 预发 | 预发 → 生产 |
| `[dev, prod]` | 开发 | 开发 → 生产 |
| `[dev]` 或 `[pre]` | 当前环境 | 单环境，无下一站 |

首个环境可编辑。生产不能担任编辑端。`runtime` 必须已启用，留空取首个环境。每个进程只在一个环境派发定时任务并允许真实云执行。其他环境仍能查看工作区。`preview` 允许按角色手动校验。生产调度应显式设置 `runtime: prod`，并在目标环境单独设置计划。

- `GET /api/pdg/environments` 返回环境顺序、编辑端、运行端和当前账号。其余 PDG 请求附带 `X-PDA-Environment`。缺省指向首个环境。切换前保存本机草稿，交还编辑锁。环境选择按账号和标签页保存。
- 从已有三环境切换为双环境时，继续用对应环境原有的工作区。停用环境不自动搬迁或清空数据。新启用的环境从空目录开始。先确认预发已有需要的版本，再停用开发环境。
- MySQL 保存工作区、版本、租约、上线审批、操作审计、作业回执、调度与基线记录。Redis 短暂缓存对比摘要。
- `services.pdg.storage` 默认在 `.pda-data/pdg-demo`。上传程序包仍在 `jars/`。首次升级前停止旧服务，备份整个目录。旧版会话与租约不会迁移。
- 首次导入、升级、回滚与本机离线配置见 [MySQL 业务库与迁移](MySQL业务库与迁移.md)。

## 独占编辑和版本冲突

一个任务或工作流同一时刻只有一个有效令牌。开发者进入空闲文件时自动申请编辑锁。当前窗口复用已有锁。同一账号的其他浏览器窗口仍只读。两人同时进入时，只有取得锁并完成同步的窗口可编辑。

- 持锁窗口的目录和页签均隐藏自己的锁。其他窗口显示闭合锁，包括同账号的其他窗口。悬停或聚焦显示「姓名 锁定于 YYYY-MM-DD HH:mm:ss」，使用浏览器本地时间。点击锁图标并确认后接管。持锁人或锁定时间变化时，重新核对后再确认。
- 同步失败时保持只读。持有人右键页签选「释放编辑锁」，先保存本地草稿，再释放该文件的锁。失锁或释放后，轮询不会重新占锁。重新进入时只申请空闲锁。撤销、自检修复和提交只核验已有锁。
- 新建时只领取新文件的锁。提交后保留已打开文件的锁。待删除的文件从目录消失后保留锁至提交。恢复删除草稿后，按提交提示为该文件重新占锁。
- 右键页签可关闭当前、右侧全部、左侧全部或全部。任务类型、引擎和运行模式创建后固定。

- 本机草稿与提交版本分开。Ctrl+S 或「提交」会核对所有变更对象的令牌。更改节点所属工作流时，工作流本身也要有锁。在开发环境，手动运行会检查子工作流、成员任务及上游的编辑锁。修改、转移或删除周期计划时，原目标与新目标都接受此检查。关闭文件或离开页面交还锁。异常断开后，租约最长 90 秒到期。
- 活动窗口约每 4 秒同步锁列表，约每 20 秒续期。新令牌生成后旧令牌立即失效。即使原窗口尚未刷新，服务端也会拒绝旧写入。未提交内容仍在本机，可导出比对。
- 不同对象同时修改时按基线合并。相同对象有不同改动时，停止提交并保留本机草稿。先导出，再读取服务器版本，核对后重新取得锁。
- `GET /workspace/{id}/locks` 只读。`POST` 传 `action`、`ids`、窗口标识 `client` 和令牌映射 `tokens`。动作包括 `acquire`、`renew`、`release` 和 `take`。接手他人编辑锁时，`take` 还需 `expected.owner` 与 `expected.since`。提交工作区时附 `locks` 映射。HTTP 423 表示缺少有效锁或对象不可变，409 表示版本、占锁人或状态已变化。

## 在 PDG 对比与打包

选择源环境，打开「打包上线」。开发对比预发，预发对比生产。只启用两层时，按启用顺序对比。末站没有打包入口。

- 新建时只预选新增和变更任务。当前打开的工作流默认选中。系统递归带入子工作流和上游。请核对任务清单，按需逐项调整。
- 任务可逐个勾选或全选。搜索后，「全选结果」只勾选或取消命中的任务，保留其他选择。清空搜索后可以核对整份清单。「仅选变更」恢复全部新增与变更任务。
- 在「任务」标题右侧搜索工作流名、任务名、标识或表名。输入时同步筛选两栏。Esc 或清空按钮移除筛选。勾选状态独立保留。若缺少关联任务，点「定位缺失任务」按标识查找并逐项勾选。
- 点「环境对比」查看全部已提交对象，或点对象右侧的状态，直接查看该项。左栏显示目标基线，右栏显示源环境。切换「代码」「配置」核对变化。未提交的开发草稿需要先提交。
- 红色「新增」表示目标没有该对象。绿色「内容变更」表示代码或配置不同。「未变更」使用普通文字。目标独有对象沿用原版本，发布不会删除它。
- 「环境差异」包含目录、任务和工作流。「检查依赖与变更」后只统计本次打包范围。预检无变更时不能提交。提交后返回 PDG 工作区。

## 核对来源环境的运行依据

1. 先提交开发修改。清空节点选择，整体运行本次涉及的主工作流。单独发布成员任务或非空子工作流也要核验所属主工作流。未加入工作流的任务单独运行。完整计划已覆盖的上游无需重复运行。
2. 核验使用来源环境、工作区、当前版本及当前执行模式。只认最近一次完整运行。任务集合必须匹配，且每个有效任务都成功。失败、停止、进行中或状态未知都会阻止提交。草稿与选区运行均不能作为完整运行依据，即使选中了全部任务。
3. 空工作流保留结构。运行计划跳过空节点，仍检查有效任务和依赖。只有空结构时，无需运行。子流程新增任务后，先提交再重跑主流程。旧版本的空节点状态不会沿用。
4. 预检与正式提交都会核验。失败返回 HTTP 422，列出待重跑的对象和原因。「运行依据」显示来源版本、运行编号、结束时间、有效任务数与跳过数。提交后凭据随上线包冻结。

`preview` 只校验编排与脚本，不执行用户代码。`dlc` 要求同模式的实际运行成功。云端不支持的任务不能用本地校验替代。切换模式后，或升级前的待处理单缺少凭据，须由提交人撤回并重新预检。历史已完成单保留原记录。

## 在 PDS 处理上线单

开发在安全中心只查「我的上线申请」。审批或发布人进入「上线单」。右上角选择操作环境，按单号、提交人、当前处理人账号或姓名、变更说明和状态筛选。列表包含该环境发起和接收的单据，切换此处不改变 PDG 的开发环境。提交人在源环境撤回，其他人在目标环境审核或发布。

- 列表展示当前处理人。详情的「审批链路」按提交、审批、发布展示环境、实际经办人、时间和意见。驳回或撤回后终止等待。
- 待处理步骤按当前角色列出具备资格的人。候选人有多位时，任意一人可处理。没有独立处理人时提示联系平台管理员。
- 详情展示提交时的变更快照与运行依据。审批人和发布人核对同一份内容。

## 上线单和依赖检查

以下接口相对 `/api/pdg`。操作人由平台会话决定。服务端只接受相邻环境的发布方向。

开发账号调用 `POST /releases/compare`。传 `source`、`target` 和 `revision` 获取摘要。再传摘要中的 `targetRevision`、对象类型 `kind` 和 `id`，读取单项明细。类型取 `flow`、`task` 或 `folder`。源或目标版本过期返回 409，回到选择页刷新对比。此接口不写上线单。

1. `POST /releases/preview` 传 `source`、`target`、`revision`、`targetRevision`、`flows`、`tasks` 与 `exclude`。选择总工作流会递归加入子工作流、成员任务与上游，并补充所在目录。子工作流保留自己的画布、分组和参数。可按名称、标识和表名搜索任务。取消勾选关联任务表示沿用目标已有版本，缺少目标版本时拒绝。
2. 分别检查任务依赖、画布连线和工作流依赖。上游工作流的每个出口连到下游的每个入口。引用不能指向自己或祖先。合并后再查自依赖、环路、重复、缺失节点和运维引用。空工作流允许保留。同一依赖链内，两个工作流不能复用同一任务实例。子工作流继承外层参数，同名取内层值。单独设置的上游工作流保留自己的参数。
3. 预览按对象对比代码和配置。`POST /releases` 带上预检的 `targetRevision` 和 `reason`。服务端再次核对版本、授权、运行结果、占锁和依赖，冻结上线包及 `manifest.verification`。后续编辑不能改变已提交的单据。
4. `GET /releases` 按当前环境展示单据。`GET /releases/{id}` 返回变更清单及历史。单据的 `handlers` 返回当前候选人的 `id` 和 `name`。以下动作均用 `POST /releases/{id}/{action}`，请求体为 `{"comment":"核对意见"}`。

| 动作 | 执行环境 | 角色 | 状态变化 |
| --- | --- | --- | --- |
| `withdraw` | 源 | 提交人 | 待审批或待发布 → 已撤回 |
| `approve` | 目标 | 另一审批人 | 待审批 → 待发布 |
| `reject` | 目标 | 另一审批人 | 待审批 → 已驳回，必须写明原因 |
| `deploy` | 目标 | 独立发布人 | 待发布 → 已发布 |

提交、审批和发布需要三个不同账号。批准与发布时重新校验目标版本、依赖和现有运维配置。目标已变更则撤回重提。发布时在同一个事务中写入目标、版本和单据。未选中的对象、目标环境计划和查询历史不被覆盖。受控环境禁止直接写开发内容，手动运行不接收草稿或局部选区。

本地 JAR 使用上传时的唯一标识。上线单保留引用和 SHA-256 摘要。审批和发布时再次核对文件，丢失或内容不符均阻止上线。目标环境可在任务页下载已发布的程序包。停用源环境后仍要保留其 `jars/` 目录。此流程不上传到云资源库。

## DLC 联调入口

先在仓库根目录运行以下命令。两条命令都走进程内传输层，不读取真实云凭据，不发送网络请求。

```powershell
.\bin\pda-open-engine-app.exe -check-dlc pdg
.\bin\pda-open-engine-app.exe -check-dlc pdq
```

探针固定执行 `SELECT 1 AS pda_probe`，验证 SDK 请求签名头、单次编码、引擎、任务标识、轮询与取数。依次检查 `CreateTasks`、`DescribeTasks` 和 `DescribeTaskResult`。只有一行一列、列名匹配且值为 1 才通过。离线通过仅覆盖请求和响应处理。

真实联调留到配置测试环境后。先按[运行手册](PDG与PDQ运行手册.md#仅在隔离环境联调-dlc)准备隔离库、地域、引擎、执行身份和独立网关密钥。仅为目标模块指定 `-check-dlc pdg -live` 或 `-check-dlc pdq -live` 才会发送真实探针，可能产生费用。命令行探针独立于 HTTP 服务，超时为 60 秒。它不会改写运行模式或启动定时计划。后端实际执行需要另行启用 `mode: dlc`。

## Oceanus 作业

打开已提交的 Flink SQL 或 Flink JAR 任务，点击「Oceanus」。默认 `enabled: false`。可以执行离线校验。校验 SQL 正文与参数或 JAR 地址和入口类。只有绑定运行环境并启用后才核对对应的云配置结构。离线校验不连接腾讯云，也不校验真实表、网络或权限。

作业绑定使用任务 **ID**，从弹窗复制。作业、工作空间和 JAR 资源需事先存在。生产环境中只有发布人能发起云操作。不同环境请使用不同的云作业。

```yaml
# 放在 execution.pdg 下。启用前设置 runtime: prod，替换所有占位符。
oceanus:
  enabled: false
  environment: prod
  region: "<测试地域>"
  workspace_id: "<工作空间 ID>"
  secret_id_env: PDA_PDG_OCEANUS_SECRET_ID
  secret_key_env: PDA_PDG_OCEANUS_SECRET_KEY
  token_env: ""
  jobs:
    dws_pos_realtime:
      job_id: "<已有 SQL 作业 ID>"
      parallelism: 1
      metadata: '{"Metadata":{"ReferenceTables":[],"Variables":[]}}'
    "<JAR 任务 ID>":
      job_id: "<已有 JAR 作业 ID>"
      parallelism: 1
      resource_id: resource-example
      resource_version: 3
```

- 只保留需要的绑定。每个云作业仅绑定一个任务。SQL 的 `metadata` 是未编码的 JSON 字符串，按真实作业替换引用表和变量。JAR 示例在任务中填写 `oceanus://resource-example/3.jar`、入口类与参数。上传到本地的 JAR 不会自动成为云资源。
- 接口为 `GET` 或 `POST /api/pdg/workspace/{id}/streams/{task}`。GET 查看本地回执。POST 传 `revision` 与 `action`。`check` 只执行离线校验。`status` 调用 [DescribeJobs](https://cloud.tencent.com/document/api/849/52008) 核对工作空间、类型、状态和已发布版本。
- `start` 用 [CreateJobConfig](https://cloud.tencent.com/document/api/849/52004) 创建配置版本，再以该版本调用 [RunJobs](https://cloud.tencent.com/document/api/849/52007)。SQL 正文和元数据分别编码。JAR 绑定资源版本。收到启动回执后显示「启动已受理」，查到匹配的运行版本才显示「运行中」。
- `pause`、`stop` 通过 [StopJobs](https://cloud.tencent.com/document/api/849/52006) 下发。`resume` 恢复此前暂停且版本匹配的作业。已提交的任务内容变化后需重新核对。任务停止前不能删除。遇到超时、回执不明或版本不符，先查态并核对请求号，禁止盲目重复提交。
- 常驻任务使用独立入口，不交给离线任务排队。没有自动创建云作业、上传资源、生成保存点或跨版本恢复。上线审批不会替用户执行启动、停止或状态迁移。

## 运行日志和验证

从 GoLand 或 IDEA 启动时，运行配置的工作目录选择仓库根目录。主应用、独立进程和联调入口采用 zerolog。控制台显示可读文本，`logging.directory` 中每个新事件写成一行 JSON。目录相对配置文件解析。升级当天保留已有文本行。服务按本机自然日切换文件，例如 `logs/app-YYYY-MM-DD.log`、`logs/pdg-YYYY-MM-DD.log` 和 `logs/pdq-YYYY-MM-DD.log`。默认省略健康轮询。设置 `logging.health: true` 可记录健康检查。

```powershell
Get-Content -Path ("logs/app-" + (Get-Date -Format "yyyy-MM-dd") + ".log") -Tail 50 -Wait
```

配置 `logging.level` 可选择 `debug`、`info`、`warn`、`error`。默认值 `info` 同时适用于控制台和文件。HTTP 4xx 记为 warn，5xx 或未捕获的业务异常记为 error。

HTTP 日志按响应头 `X-Request-ID` 查找 `request_id`。记录 `service`、`method`、`route`、`account`、`status` 和 `elapsed_ms`。PDG 使用 `run_id`、`node_id` 或 `ticket_id` 追踪实例、节点和上线单。PDQ 使用 `query_id` 跟踪查询。云服务回执使用 `cloud_request_id`。

手动运行与查询受理事件会同时记录请求号和实例或查询标识。按请求号找到标识后，可继续查询异步执行进度。执行失败记为 `error`，结果未决记为 `warn`，成功或主动停止记为 `info`。

```powershell
$path = Join-Path 'logs' ('app-' + (Get-Date -Format 'yyyy-MM-dd') + '.log')
Get-Content -Encoding UTF8 -LiteralPath $path -Tail 1000 |
    Where-Object { $_ -match '^\{' } |
    ConvertFrom-Json |
    Where-Object { $_.message -eq 'HTTP' -and $_.status -ge 400 } |
    Select-Object time, request_id, method, route, status, elapsed_ms
```

访问日志不记录参数、Cookie、正文和 SQL。日志目录和元数据库包含业务标识，需限制读取并自行配置备份与保留期限。

```powershell
go test -count=1 ./...
go vet -overlay backend/test/overlay.json ./...
pnpm --dir web-open-engine test
go test -overlay backend/test/overlay.json -count=1 -run Oceanus ./backend/common-open-engine/execution ./backend/pdg-open-engine/api
```

测试使用临时目录和隔离响应。实云验收仍需在专用测试环境核对权限、资源、输出、停止与费用。
