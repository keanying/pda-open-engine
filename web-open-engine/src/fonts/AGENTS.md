# src/fonts/
> L2 | Parent: ../AGENTS.md

jetbrains-mono.css 供 main.js 引入。使用本地 WOFF2，避免同名字体覆盖。
LICENSE.txt 保留字体版权、格式转换说明和许可。Vite 将它写入构建目录。
JetBrainsMono-Regular.woff2 提供 400 normal，用于 SQL、JSON、DDL、代码预览与行号。
JetBrainsMono-Medium.woff2 提供 500 normal，用于界面正文、表单和图表。
JetBrainsMono-Bold.woff2 提供 700 normal，用于粗体标题和按钮。
JetBrainsMono-ExtraBold.woff2 提供 800 normal，用于特粗界面文字。
JetBrainsMono-Italic.woff2 提供 400 italic，用于 SQL 函数与常规斜体。
JetBrainsMono-MediumItalic.woff2 提供 500 italic，用于中等字重斜体。
JetBrainsMono-BoldItalic.woff2 提供 700 italic，用于粗体斜体。

JetBrains Mono 字体来自 1.0.3 的 TTF 文件。
转换时使用 fontTools 保留全部字形和字符宽度。
替换文件后核对字重、字形、字符映射和许可。
生产构建直接使用 WOFF2，无需 Python。

pda-icon.ttf 来自 pda/iconfont.ttf。U+E6A4 对应 pda_logo.svg 图形。仅用于 PDA 导航。
module-icons.ttf 来自 ICON.zip 的 iconfont.ttf。仅 ModuleIcon 使用。
PDQ 用搜索，PDT 用点阵，PDD 用代码窗口，PDS 用锁。
PDG 保留流式数据开发图标，未启用入口。

[PROTOCOL]: Update this header on change, then check AGENTS.md
