<!--
[INPUT]: 公共 agent 包、环境变量和模型服务。PDT 和 PDQ 提供授权目录。
[OUTPUT]: 说明 Go 框架选择、模型启停、SQL 草稿契约、模块接入和验证方法。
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
| [Google ADK Go](https://github.com/google/adk-go) | 适合编排多个 Agent 和工具 | 当前每次请求只生成一份草稿。后续有跨模块任务时再评估。 |

Eino 负责调用流程，推理模型可替换。本机使用 [Qwen2.5-Coder-1.5B-Instruct](https://huggingface.co/Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF) 的 Q4_K_M 文件，用 [llama.cpp](https://github.com/ggml-org/llama.cpp/releases/tag/b13880) 在 CPU 推理。
小模型用于联调。草稿需要人工核对业务口径。

## 怎么使用

- **PDT 标签定义**。选已采集的物理表，打开「SQL 定义 → AI小数」。输入“按城市和日期合计成交金额”。对照两侧 SQL，选择「采用草稿」，核对分组、条件和单位，再预览、登记。
- **PDQ 即席查询**。打开 SQL 文件，将光标放到要修改的语句。选「AI小数」，选择 `day_trade`。输入“按城市汇总成交金额，按成交总额降序排列”。采用后点「运行」。样本结果为昆明 9007199254740993.17、贵阳 350.01、安顺 42.20。
- **改写已有语句**。主动勾选「附带当前语句」。发送前检查字符串常量和敏感内容。采用前可修改需求或停止生成。采用后可撤销一次。切换编辑对象、手工修改或移动到另一条语句时，面板阻止旧答案写入错误位置。
- **未开通模型**。StarRocks 工作区说明当前状态。常规编辑、试算和查询继续可用。其他执行模式保留 PDQ 原有的订单规则助手。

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
POST 每次只发起一次生成。只有「采用草稿」会改编辑器内容。

| 路径 | 权限 | 模型可见范围 |
| --- | --- | --- |
| `/api/pdt/metrics/assist` | PDT、查询、开发 | 指定的一张已授权表及可用字段 |
| `/api/pdq/metrics/assist` | PDQ、查询 | 选中的模型。未指定时使用已授权目录 |

```json
{"model":"day_trade","question":"按城市和日期合计成交金额","current":""}
```

```json
{"draft":"SELECT city, sold_on, SUM(amount) AS tag_value FROM day_trade GROUP BY city, sold_on"}
```

缺少信息时，模型可以返回一个 `ask` 追问。补全需求后重新生成。
每个任务独立构造提示，不自动附带历史对话。请求包括需求、许可范围内的表编码、名称、字段，及用户选定的当前语句。平台不附带数据行、行规则、查询结果、连接凭据或其他文件。
远程推理会将上述内容发到配置的地址。请先核准外发范围。用户填写的需求和 SQL 常量可能含业务信息。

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
[指标适配器](../backend/common-open-engine/metrics/assistant.go)展示完整的 SQL 入口。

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
