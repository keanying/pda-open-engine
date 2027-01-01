# editor/
> L2 | Parent: ../AGENTS.md

CodeBlock.vue 统一渲染只读 SQL、JSON 和编辑器着色层。展示 SQL 时按需加载词表。按 data-language 限定 SQL 函数使用斜体。
SqlEditor.vue 同步输入、行号与着色层。服务于标签和 API 表单以及查询历史的只读预览。
EditorShortcuts.vue 从状态栏打开快捷键说明。即席查询另列出 SQL 补全键。
ScriptDraftStatus.vue 显示 SQL 本地草稿状态。支持立即保存、重试和二次确认放弃。
highlightJson.js 共享 JSON 词法规则。转义并高亮编辑片段。为指标表格读取完整 JSON 中的数字原文。
sqlLanguage.js 按 PDQ 词表生成着色区间。CodeMirror 和 CodeBlock 共用词法规则。计算候选项与替换范围。statementAt 跳过引号与注释内的分号。firstSQLSource 为提问示例找表名。sqlCode 遮住注释和指定的引号内容，保留原文行列位置。
sqlTools.js 合并并发词表请求。按模块权限使用 PDQ、PDD 或 PDT 的词表和排版接口。
editor.css 统一代码中文字宽与查找面板样式。
editorSetup.js 组合 CodeMirror 选区、文件头、主题与状态栏。页面负责保存和运行。
editorSelection.js 按屏幕坐标框选。支持多光标、同词选择和按行拆分。
editorHeader.js 折叠文件头，按 Tab 切换手填项。回车续写记录。全选替换保留原注释。

[PROTOCOL]: Update this header on change, then check AGENTS.md
