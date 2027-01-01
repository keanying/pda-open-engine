# test/
> L2 | Parent: ../AGENTS.md

使用 Node 内置测试框架。执行 `pnpm test` 运行单元用例。`pnpm test:metrics` 单独构建并运行浏览器场景。
`pnpm test:starrocks:pdq`、`pnpm test:starrocks:pdq:browser`、`pnpm test:starrocks`、`pnpm test:starrocks:endpoints`、`pnpm test:starrocks:endpoints:browser` 和 `pnpm test:starrocks:browser` 只在独立联调实例运行。先读 ../../docs/StarRocks本机联调.md。

- emptyStart.test.js 验证空库不回填数据。仅显式创建文件。授权目录无业务行，切换后清空。
- fixtures.js 为测试显式装载字段、标签、服务和授权场景。生产入口不引用。
- mock.test.js 验证资产、查询、审批、标签计算和各模型的下游依赖。用内存存储隔离用户数据。
- pdaHome.test.js 渲染基础和完整工作台。验证首页无模块卡片，最近工作和待办紧接页头。区分收藏读取中、失败和空结果。
- endpoints.test.js 核对正式请求与会话隔离、精确响应、跨页目录和 cURL 脱敏。
- apiService.test.js 验证本机密钥、请求头、嵌套参数、关联和兼容性。核对大额数字原文、SQL 输出裁剪与调试示例。参数识别跳过注释和字符串。预览按行保留跨行注释两侧的筛选。
- calendar.test.js 检查闰日、月末、分钟和秒精度。核对 PDG 固定时间预览。
- health.test.js 检查服务清单、异常状态和请求失败提示。验证工作区重试恢复。
- floating.test.js 模拟视口和浮层尺寸。验证菜单与提示的翻转、边界、箭头对齐和高度恢复。
- sqlEditor.test.js 验证按授权模块加载词表、排版、补全和着色。检查 SQL 函数与运算符、SQL 与 JSON 引号原文、光标、注释、TSV 转义和异步复制反馈。
- editorHeader.test.js 验证文件头的键盘导航、折叠、粘贴、删除和撤销。覆盖无文件头的旧代码。
- sqlFile.test.js 注入测试行和旧查询。验证自动带入、手填字段、折叠行号与原文还原、保存、更名、历史另开和正文隔离。
- queryAssistant.test.js 校验语句定位、连续追问、纠错和生成 SQL 的样例结果。
- editorSave.test.js 从空目录创建查询。验证连续编辑、快捷键、离开、保存失败和窗口冲突。核对查询批次、转入 SQL 和接口修订的草稿隔离。检查旧窗口写入与清理。
- queryExecution.test.js 验证 StarRocks 目录、执行模式、提交次数、原快照翻页、历史归属、切换、取消与过期。
- globalEnvironment.test.js 验证新库不回退旧缓存。核对多模块环境头、偏好恢复、异常切换、缓存隔离与个人集合连续写入和冲突恢复。
- pdgEnvironment.test.js 核对切换前保存、账号环境偏好、对比请求和 PDS 操作环境隔离。
- pdgLocks.test.js 模拟任务编辑锁和上线锁快照。验证提单回执清理令牌与轮询解锁。区分上线锁短提示和受阻原因。核对本窗口隐藏锁、同账号跨窗口显示锁、只读角色、空闲自动加锁、锁定时间格式、持锁复用、批量校验不取锁、并发只读、确认抢锁与同步失败回退。
- pdgDraftSubmit.test.js 模拟共享画布的并发添加、冲突重放、任务补锁、上线锁和草稿隔离。核对版本通知、后台草稿批量补锁、主动释放、恢复删除、并发抢锁、失败重试、过期文件排除和无差异免写入。
- pdsRoles.test.js 核对八类角色的查询转 API 权限。加载测试元数据后核对个人菜单与团队单据入口、八类角色的模块及功能分项、全路由、授权上限、本人发布与全量发布隔离、上线与运维隔离、通知、告警、导出和调试密钥。
- pdsAccess.test.js 核对 PDA 多来源检索、同名资产收藏、分环境授权、建号、模块入口、模型与行列范围、标签、授权草稿、账号隔离、角色目录、资产操作范围、权限回收和明文导出有效期。
- taskPolicy.test.js 核对任务开关、变更清单、Flink 固定实时、账号和审计请求。
- pdsReleases.test.js 核对本人上线申请按来源环境合并、类型与状态联动、上线单处理人、审批链路、筛选、禁止自审、开发本人发布、审批管理员发布、授权回收、旧单补验、受阻原因、驳回终止且不可再撤回。
- pdgCollaboration.test.js 核对账号隔离、共享画布合并、删除成员与旧连线清理、云端优先、撤销重做清理、变更预选、跳过上线锁、逐项勾选和按搜索结果全选、上游选择、逐行差异、配置顺序和状态标记。验证配置变更预选、关联对象搜索和调度、基线计数。
- pdgInspection.test.js 验证自检定位、草稿修复与撤销、空模板识别、子工作流新增成员、成员全部跳过与统计。
- pdgNested.test.js 验证子工作流引用、连线、刷新范围、成员执行结果、调度、调度依赖和打包。核对单击选中、组合键拖动、平移保留选区、只读行为、展开标题居中、透明底和收起按钮留白。检查长标题对分组边界与连线的影响。检查附件原始收展 SVG 的引用与静态资源边界。
- pdg.test.js 核对顶栏和抽屉的 PDS 末位规则。检验改名、移动、同名冲突和五层限制。核对工作流和各引擎任务的 SVG 标识。覆盖空工作流。用内嵌样例验证自动排布、分组、连线、运行选区、运行中卡片和局部进度。验证服务端日志、日期解析、调度、查询和撤销。另测入口、基线告警和列表裁剪、各类脚本文件头和多行选区。检查运行人展示、依赖图、子工作流归属、旧实例和同名任务的日志隔离。
releaseConfiguration.test.js 验证调度字段、变量对齐、敏感值、未知配置和同名基线来源。

