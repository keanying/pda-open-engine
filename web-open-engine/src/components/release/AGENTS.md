# src/components/release/
> L2 | Parent: ../AGENTS.md

RunVerification.vue 按来源时区展示完整运行依据。标出原包补验。区分空节点、本地校验和云端执行。
time.js 用来源时区格式化执行与审批时间。兼容未记录时区的旧单。
ReleaseDiff.vue 按类型筛选对象，标注基线来源、绑定对象与运维版本。环境对比按需读明细，预检与审批读取冻结清单。复用 ConfigDiff。
ChangeLabel.vue 用文字和颜色区分新增、内容变更、未变更和沿用目标版本。
difference.js 统一搜索、稳定字段序列化和代码逐行对比。按类型汇总调度与基线。
configuration.js 用字段规则格式化调度、基线负责人账号与变量。按名称对齐参数，屏蔽敏感值。未知配置按路径展开。
ConfigDiff.vue 按组展示目标值和变更值。支持仅看变更、折叠和分段展示。窄屏将字段名独占一行。

[PROTOCOL]: Update this header on change, then check AGENTS.md
