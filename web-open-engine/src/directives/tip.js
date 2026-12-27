/**
 * [INPUT]: 绑定值为提示文字（字符串），或 {text, place:'bottom'|'right'}；值为空时不显示。
 * [OUTPUT]: v-tip 指令：悬停或键盘聚焦时显示深色气泡，样式与顶部模块切换一致（.ms-tip）；气泡挂在 body 上、固定定位，不会被滚动容器裁掉。
 * [POS]: 左侧菜单收起态、顶栏图标按钮等只有图标的入口共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
let bubble=null,timer=0
const opts=v=>typeof v==='string'||v==null?{text:v||'',place:'bottom'}:{place:'bottom',...v}
function show(el){
 const {text,place}=opts(el._tip)
 if(!text)return
 clearTimeout(timer)
 timer=setTimeout(()=>{
  if(!bubble){bubble=document.createElement('div');bubble.setAttribute('role','tooltip');document.body.appendChild(bubble)}
  bubble.className='ms-tip float-tip is-'+place
  bubble.textContent=text
  const r=el.getBoundingClientRect()
  Object.assign(bubble.style,place==='right'?{left:r.right+8+'px',top:r.top+r.height/2+'px'}:{left:r.left+r.width/2+'px',top:r.bottom+8+'px'})
  requestAnimationFrame(()=>bubble?.classList.add('on'))
 },120)
}
function hide(){clearTimeout(timer);bubble?.classList.remove('on')}
export const tip={
 mounted(el,{value}){
  el._tip=value
  const {text}=opts(value)
  if(text&&!el.getAttribute('aria-label'))el.setAttribute('aria-label',text)
  el._tipOn=()=>show(el)
  for(const e of ['mouseenter','focus'])el.addEventListener(e,el._tipOn)
  for(const e of ['mouseleave','blur','click'])el.addEventListener(e,hide)
 },
 updated(el,{value}){el._tip=value;if(!opts(value).text)hide()},
 unmounted(el){
  for(const e of ['mouseenter','focus'])el.removeEventListener(e,el._tipOn)
  for(const e of ['mouseleave','blur','click'])el.removeEventListener(e,hide)
  hide()
 }
}
