# pdt/
> L2 | Parent: ../AGENTS.md

StarCatalog.vue 按授权展示模型、标签与计算任务。列表标记他人登记的条目。向数据领域页提供 groups。按 domain 筛选模型和标签。采集后发出 model-saved。点标签查看口径与双向血缘。向 PDQ 传递一次问数意图。小窗口固定操作列。
ModelInspector.vue 校对物理列、预览授权样例并提交模型版本。按模型查看下游。把当前模型传给新建标签表单。
pdtAssets.js 追溯公式来源。assetFlag 合并分享与异常标记。标注模型可用性和批次状态。mergeDomainTree 按业务域和数据域合并账号目录与模型分组。保留空目录，逐级汇总模型编码。
DomainTree.vue 按节点键选中、计数和折叠五级目录。账号文件夹可新建下级。右键菜单可更名、移动和删除空目录。含已采集模型的节点禁止更名、移动和删除。服务端独有节点只读。
CatalogTree.vue 标签目录浏览树：业务域分组标题 → 多级文件夹（按层缩进，含下级的模型数）→ 模型叶子（标签徽标、来源异常标红），可筛选（筛选时仍可收起），点文字也可展开 / 收起，无横向滚动。
ModelDetail.vue 展示真实的来源差异、负责人和可见下游。按模块和功能授权开放查询与创建 API。
ModelView.vue 展示数据阅览、字段变更、标签和字段血缘。已有记录追加标签计算列。无记录时展示空态。modelServices 提供当前模型的下游服务。悬停列头时按视口定位字段说明和关联标签。支持从字段新建标签。
SourceExplorer.vue 无数据时展示空态。缺少字段类型时不生成 DDL。分列展示数据源、模型和内容。窄窗口改用选择框。切换数据源或模型后默认打开数据阅览。其余页签依次为 DDL、下游依赖、标签。suspended 在查看详情时保留选中项和页签。
TagEditor.vue 编辑标签与恢复草稿。支持多选分组和复合键。可视化模式切换 SQL 与数据，SQL 模式仅保留一个编辑器。
TagDetail.vue 按编码从 PDD 获取下游接口。创建 API 要求开发权限。在授权范围内展示口径、来源与引用。按需展开计算 SQL。在 PDS 新标签页申请来源模型。提供编辑、审核、发布和停启操作。

[PROTOCOL]: Update this header on change, then check AGENTS.md
