# endpoint/
> L2 | Parent: ../AGENTS.md

PDQ 即席查询与普通 API 共用查询编译。父包提供当前授权、物理库与执行额度。
spec.go 定义公开参数、来源和输出列。即席执行只校验来源，发布另验接口标识。
arguments.go 校验请求并保留参数路径。GET 转为声明类型，POST 逐层检查。

model.go 把 PDS 行限制下推到每张表，按目录固定重名字段的来源。只记录通过授权的目录编码。按输出列补齐 LIMIT 和分页顺序。预览只多取一行。
filter.go 为模型和标签绑定嵌套筛选。对象数组保留逐组条件。
sql.go 复用平台词法。解析常量、SELECT、WITH 和关联。全外连接保留单侧分组，拒绝跨库与未授权列。PDQ 拒绝后按目录与表别名复核显式列和排序来源。
expressions.go 按优先级重建表达式。绑定命名参数，移除未传的筛选条件。 三参 IF 区分缺行和空值。

[PROTOCOL]: Update this header on change, then check AGENTS.md
