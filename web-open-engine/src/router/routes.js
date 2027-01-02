/**
 * [INPUT]: 平台导航分组、PDG 开发入口与 PDS 上线单、功能授权、本人申请与新建任务配置。
 * [OUTPUT]: routes 和 menus 定义页面与模块顺序。旧数据查询地址转到 PDQ。pageName 分离路由参数，pageUrl 生成环境链接和运维定位。
 * [POS]: 导航、搜索和页面加载共用路由标识。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
// 旧页面标识：PDQ 只保留即席查询、查询历史、导出记录，其他查询页都跳到即席查询；PDD 创建流程页并入 API 目录弹窗
export const aliases={projects:'development',projectQuery:'query',analysis:'query',sql:'query',modelQuery:'query',visual:'query',aggregate:'query',results:'query',plans:'query',reuse:'query',api:'endpoints',source:'endpoints',request:'endpoints',response:'endpoints',nested:'endpoints',debug:'endpoints',release:'endpoints'}
export function pageName(hash = '') {
  const page = hash.startsWith('#/') ? hash.slice(2).split('?')[0] : ''
  return Object.hasOwn(aliases, page) ? aliases[page] : page || 'home'
}
export function pageUrl(page, env, params = {}) {
  const query = new URLSearchParams()
  if (page === 'operations') {
    for (const key of ['run', 'baseline', 'target']) {
      if (params[key]) query.set(key, params[key])
    }
  }
  return '?env=' + encodeURIComponent(env) + '#/' + encodeURIComponent(page) + (query.size ? '?' + query : '')
}
export const routes = [
  {
    "page": "home",
    "title": "工作台",
    "group": "PDA"
  },
  {"page":"development","title":"数据开发","group":"PDG"},
  {"page":"baselines","title":"数据基线","group":"PDG"},
  {"page":"operations","title":"数据运维","group":"PDG"},
  {
    "page": "tags",
    "title": "标签中心",
    "group": "PDT"
  },
  {
    "page": "query",
    "title": "即席查询",
    "group": "PDQ"
  },
  {
    "page": "review",
    "title": "安全中心",
    "group": "PDS"
  },
  {
    "page": "releases",
    "title": "上线单",
    "group": "PDS"
  },
  {
    "page": "catalog",
    "title": "数据资产",
    "group": "PDA"
  },
  {
    "page": "assets",
    "title": "我的资产",
    "group": "PDA"
  },
  {
    "page": "tasks",
    "title": "任务中心",
    "group": "PDA"
  },
  {
    "page": "messages",
    "title": "消息中心",
    "group": "PDA"
  },
  {
    "page": "approvals",
    "title": "审批中心",
    "group": "PDA"
  },
  {
    "page": "overview",
    "title": "平台运营",
    "group": "PDA"
  },
  {
    "page": "domains",
    "title": "数据领域",
    "group": "PDT"
  },
  {
    "page": "sources",
    "title": "数据源管理",
    "group": "PDT"
  },
  {
    "page": "models",
    "title": "模型管理",
    "group": "PDT"
  },
  {
    "page": "definition",
    "title": "标签定义",
    "group": "PDT"
  },
  {
    "page": "calculation",
    "title": "标签计算",
    "group": "PDT"
  },
  {
    "page": "history",
    "title": "查询历史",
    "group": "PDQ"
  },
  {
    "page": "export",
    "title": "导出记录",
    "group": "PDQ"
  },
  {
    "page": "endpoints",
    "title": "API目录",
    "group": "PDD"
  },
  {
    "page": "subscriptions",
    "title": "订阅管理",
    "group": "PDD"
  },
  {
    "page": "governance",
    "title": "服务治理",
    "group": "PDD"
  },
  {
    "page": "monitoring",
    "title": "调用监控",
    "group": "PDD"
  },
  {
    "page": "documentation",
    "title": "接口文档",
    "group": "PDD"
  },
  {
    "page": "auth",
    "title": "统一认证",
    "group": "PDS"
  },
  {
    "page": "users",
    "title": "组织管理",
    "group": "PDS"
  },
  {
    "page": "moduleAccess",
    "title": "模块权限",
    "group": "PDS"
  },
  {
    "page": "roles",
    "title": "功能授权",
    "group": "PDS"
  },
  {
    "page": "taskPolicy",
    "title": "新建任务配置",
    "group": "PDS"
  },
  {
    "page": "levels",
    "title": "数据分级",
    "group": "PDS"
  },
  {
    "page": "modelAccess",
    "title": "模型权限",
    "group": "PDS"
  },
  {
    "page": "fieldAccess",
    "title": "字段权限",
    "group": "PDS"
  },
  {
    "page": "rowAccess",
    "title": "行级权限",
    "group": "PDS"
  },
  {
    "page": "tagAccess",
    "title": "标签权限",
    "group": "PDS"
  },
  {
    "page": "apply",
    "title": "权限申请",
    "group": "PDS"
  },
  {
    "page": "revoke",
    "title": "权限回收",
    "group": "PDS"
  },
  {
    "page": "masking",
    "title": "字段脱敏",
    "group": "PDS"
  },
  {
    "page": "credentials",
    "title": "应用认证",
    "group": "PDS"
  },
  {
    "page": "audit",
    "title": "访问审计",
    "group": "PDS"
  },
  {
    "page": "alerts",
    "title": "安全告警",
    "group": "PDS"
  }
]
export const menus = {
  "PDG": [
    {"label":"数据开发","page":"development","icon":"fa-solid fa-layer-group w-4"},
    {"label":"数据基线","page":"baselines","icon":"fa-solid fa-chart-line w-4"},
    {"label":"数据运维","page":"operations","icon":"fa-solid fa-clock-rotate-left w-4"}
  ],
  "PDA": [
    {
      "section": "平台入口"
    },
    {
      "label": "工作台",
      "icon": "fa-solid fa-gauge-high w-4",
      "page": "home"
    },
    {
      "label": "数据资产",
      "icon": "fa-solid fa-folder-tree w-4",
      "page": "catalog"
    },
    {
      "label": "我的资产",
      "icon": "fa-regular fa-star w-4",
      "page": "assets"
    },
    {
      "label": "任务中心",
      "icon": "fa-solid fa-list-check w-4",
      "page": "tasks"
    },
    {
      "label": "审批中心",
      "icon": "fa-solid fa-stamp w-4",
      "page": "approvals"
    },
    {
      "label": "消息中心",
      "icon": "fa-regular fa-bell w-4",
      "page": "messages"
    },
    {
      "label": "平台运营",
      "icon": "fa-solid fa-chart-simple w-4",
      "page": "overview"
    },
    {
      "section": "业务模块"
    },
    {
      "label": "标签中心",
      "page": "tags",
      "badge": "PDT"
    },
    {
      "label": "即席分析",
      "page": "query",
      "badge": "PDQ"
    },
    {
      "label": "数据服务",
      "page": "endpoints",
      "badge": "PDD"
    },
    {
      "label": "数据开发",
      "page": "development",
      "badge": "PDG"
    },
    {
      "label": "知识服务",
      "badge": "PDK"
    },
    {
      "label": "安全中心",
      "page": "review",
      "badge": "PDS"
    }
  ],
  "PDT": [
    {
      "section": "资产组织"
    },
    {
      "label": "数据领域",
      "icon": "fa-solid fa-sitemap w-4",
      "page": "domains"
    },
    {
      "label": "数据源管理",
      "icon": "fa-solid fa-database w-4",
      "page": "sources"
    },
    {
      "label": "模型管理",
      "icon": "fa-solid fa-table-cells w-4",
      "page": "models"
    },
    {
      "section": "标签"
    },
    {
      "label": "标签目录",
      "icon": "fa-solid fa-tags w-4",
      "page": "tags"
    },
    {
      "label": "标签定义",
      "icon": "fa-solid fa-pen-ruler w-4",
      "page": "definition"
    },
    {
      "label": "标签计算",
      "icon": "fa-solid fa-gears w-4",
      "page": "calculation"
    }
  ],
  "PDQ": [
    {
      "section": "查询"
    },
    {
      "label": "即席查询",
      "icon": "fa-solid fa-terminal w-4",
      "page": "query"
    },
    {
      "label": "查询历史",
      "icon": "fa-solid fa-clock-rotate-left w-4",
      "page": "history"
    },
    {
      "label": "导出记录",
      "icon": "fa-solid fa-file-export w-4",
      "page": "export"
    }
  ],
  "PDD": [
    {
      "section": "服务目录"
    },
    {
      "label": "API 目录",
      "icon": "fa-solid fa-book w-4",
      "page": "endpoints"
    },
    {
      "section": "运行与治理"
    },
    {
      "label": "订阅管理",
      "icon": "fa-solid fa-cubes w-4",
      "page": "subscriptions"
    },
    {
      "label": "服务治理",
      "icon": "fa-solid fa-gauge w-4",
      "page": "governance"
    },
    {
      "label": "调用监控",
      "icon": "fa-solid fa-chart-line w-4",
      "page": "monitoring"
    },
    {
      "label": "接口文档",
      "icon": "fa-regular fa-file-lines w-4",
      "page": "documentation"
    }
  ],
  "PDS": [
    {
      "section": "身份与组织"
    },
    {
      "label": "统一认证",
      "icon": "fa-solid fa-right-to-bracket w-4",
      "page": "auth"
    },
    {
      "label": "组织管理",
      "icon": "fa-solid fa-users w-4",
      "page": "users"
    },
    {
      "label": "功能授权",
      "icon": "fa-solid fa-user-tag w-4",
      "page": "roles"
    },
    {
      "label": "模块权限",
      "icon": "fa-solid fa-table-cells-large w-4",
      "page": "moduleAccess"
    },
    {
      "label": "新建任务配置",
      "icon": "fa-solid fa-sliders w-4",
      "page": "taskPolicy"
    },
    {
      "section": "数据权限"
    },
    {
      "label": "数据分级",
      "icon": "fa-solid fa-layer-group w-4",
      "page": "levels"
    },
    {
      "label": "模型权限",
      "icon": "fa-solid fa-table-cells w-4",
      "page": "modelAccess"
    },
    {
      "label": "字段权限",
      "icon": "fa-solid fa-table-columns w-4",
      "page": "fieldAccess"
    },
    {
      "label": "行级权限",
      "icon": "fa-solid fa-filter w-4",
      "page": "rowAccess"
    },
    {
      "label": "标签权限",
      "icon": "fa-solid fa-tags w-4",
      "page": "tagAccess"
    },
    {
      "section": "授权流程"
    },
    {
      "label": "权限申请",
      "icon": "fa-solid fa-file-signature w-4",
      "page": "apply"
    },
    {
      "label": "权限审核",
      "icon": "fa-solid fa-stamp w-4",
      "page": "review"
    },
    {
      "label": "上线单",
      "icon": "fa-solid fa-list-check w-4",
      "page": "releases"
    },
    {
      "label": "权限回收",
      "icon": "fa-solid fa-rotate-left w-4",
      "page": "revoke"
    },
    {
      "section": "安全防护"
    },
    {
      "label": "字段脱敏",
      "icon": "fa-solid fa-eye-slash w-4",
      "page": "masking"
    },
    {
      "label": "应用认证",
      "icon": "fa-solid fa-cube w-4",
      "page": "credentials"
    },
    {
      "label": "访问审计",
      "icon": "fa-solid fa-magnifying-glass-chart w-4",
      "page": "audit"
    },
    {
      "label": "安全告警",
      "icon": "fa-solid fa-triangle-exclamation w-4",
      "page": "alerts"
    }
  ]
}
