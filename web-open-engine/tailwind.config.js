/**
 * [INPUT]: Vue 模板、fonts/jetbrains-mono.css 定义的本地字体和设计稿色板。
 * [OUTPUT]: 界面和代码的字体栈、圆角和随 --z 缩放的字号。
 * [POS]: 统一工作台与各模块的视觉规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const chinese=['"Microsoft YaHei"','"PingFang SC"','"Noto Sans CJK SC"','"Noto Sans SC"']

export default {
 content:['./index.html','./src/**/*.{vue,js}'],
 theme:{extend:{
 // 设计稿 px 字号，桌面端随 --z 同比缩小；设下限保证中文可读（正文 12px、辅助文字 11px、角标 10px）
 fontSize:{
  ...Object.fromEntries([9,10,11,12,13,15].map(n=>[n,`max(${{9:10,10:10.5,11:11,12:11.5}[n]||n*0.9}px,calc(${n}px * var(--z,1)))`])),
  xs:['max(11px,0.75rem)',{lineHeight:'1.45'}],
  sm:['max(12px,0.875rem)',{lineHeight:'1.5'}],
 },
 borderRadius:{xl:'0.5rem','2xl':'0.625rem','3xl':'0.75rem',card:'0.75rem'},
 fontFamily:{
  sans:['"JetBrains Mono"',...chinese,'sans-serif'],
  mono:['"JetBrains Mono"','Consolas','"SFMono-Regular"','Menlo',...chinese,'monospace']
 },
 colors:{
 ink:{900:'#0F1729',800:'#1A2338',700:'#2A3550'},
 brand:{50:'#EFEFFE',100:'#DFE0FD',200:'#C4C6FB',500:'#5D5FEF',600:'#4C4EDB',700:'#3D3FBF'},
 canvas:'#E9E9EF', aqua:{50:'#E6F8FA',400:'#5BD3E0',500:'#36BFCF'},coral:{50:'#FDEBF0',400:'#F7739A',500:'#EF4F7E'}
 }
 }}
}
