# src/router/
> L2 | Parent: ../AGENTS.md

routes.js 将标签计算纳入 PDT 导航。定义模块分组、导航和路由标识。申请与消息的角标由 App 按本人数据计算。顶栏和抽屉沿用 menus.PDA 的模块顺序。新增模块放在 PDS 之前。PDS 的 review 提供本人和分类审批入口。moduleAccess 提供模块授权。releases 提供上线单。taskPolicy 提供全局新建任务配置。PDG 直达数据开发。侧栏另列数据基线和数据运维。旧数据查询地址转到 PDQ。pageUrl 生成带环境的地址。运维定位只保留实例、基线和保障对象。
navigation.js 以模块分组决定链接目标。跨模块新标签页只接收本次操作字段。交接前后复核账号、环境、授权和目标页。

[PROTOCOL]: Update this header on change, then check AGENTS.md
