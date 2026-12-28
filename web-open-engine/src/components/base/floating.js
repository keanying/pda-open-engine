/**
 * [INPUT]: 固定定位的浮层、触发元素或鼠标的视口坐标、间距和对齐方向。
 * [OUTPUT]: positionPopup 将浮层限制在视口内。返回值表示是否向上展开。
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
 const upward=!right&&height>below&&above>below
 const space=right?clientHeight:upward?above:below
 const available=Math.max(0,Math.min(clientHeight-edge*2,space))
 const shown=Math.min(height,available)
 let left=anchor.left,top=upward?anchor.top-gap-shown:anchor.bottom+gap
 if(right){
  left=anchor.right+gap
  top=(anchor.top+anchor.bottom-shown)/2
 }else if(placement==='bottom-end')left=anchor.right-width
 else if(placement==='bottom')left=(anchor.left+anchor.right-width)/2
 if(height>available)panel.style.maxHeight=available+'px'
 panel.style.left=clamp(left,clientWidth-width-edge)+'px'
 panel.style.top=clamp(top,clientHeight-shown-edge)+'px'
 return upward
}
