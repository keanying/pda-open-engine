<!--
[INPUT]: 公共 agent 包、环境变量和模型服务。PDT 和 PDQ 提供授权目录。
[OUTPUT]: 说明 Go 框架选择、模型启停、口径问答、对话选源、混合查询、SQL 草稿契约、模块接入和验证方法。
[POS]: 平台 AI 开发指南。模型授权与执行沿用 PDS 和指标服务。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->

# AI 小数与公共 Agent

## 框架选择

PDA 采用 [CloudWeGo Eino](https://github.com/cloudwego/eino) v0.9.24。Go 是服务端语言，GoLand 是开发环境。
用 [Eino 模型适配器](https://pkg.go.dev/github.com/cloudwego/eino-ext/components/model/openai) v0.1.13 对接兼容 Chat Completions 的模型服务。

| Go 方案 | 对 PDA 的适用点 | 取舍 |
| --- | --- | --- |
| Eino | 能将提示构建和模型请求编译成带类型的调用链。可按需使用 [ADK](https://www.cloudwego.io/zh/docs/eino/core_modules/eino_adk/agent_quickstart/) | 采用。各业务模块提供权限检查和草稿编译器。无需另起 Python 服务。 |
| [LangChainGo](https://github.com/tmc/langchaingo) | 适合沿用 LangChain 中模型、链和工具的组织方式 | 仓库没有既有的 LangChain 链。首版只维护一套 Go 调用约定。 |
| [Google ADK Go](https://github.com/google/adk-go) | 适合编排多个 Agent 和工具 | 当前由平台校验查询计划和 SQL 草稿。后续有跨模块任务时再评估。 |

Eino 负责调用流程，推理模型可替换。本机使用 [Qwen2.5-Coder-1.5B-Instruct](https://huggingface.co/Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF) 的 Q4_K_M 文件，用 [llama.cpp](https://github.com/ggml-org/llama.cpp/releases/tag/b13880) 在 CPU 推理。
小模型用于联调。草稿需要人工核对业务口径。

## 怎么使用

- **PDT 标签定义**。选已采集的物理表，打开「SQL 定义 → AI小数」。输入“按城市和日期合计成交金额”。对照两侧 SQL，选择「采用草稿」，核对分组、条件和单位，再预览、登记。
- **PDQ 即席查询**。打开 SQL 文件，将光标放到要修改的语句。选「AI小数 → 查询范围」，选择 `day_trade`。输入“按城市汇总成交金额，按成交总额降序排列”。采用后点「运行」。样本结果为昆明 9007199254740993.17、贵阳 350.01、安顺 42.20。
- **改写已有语句**。主动勾选「附带当前语句」。发送前检查字符串常量和敏感内容。采用前可修改需求或停止生成。采用后可撤销一次。切换编辑对象、手工修改或移动到另一条语句时，面板阻止旧答案写入错误位置。
- **未开通模型**。StarRocks 工作区说明当前状态。常规编辑、试算和查询继续可用。其他执行模式保留 PDQ 原有的订单规则助手。

### 从指标问口径和来源

PDT 和 PDQ 共用[口径与双向血缘](PDT模型与标签联调.md#口径与双向血缘)。在 PDT 点标签名，点「问 AI 小数」。进入 PDQ 时只预填问题。原样发送时，使用所选编码与依赖版本生成汇总方案，无需模型猜测来源。修改问句后按问题选择来源。切换文件或者开始新对话会清空待问指标。

| 问题 | 行为 |
| --- | --- |
| 查看人均净支付 | 按所选编码生成汇总方案，等用户确认。点指标名称看口径与血缘 |
| 它是怎么算的？ | 读取公式、空值规则、来源列和可见引用。点击「查看血缘」逐层查看 |
| 它的数据从哪里来？ | 沿用单项指标，核对完整依赖版本。多项或重名时请指定编码 |
| 按城市看 | 复用指标生成查询方案。点击指标名复核口径。点「运行查询」后才取数 |
| ticket 的下游有哪些？ | 按模型查看直接使用其字段的可见指标 |

问口径时不附带当前语句。服务端先检查环境、功能、模型、字段与指标权限。识别到口径问题后直接返回 `lineage`。这轮不调用推理服务，不查询业务行，不提交 SQL。来源和版本均取自已登记的定义。后续问数仅复用可见的提问和计划，模型不接收血缘图或数据行。

### 用对话选择查询方式

在 PDQ 右侧打开「AI小数」。示例优先取指定模型或当前语句中的授权模型。识别在浏览器本地完成。点选示例只填入问题。可编辑后再发送。输入框固定在底部。按 Enter 发送，按 Shift+Enter 换行。「查询范围」默认自动选择。附带当前语句时进入 SQL 草稿流程。指定模型后可问它的血缘或生成单表草稿。

| 输入示例 | AI 小数给出的方案 | 确认动作 |
| --- | --- | --- |
| 按景区看净支付和买家数 | 用已登记的两个标签，保留净支付公式和买家去重规则 | 核对分组，点「运行查询」 |
| 列出门票售票明细的售票点和金额 | 在授权模型 `ticket` 上生成 `SELECT poi, cents FROM ticket` | 点「采用草稿」，检查 SQL 后运行 |
| 按景区看退款金额和售票记录数 | 用退款金额标签，搭配门票售票明细的 `COUNT(*)` | 核对来源、分组和筛选，点「运行查询」 |
| 改成按城市，再追问只看贵阳 | 沿已确认的景区到城市关系聚合，筛选贵阳 | 核对省份和城市，在结果表内继续钻取 |
| 按城市和月份看实际成交额和月度计划 | 日成交先汇至月，再与月计划对齐 | 若改为按日，提示调整时间粒度 |

模型在已授权清单中选择来源、分组和筛选。PDQ 把选中的指标编码交给原有编译器。明确点名的来源超出授权范围时，停止生成，不用别的模型代替。业务名称有歧义时请补充编码。找不到共同分组时，请调整维度。缺少直接映射时，只有一条适用的已确认层级才会自动上卷。多条路径交给用户在「指标查询」中选择。

每次混查可配一项临时模型聚合。支持求和、平均、最小、最大、计数和去重计数。记录数包含空值行，字段计数排除该列为空的行。各来源先按共同分组聚合，随后按完整键对齐。缺行与零分开显示。临时聚合不进入标签目录。若需发布，先在 PDT 核实口径并登记为标签。

生成方案时不弹权限申请。只有在 SQL 编辑器执行后，才根据服务端返回的缺权对象[原页申请](PDQ即席分析与API联调.md#手写-sql-缺权申请)。

新对话清除上文。收起面板保留当前对话。切换文件或模型范围时隔离上文。无查询文件时也能使用对话。点「新建查询并采用」才创建 SQL 文件，并保留这段对话。

## 环境配置

根配置和[本机模板](../backend/test/starrocks/config.yaml)均在 `agent.dev` 读取变量。空配置关闭模型。其他环境显式新增各自的节点和变量，服务不会跨环境选模型。

```yaml
agent:
  dev:
    base_url: "${PDA_AGENT_BASE_URL:-}"
    model: "${PDA_AGENT_MODEL:-}"
    api_key: "${PDA_AGENT_API_KEY:-}"
```

服务地址填到 `/v1`。适配器追加 `/chat/completions`。
只允许回环地址使用 HTTP。远程服务须用 HTTPS。地址不得含凭据、查询串和片段。禁止重定向。密钥只读后端变量引用。

### Windows 本机推理

先完成 [StarRocks 本机联调](StarRocks本机联调.md)的实例初始化。若已部署模型服务，可直接填入对应的后端变量。

1. 在仓库根目录执行下列命令。首次 `-Download` 从官方地址下载约 1.15 GB 文件。脚本校验两个文件的 SHA256。后续启动省略 `-Download`。
2. 将三项变量写入 `bin/starrocks-local/.env`。同一项只设置一次。再次初始化联调实例会保留这三项。
3. 启动或重启 8089 主服务。先启动模型可以直接验证生成结果。

```powershell
.\backend\test\starrocks\start-agent.ps1 -Download
```

```dotenv
PDA_AGENT_BASE_URL=http://127.0.0.1:18091/v1
PDA_AGENT_MODEL=pda-coder
PDA_AGENT_API_KEY=
```

模型进程只监听 `127.0.0.1:18091`。本机资源、运行日志与 `llama.pid` 在 `bin/starrocks-local/ai/`。不提交到 Git，也不嵌入平台程序。
再次运行脚本会核验进程路径、端口和模型名。若端口被其他进程占用，脚本停止。
停止模型时先核对 PID 对应此目录的 `llama-server.exe`，再停止该进程。停用时清空变量并重启平台。

## 请求和权限

两个入口都使用登录会话和当前环境。GET 返回 `enabled`、`local` 和启用时的 `model`。此处表示已配置。真实可用性取决于模型服务。
POST 每次至多发起一次生成。口径问答直接读授权目录。原样发送 PDT 预填问题时，`selected` 带上 `kind`、`code` 和 `versions`。服务端校验名称、编码与全链版本。只有「采用草稿」会改编辑器内容。

| 路径 | 权限 | 模型可见范围 |
| --- | --- | --- |
| `/api/pdt/metrics/assist` | PDT、查询、开发 | 指定的一张已授权表及可用字段 |
| `/api/pdq/metrics/assist` | PDQ、查询 | 指定模型时生成单表草稿。自动选源使用授权指标、业务维度和模型 |

```json
{"model":"day_trade","question":"按城市和日期合计成交金额","current":""}
```

```json
{"draft":"SELECT city, sold_on, SUM(amount) AS tag_value FROM day_trade GROUP BY city, sold_on"}
```

缺少信息时接口可以返回 `ask`。补全需求后重新发送。下面是一份 PDQ 首问。

```json
{"chat":true,"question":"按景区看退款金额和售票记录数","model":"","current":"","history":[]}
```

- 指标提案返回 `query`、`measures`、`groups`、`columns` 和 `headers`。`groups` 包含当前层级的上级列。`columns` 按输出顺序列出标签与临时列编码。模型 SQL 方案返回 `draft`。未传 `chat` 时保留原草稿协议。
- 点击确认后，前端把 `query`、`measures`、`columns` 和分页参数交给 `POST /api/pdq/metrics/query`。请求带 `X-PDA-Metric-Numbers: text`，金额保留十进制原文。服务端重查授权、标签依赖版本、本体版本和临时列顺序。版本或顺序变化时重新生成提案。
- 追问最多携带最近两次用户提问。先按当前授权复核。若一问提及不可用的模型或指标，服务端丢弃该问和更早的历史。没有可用历史时也不沿用上轮方案。
- 浏览器只在当前对话内复用上一份指标提案的 `query` 和 `measures`。服务端先复核提案，传给模型的上轮选择只有来源与分组编码。模型结合当前问题、历史提问与授权资源的名称和编码选源。模型 SQL 另发送授权表名与字段，仅勾选后附带光标所在的当前语句。
- 模型请求不附带数据行、行规则、查询结果、连接凭据或其他文件。用户填写的需求和 SQL 常量可能含业务信息。远程推理会将提示内容发到配置的地址，请先核准外发范围。

服务端使用现有只读编译器检查表、字段和语句。PDT 额外核对分组顺序和单个聚合。真实的行权限、标签版本与数据类型仍在查询、试算和登记时复核。模型没有执行、授权、写库或发布工具。
审计事件 `assistant.metric` 和 `assistant.query` 记录操作。接口隐藏上游错误原文。

| 现象 | 处理 |
| --- | --- |
| 403 | 检查模块、功能、模型和字段权限。 |
| 422 | 核对输入和语句。需求限 600 字，附带的语句限 4000 字。目录超 8192 字节时选择具体模型。截断、多个语句或校验失败均不写回。 |
| 429 | 每个进程每个环境最多两个并发生成请求。稍后重试。 |
| 503 | 核对模型地址、名称及服务进程。单次请求超时 45 秒，最多生成 512 个 token。 |

## 其他 Go 模块如何复用

业务模块只导入 [common-open-engine/agent](../backend/common-open-engine/agent/AGENTS.md)。
公共 server 启动时调用 `agent.Open`，通过 `Registry.Wrap` 注入模型。调用方使用服务端已核验的环境，不接受客户端传入的模型服务地址。
[指标适配器](../backend/common-open-engine/metrics/assistant.go)展示 SQL 入口。[对话规划](../backend/common-open-engine/metrics/conversation.go)将 `agent.AnalysisTask` 的结构化选择编译为业务查询。

```go
// 调用前先核验当前账号、环境、操作和字段权限。
task := agent.SQLTask(visibleModels, question, selectedSQL, false, checkReadOnly)
answer, err := agent.From(ctx, stage).Suggest(ctx, task)
```

- `visibleModels` 是经过裁剪的 `[]agent.SQLModel`。`checkReadOnly` 使用相同范围编译候选 SQL。第四个参数打开标签约束时，还须校验单表聚合语法。
- 其他草稿类型用 `agent.Task` 填入固定说明、问题、可见元数据、用户选定的原稿和 `Validate` 函数。校验函数只检查草稿。
- 模型不可用、取消、校验失败和过载时，保留原稿。前端用文本或代码高亮组件显示回答。确认操作由所属模块实现。

## 回归

```powershell
go test -overlay=backend/test/overlay.json ./backend/common-open-engine/agent ./backend/common-open-engine/metrics
pnpm --dir web-open-engine run test:starrocks:pdt
pnpm --dir web-open-engine run test:starrocks:pdt:browser --ai
```

浏览器专项要求本机模型名为 `pda-coder`。复查 PDT 草稿、预览、撤销、重新生成，以及 PDQ 多语句定位、查询和撤销。集成步骤见 [PDT 模型与标签联调](PDT模型与标签联调.md)。
