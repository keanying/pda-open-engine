# test/
> L2 | Parent: ../AGENTS.md

使用 Node 内置测试框架。执行 `pnpm test` 运行全部用例。

- mock.test.js 验证资产、查询、审批、标签计算和各模型的下游依赖。用内存存储隔离用户数据。
- apiService.test.js 验证 xpftkey 请求头、GET 和 POST 示例、关联与参数树。核对调试、文档和旧规格兼容性。
- calendar.test.js 检查闰日、月末、分钟和秒精度。核对 PDG 固定时间预览。
- health.test.js 检查服务清单、异常状态和请求失败提示。验证工作区重试恢复。
- floating.test.js 模拟视口和浮层尺寸。验证菜单与提示的翻转、边界、箭头对齐和高度恢复。
- sqlEditor.test.js 验证后端词表驱动的补全和着色。检查 SQL 函数与运算符、SQL 与 JSON 引号原文、光标、注释、TSV 转义和异步复制反馈。
- editorHeader.test.js 验证文件头的键盘导航、折叠、粘贴、删除和撤销。覆盖无文件头的旧代码。
- sqlFile.test.js 验证自动带入、手填字段、折叠行号与原文还原、保存、更名、历史另开和正文隔离。
- queryAssistant.test.js 校验语句定位、连续追问、纠错和生成 SQL 的样例结果。
- editorSave.test.js 验证连续编辑、快捷键、离开、保存失败、窗口冲突和本地草稿隔离。
- queryExecution.test.js 验证执行模式、提交次数、原快照翻页、历史归属、切换、取消与过期。
- pdgEnvironment.test.js 核对切换前保存、账号环境偏好、对比请求和 PDS 操作环境隔离。
- pdgLocks.test.js 模拟编辑锁快照。核对本窗口隐藏锁、同账号跨窗口显示锁、只读角色、空闲自动加锁、锁定时间格式、持锁复用、批量校验不取锁、并发只读、确认抢锁与同步失败回退。
- pdgDraftSubmit.test.js 模拟工作区提交。核对后台草稿批量补锁、主动释放、恢复删除、并发抢锁、失败重试和版本合并。
- pdsRoles.test.js 核对八类角色的全路由、授权上限、上线与运维隔离、通知、告警、导出和调试密钥。
- pdsAccess.test.js 核对建号、模块入口、模型与行列范围、标签、授权草稿、账号隔离、角色目录、资产操作范围、权限回收和明文导出有效期。
- taskPolicy.test.js 核对任务开关、变更清单、Flink 固定实时、账号和审计请求。
- pdsReleases.test.js 核对上线单处理人、审批链路、筛选、身份分离与结束状态。
- pdgCollaboration.test.js 核对账号隔离、独立修改合并、版本冲突、变更预选、逐项勾选和按搜索结果全选、上游选择、逐行差异、配置顺序和状态标记。
- pdgInspection.test.js 验证自检定位、草稿修复与撤销、空模板识别、子工作流新增成员、成员全部跳过与统计。
- pdgNested.test.js 验证子工作流引用、连线、刷新范围、成员执行结果、调度、调度依赖和打包。核对单击选中、组合键拖动、平移保留选区、只读行为、展开标题居中、透明底和收起按钮留白。检查长标题对分组边界与连线的影响。检查附件原始收展 SVG 的引用与静态资源边界。
- pdg.test.js 核对顶栏和抽屉的 PDS 末位规则。检验改名、移动、同名冲突和五层限制。核对工作流和七类任务的 SVG 标识。覆盖空工作流。用内嵌样例验证自动排布、分组、连线、运行选区、运行中卡片和局部进度。验证服务端日志、时间参数、调度、查询和撤销。另测入口、基线告警和列表裁剪、各类脚本文件头和多行选区。

[PROTOCOL]: Update this header on change, then check AGENTS.md
