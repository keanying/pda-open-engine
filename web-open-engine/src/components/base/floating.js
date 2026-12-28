/**
 * [INPUT]: 固定定位的浮层、触发元素或鼠标的视口坐标、间距和首选方向。
 * [OUTPUT]: positionPopup 限制菜单尺寸并返回是否上翻。positionTip 让箭头对准触发点。
 * [POS]: 下拉菜单、右键菜单、列表操作和提示共用。调用方控制显示和关闭。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const edge=8
const clamp=(value,max)=>Math.max(edge,Math.min(value,max))

export function positionPopup(panel,anchor,{gap=4,placement='bottom-start'}={}){
 const {clientWidth,clientHeight}=panel.ownerDocument.documentElement
 // 先恢复样式定义的高度，放大窗口时菜单能重新展开。
 panel.style.maxHeight=''
 const width=panel.offsetWidth,height=panel.offsetHeight
 const right=placement==='right'
 const below=clientHeight-edge-anchor.bottom-gap
 const above=anchor.top-gap-edge
 const preferTop=placement==='top'
 const upward=!right&&(preferTop&&height<=above||height>below&&above>below)
 const space=right?clientHeight:upward?above:below
 const available=Math.max(0,Math.min(clientHeight-edge*2,space))
 const shown=Math.min(height,available)
 let left=anchor.left,top=upward?anchor.top-gap-shown:anchor.bottom+gap
 if(right){
  left=anchor.right+gap
  if(left+width>clientWidth-edge&&anchor.left-gap-width>=edge)left=anchor.left-gap-width
  top=(anchor.top+anchor.bottom-shown)/2
 }else if(placement==='bottom-end')left=anchor.right-width
 else if(placement==='bottom'||placement==='top')left=(anchor.left+anchor.right-width)/2
 if(height>available)panel.style.maxHeight=available+'px'
 panel.style.left=clamp(left,clientWidth-width-edge)+'px'
 panel.style.top=clamp(top,clientHeight-shown-edge)+'px'
 return upward
}

// 气泡靠近视口边缘时整体让位，箭头仍指向按钮中心并避开圆角。
export function positionTip(panel,anchor,placement='bottom'){
 const upward=positionPopup(panel,anchor,{gap:8,placement})
 const horizontal=placement==='right'
 const {style}=panel
 const left=parseFloat(style.left),top=parseFloat(style.top)
 const side=horizontal?(left>=anchor.right?'right':'left'):(upward?'top':'bottom')
 const center=horizontal?(anchor.top+anchor.bottom)/2-top:(anchor.left+anchor.right)/2-left
 const size=horizontal?panel.offsetHeight:panel.offsetWidth
 panel.dataset.side=side
 style.setProperty('--tip-arrow',Math.max(10,Math.min(center,size-10))+'px')
}
