/**
 * [INPUT]: 各业务页的资源名称、字段、操作和只读标记。
 * [OUTPUT]: 提供不含业务记录的列表定义。通用组件只提供已实现的操作。
 * [POS]: 真实记录来自当前环境。资源定义不充当数据库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const resources = {
  domains: {"source":"domains","title":"数据域","columns":["数据域","编码","业务域","负责人","说明","表名匹配","上级"],"seed":[],"actions":[],"readonly":false},
  sources: {"source":"sources","title":"数据源","columns":["数据源","类型","地址","库名","连接","引用数","创建人","创建时间"],"seed":[],"actions":[],"readonly":false},
  models: {"source":"models","title":"模型","columns":["模型","表名","数据源","业务域","数据域","等级","字段数","划分状态","来源状态"],"seed":[],"actions":["确认划分","确认变更","归档","划分域","查询"],"readonly":false},
  definition: {"source":"definition","title":"标签","columns":["标签","编码","类型","模型","等级","口径","状态"],"seed":[],"actions":["分析","创建 API","提交审核","发布","停用"],"readonly":false},
  calculation: {"source":"calculation","title":"计算任务","columns":["任务","方式","周期","状态"],"seed":[],"actions":[],"readonly":false},
  plans: {"source":"plans","title":"查询方案","columns":["方案","模式","范围","负责人"],"seed":[],"actions":["打开","复制","创建 API"],"readonly":false},
  history: {"source":"history","title":"执行记录","columns":["查询","模式","耗时","行数","状态"],"seed":[],"actions":[],"readonly":true},
  endpoints: {"source":"endpoints","title":"API","columns":["接口","路径","方法","版本","状态","负责人"],"seed":[],"actions":["配置","调试","文档","发布","下线"],"readonly":false},
  subscriptions: {"source":"subscriptions","title":"应用","columns":["应用","接口","负责人","每日额度","状态"],"seed":[],"actions":["订阅"],"readonly":false},
  governance: {"source":"governance","title":"策略","columns":["策略","类型","作用范围","规则","状态"],"seed":[],"actions":["启用","停用"],"readonly":false},
  monitoring: {"source":"monitoring","title":"调用记录","columns":["请求编号","应用","响应码","耗时"],"seed":[],"actions":[],"readonly":true},
  users: {"source":"users","title":"成员","columns":["成员","工号","组织","角色","状态"],"seed":[],"actions":["授权","启用","停用"],"readonly":false},
  roles: {"source":"roles","title":"角色","columns":["角色","范围","功能权限"],"seed":[],"actions":["授权"],"readonly":false},
  levels: {"source":"levels","localOnly":true,"title":"资产分级","columns":["资产","等级","依据","负责人"],"seed":[],"actions":[],"readonly":false},
  modelAccess: {"source":"modelAccess","localOnly":true,"title":"模型授权","columns":["授权对象","模型","操作范围","期限","状态"],"seed":[],"actions":["撤销","续期"],"readonly":false},
  fieldAccess: {"source":"fieldAccess","localOnly":true,"title":"字段权限","columns":["字段","等级","展示方式","可用操作"],"seed":[],"actions":[],"readonly":false},
  rowAccess: {"source":"rowAccess","localOnly":true,"title":"行级规则","columns":["规则","模型","组织","条件","状态"],"seed":[],"actions":["启用","停用"],"readonly":false},
  tagAccess: {"source":"tagAccess","localOnly":true,"title":"标签授权","columns":["标签","等级","授权对象","可用操作"],"seed":[],"actions":["撤销"],"readonly":false},
  masking: {"source":"masking","localOnly":true,"title":"脱敏策略","columns":["字段","等级","策略","示例值"],"seed":[],"actions":[],"readonly":false},
  credentials: {"source":"credentials","localOnly":true,"title":"应用凭证","columns":["凭证编号","应用","期限","状态"],"seed":[],"actions":[],"readonly":false},
  audit: {"source":"audit","title":"访问日志","columns":["请求编号","用户","操作类型","资源","结果"],"seed":[],"actions":[],"readonly":true},
  alerts: {"source":"alerts","localOnly":true,"title":"安全告警","columns":["告警","用户","等级","状态"],"seed":[],"actions":["标记误报","关闭告警"],"readonly":true},
  auth: {"source":"auth","title":"在线会话","columns":["用户","登录方式","设备","状态"],"seed":[],"actions":["结束会话"],"readonly":true},
  messages: {"source":"messages","title":"消息","columns":["消息","分类","状态"],"seed":[],"actions":["标为已读"],"readonly":false},
  tasks: {"source":"tasks","title":"任务","columns":["任务","来源","类型","状态"],"seed":[],"actions":[],"readonly":true},
  api: {"source":"api","title":"参数","columns":["参数名","位置","类型","必填","校验","映射"],"seed":[],"actions":[],"readonly":false},
  response: {"source":"response","title":"返回字段","columns":["别名","来源","类型","展示方式"],"seed":[],"actions":[],"readonly":false},
  request: {"source":"request","title":"请求头","columns":["名称","类型","默认值","必填"],"seed":[],"actions":[],"readonly":false},
  nested: {"source":"nested","title":"复杂参数","columns":["字段","类型","必填","校验"],"seed":[],"actions":[],"readonly":false},
  business: {"source":"business","title":"业务域","columns":["业务域","编码","负责人","说明"],"seed":[],"actions":[],"readonly":false}
}
