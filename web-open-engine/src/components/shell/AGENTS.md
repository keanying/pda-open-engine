# src/components/shell/
> L2 | Parent: ../AGENTS.md

Platform.vue 登录标题仅保留图标与平台名称。会话探测和登录均使用地址指定的环境。先恢复当前环境、账号授权和个人记录，再挂载 App.vue。切页、聚焦或临时权限到期时复核授权版本和范围。等待补权的 PDQ 原页仅接收增量授权。
EnvironmentSwitch.vue 在全局搜索旁切换环境。预检目标登录，保存原环境草稿后重新载入当前路由。
ModuleIcon.vue 为顶栏和抽屉映射模块图标。PDA 和业务模块共用本地图标字体族。PDK 沿用 Font Awesome。
ModuleSwitch.vue 用 ModuleIcon 展示已启用模块。选中项显示图标和代码。v-tip 在悬停和键盘聚焦时显示模块名。
Actions.vue 共用草稿和记录弹窗。旧查询与调试入口跳转到对应业务页面。
Status.vue 通过 store/health.js 检查服务。顶栏心跳反映异常。悬停或聚焦时显示模块详情与刷新入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
