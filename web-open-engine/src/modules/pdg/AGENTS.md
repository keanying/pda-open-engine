# pdg/
> L2 | Parent: ../AGENTS.md

workspace/ 加载工作区。同步共享画布与新增成员。维护任务锁、上线锁、草稿、历史、标签页和打包入口。环境切换由全站顶栏负责。
development/ 组织开发目录、标签页、新建入口与可撤销的自检修复。
tasks/ 编辑脚本、参数与 JAR。展示血缘并控制实时任务。
workflow/ 绘制与编辑任务和子工作流。按范围自检引用与连线。按运行快照展示进度和空节点。
release/ 对比相邻环境，选择对象与关联配置，预检依赖并提交上线申请。上线单由 PDS 展示。
query/ 编辑查询文件，复用服务端只读查询。
operations/ 展示当前环境的调度状态、运行进度、基线来源与监控记录。弹窗按实例依赖图或列表读取节点日志。
shared/ 提供模块内的弹窗、分栏、通知与样式。

工作区通过 api/pdg.js 访问后端。store/pdgEnvironment.js 保存环境与当前文件。

[PROTOCOL]: Update this header on change, then check AGENTS.md