metric.test.js 对照 SQL 和可视化定义，覆盖多维预览、重算、过滤、分页与歧义关联。
metricPlan.test.js 验证来源粒度、精确金额、分组、版本、依赖、筛选、授权范围、任务回填和批次提示。
hierarchy.test.js 验证归属检查与排布、共同粒度、路径去重、批次选择和发布范围。核对多值筛选和字节边界。
metricBrowser.js 为指标与页面交互用例创建隔离实例和浏览器。准备授权及订阅，退出后清理。
metricScenarios.js 用真实页面核对连线、钻取、改版和授权。对照表格、原文与大额数字。验证换批、恢复与多分组搜索。
metricGuide.js 读取手册中的 JSON 和 GET 参数。将四种读取方式的九行结果与独立 SQL 对照。返回换批验证的初始值。
metricSeed.js 为 SQLite 和 StarRocks 登记相同的景区、退款、目标和概念映射。
modelQuery.test.js 核对模型投影、组合筛选、排序、精度和转 API 来源。
starrocksClient.js 等待指定任务的整分钟调度。核对模型版本。读取 PDQ 快照。使用专用开发者与受限账号。共享独立 SQL 对账入口与首次密钥签发。通过正式接口确认口径并订阅，分离应用调用和开发会话。
endpointBrowser.js 在联调页面实测普通 API 的三种来源。核对请求不带会话、金额精度、线上文档、调用追踪号和窄屏布局。
endpointScenarios.js 在 8089 对账普通 API 的草稿、发布、订阅、鉴权、换版、日月组合与真实调用。
pdtAssets.test.js 核对空业务域保留、嵌套文件夹汇总与跨业务域同名隔离。验证分享标识、授权边界、标签来源、列变化、任务状态和 SQL 口径互转。PDQ 文件树仅标记显式分享的文件。
pdtFixture.js 定义跨粒度标签的固定口径和独立 SQL 对账。
pdtReader.js 用专用分析师核对单标签授权、城市行限制和权限回收。
pdtScenarios.js 核对列版本、权限与跨月公式。等待真实定时计算后对账 PDQ 与正式 API。
pdtBrowser.js 核对 PDT 和 PDQ 在原目录的分享标识与行操作。验证刷新表结构、SQL 与可视化切换及窄窗口。采集模型、试算并核对日成交。仅连接本机 pda-coder 时验证 AI 草稿和撤销。--ai 复验 PDQ 多语句编辑、查询、撤销和重新加载。
roleScenarios.js 逐个登录八类角色。验证 PDA 全局搜索重置筛选、仅显示授权模型。PDQ 重连后保留预选且不执行。核对 PDT 预览、AI、创建 API、PDQ 与 PDG 的行列范围及审批边界。仅显式 --setup 建立受限账号。
analysisBrowser.js 点击 SQL、模型、指标查询与转 API。核对固定省份、月份、上卷和窗口宽度。保留城市指标示例。
analysisScenarios.js 对比 PDQ 快照、独立 SQL、普通 API 调试、指标调用与受限用户结果。
starrocksScenarios.js 对账实时、预计算和两个定时任务。核对授权与异常隔离。复原退款、成交和编码三行。
starrocksBrowser.js 按任务编码打开行详情。按接口名称定位分页后的记录。点击本体与画布，核对定时 GET 同批次下钻和实时 POST 筛选。比对表格与响应原文。支持可见窗口与无头截图。
workbenchScenarios.js 在临时库检查标签、分步发布、SQL 注释、返回列、接口调试、文档下载与订阅。验证目录定位、窄屏布局及取消转发布。
[PROTOCOL]: Update this header on change, then check AGENTS.md
