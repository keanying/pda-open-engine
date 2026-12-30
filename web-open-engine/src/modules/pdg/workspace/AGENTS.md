# workspace/
> L2 | Parent: ../AGENTS.md

ProjectFrame.vue 加载共享表单和工作区样式。按环境挂载工作区和打包入口。离开模块停止查询运行状态。
EnvironmentBar.vue 在顶栏展示环境选择。有下一环境且具备打包功能的账号可发起上线。切换前保存草稿并交还锁。
session.js 读取工作区快照。旧服务返回笼统的节点错误时提示自检。重进受控环境时重新读取发布版本。按角色和锁保护提交、撤销与冲突恢复。刷新时忽略迟到的旧版本。导出时保留程序包原文。
leases.js 按窗口领取、续约、确认占锁和释放。令牌只驻留内存。查看被锁文件、失锁或主动释放后须显式占锁。同步完成前保持只读。
cache.js 按账号和环境将开发草稿写入 IndexedDB。标签页各自保存撤销记录。
rebase.js 按对象合并独立修改。同一对象冲突时停止提交并保留草稿。
history.js 记录修改前后的对象和原序号。连续输入合并为一次撤销。
tabs.js 按环境和账号记忆页签。支持按方向批量关闭。运维、任务和字段链接可定位文档。

[PROTOCOL]: Update this header on change, then check AGENTS.md
