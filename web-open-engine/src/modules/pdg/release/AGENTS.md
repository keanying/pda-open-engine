# release/
> L2 | Parent: ../AGENTS.md

ReleaseCenter.vue 只在 PDG 发起环境对比、预检与打包提交。预告上线锁。预览期间复核选中项，刷新对比时排除锁定项。提交后立刻更新目录和页签。展示运行依据和提交后的待审批人。按权限提示在「我的申请」或团队「上线单」查看。
ReleasePicker.vue 展示子工作流和任务数量。在任务标题栏实时筛选两列。标记上线锁定项。支持全选可用任务、逐项勾选、按搜索结果全选和恢复变更项。点状态核对单项差异。点「定位缺失任务」按标识查找目标环境缺少的依赖。
packaging.js 按差异预选未锁定任务。核对关联依赖与沿用项。最终清单由服务端预检生成。

[PROTOCOL]: Update this header on change, then check AGENTS.md
