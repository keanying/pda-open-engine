# release/
> L2 | Parent: ../AGENTS.md

ReleaseCenter.vue 只在 PDG 发起环境对比、预检与打包提交。按首次对比预选任务。展示运行依据和提交后的待审批人。
ReleasePicker.vue 展示子工作流和任务数量。在任务标题栏实时筛选两列。支持全选任务、逐项勾选、按搜索结果全选和恢复变更项。点状态核对单项差异。点「定位缺失任务」按标识查找目标环境缺少的依赖。
packaging.js 按差异预选任务。核对关联依赖与沿用项。最终清单由服务端预检生成。

[PROTOCOL]: Update this header on change, then check AGENTS.md
