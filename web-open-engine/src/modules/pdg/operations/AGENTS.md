# operations/
> L2 | Parent: ../AGENTS.md

RunBar.vue 展示有效任务进度和跳过的空节点数。点击打开 TaskLog 日志弹窗。支持停止和定位运行对象。
plan.js 匹配工作流范围、工作区版本与草稿。由节点终态推导进度、状态和实例明细。合并当天基线摘要。
run.js 启动、取消和跟踪服务端实例。保留旧版历史。手动刷新复用轮询。只还原当前工作流与版本匹配的运行标记。基线排除草稿、局部和其他模式。
ScheduleDialog.vue 用 DatePicker 选择运行时间和生效区间。复用离线候选。编辑周期、重试和并发设置。保存前检查开发内容。
schedule.js 筛选周期对象。沿嵌套和上游引用排除有执行内容的实时作业。生成和校验五段 Cron。
BaselineDialog.vue 按名称和表名搜索保障对象。选择每日保障时分、负责人和告警规则。保存到运维版本。
Baselines.vue 受控环境可申请临时运维。展示基线、保障对象图标与告警。按角色启停规则并记录本次告警确认。
baseline.js 校验基线。按服务时区、服务时间和当前模式的完整提交实例判断状态与告警。
Operations.vue 缺少临时运维权限时转到 PDS 申请当前环境。按角色启用调度编辑。显示调度对象图标。编辑周期任务，检索实例并定位任务。展示执行模式、节点日志和停止入口。基线监控复用 Baselines。

[PROTOCOL]: Update this header on change, then check AGENTS.md
