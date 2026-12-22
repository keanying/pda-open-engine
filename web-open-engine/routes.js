/**
 * [INPUT]: 设计稿目录和导航分组。
 * [OUTPUT]: routes 和 menus 定义可达页面。
 * [POS]: 导航、搜索和页面加载共用路由标识。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const routes = [
  {
    "page": "home",
    "title": "工作台",
    "group": "PDA"
  },
  {
    "page": "tags",
    "title": "标签中心",
    "group": "PDT"
  },
  {
    "page": "analysis",
    "title": "即席分析",
    "group": "PDQ"
  },
  {
    "page": "api",
    "title": "数据服务",
    "group": "PDD"
  },
  {
    "page": "review",
    "title": "安全中心",
    "group": "PDS"
  },
  {
    "page": "search",
    "title": "统一搜索",
    "group": "PDA"
  },
  {
    "page": "catalog",
    "title": "数据资产目录",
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
    "title": "业务域与数据域",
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
    "page": "preview",
    "title": "标签预览",
    "group": "PDT"
  },
  {
    "page": "lineage",
    "title": "资产血缘",
    "group": "PDT"
  },
  {
    "page": "lifecycle",
    "title": "生命周期",
    "group": "PDT"
  },
  {
    "page": "sql",
    "title": "SQL工作台",
    "group": "PDQ"
  },
  {
    "page": "modelQuery",
    "title": "模型查询",
    "group": "PDQ"
  },
  {
    "page": "visual",
    "title": "可视化查询",
    "group": "PDQ"
  },
  {
    "page": "aggregate",
    "title": "聚合分析",
    "group": "PDQ"
  },
  {
    "page": "results",
    "title": "结果分析",
    "group": "PDQ"
  },
  {
    "page": "plans",
    "title": "查询方案",
    "group": "PDQ"
  },
  {
    "page": "history",
    "title": "历史与任务",
    "group": "PDQ"
  },
  {
    "page": "export",
    "title": "数据导出",
    "group": "PDQ"
  },
  {
    "page": "reuse",
    "title": "成果复用",
    "group": "PDQ"
  },
  {
    "page": "endpoints",
    "title": "API目录",
    "group": "PDD"
  },
  {
    "page": "request",
    "title": "请求配置",
    "group": "PDD"
  },
  {
    "page": "nested",
    "title": "复杂参数",
    "group": "PDD"
  },
  {
    "page": "response",
    "title": "返回配置",
    "group": "PDD"
  },
  {
    "page": "release",
    "title": "发布与版本",
    "group": "PDD"
  },
  {
    "page": "subscriptions",
    "title": "应用与订阅",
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
    "page": "debug",
    "title": "接口调试",
    "group": "PDD"
  },
  {
    "page": "auth",
    "title": "统一认证",
    "group": "PDS"
  },
  {
    "page": "users",
    "title": "组织与用户",
    "group": "PDS"
  },
  {
    "page": "roles",
    "title": "角色与功能权限",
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
  },
  {
    "page": "quality",
    "title": "质量管理",
    "group": "PDT"
  }
]
export const menus = {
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
      "label": "统一搜索",
      "icon": "fa-solid fa-magnifying-glass w-4",
      "page": "search"
    },
    {
      "label": "数据资产目录",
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
      "page": "tasks",
      "badge": "3"
    },
    {
      "label": "审批中心",
      "icon": "fa-solid fa-stamp w-4",
      "page": "approvals",
      "badge": "4"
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
      "page": "analysis",
      "badge": "PDQ"
    },
    {
      "label": "数据服务",
      "page": "endpoints",
      "badge": "PDD"
    },
    {
      "label": "安全中心",
      "page": "review",
      "badge": "PDS"
    },
    {
      "label": "知识服务",
      "badge": "PDK"
    }
  ],
  "PDT": [
    {
      "section": "资产组织"
    },
    {
      "label": "业务域与数据域",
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
      "section": "标签（指标）"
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
    },
    {
      "label": "标签预览",
      "icon": "fa-solid fa-eye w-4",
      "page": "preview"
    },
    {
      "section": "治理"
    },
    {
      "label": "资产血缘",
      "icon": "fa-solid fa-diagram-project w-4",
      "page": "lineage"
    },
    {
      "label": "质量管理",
      "icon": "fa-solid fa-shield-heart w-4",
      "page": "quality"
    },
    {
      "label": "生命周期",
      "icon": "fa-solid fa-arrows-spin w-4",
      "page": "lifecycle"
    }
  ],
  "PDQ": [
    {
      "section": "查询"
    },
    {
      "label": "SQL 工作台",
      "icon": "fa-solid fa-terminal w-4",
      "page": "sql"
    },
    {
      "label": "模型查询",
      "icon": "fa-solid fa-table-cells w-4",
      "page": "modelQuery"
    },
    {
      "label": "标签查询",
      "icon": "fa-solid fa-tags w-4",
      "page": "analysis"
    },
    {
      "label": "可视化查询",
      "icon": "fa-solid fa-object-group w-4",
      "page": "visual"
    },
    {
      "section": "分析"
    },
    {
      "label": "聚合分析",
      "icon": "fa-solid fa-layer-group w-4",
      "page": "aggregate"
    },
    {
      "label": "结果分析",
      "icon": "fa-solid fa-chart-column w-4",
      "page": "results"
    },
    {
      "section": "管理"
    },
    {
      "label": "查询方案",
      "icon": "fa-regular fa-bookmark w-4",
      "page": "plans"
    },
    {
      "label": "历史与任务",
      "icon": "fa-solid fa-clock-rotate-left w-4",
      "page": "history"
    },
    {
      "label": "数据导出",
      "icon": "fa-solid fa-file-export w-4",
      "page": "export"
    },
    {
      "label": "成果复用",
      "icon": "fa-solid fa-recycle w-4",
      "page": "reuse"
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
      "section": "创建 API"
    },
    {
      "label": "请求配置",
      "icon": "fa-solid fa-paper-plane w-4",
      "page": "request"
    },
    {
      "label": "参数编排",
      "icon": "fa-solid fa-sliders w-4",
      "page": "api"
    },
    {
      "label": "复杂参数",
      "icon": "fa-solid fa-sitemap w-4",
      "page": "nested"
    },
    {
      "label": "返回配置",
      "icon": "fa-solid fa-reply w-4",
      "page": "response"
    },
    {
      "label": "接口调试",
      "icon": "fa-solid fa-bug w-4",
      "page": "debug"
    },
    {
      "section": "运行与治理"
    },
    {
      "label": "发布与版本",
      "icon": "fa-solid fa-code-branch w-4",
      "page": "release"
    },
    {
      "label": "应用与订阅",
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
      "label": "组织与用户",
      "icon": "fa-solid fa-users w-4",
      "page": "users"
    },
    {
      "label": "角色与功能权限",
      "icon": "fa-solid fa-user-tag w-4",
      "page": "roles"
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
      "page": "review",
      "badge": "12"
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
