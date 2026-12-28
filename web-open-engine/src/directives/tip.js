/**
 * [INPUT]: 绑定提示文字或 {text, place:'bottom'|'right'}。positionPopup 按视口定位。
 * [OUTPUT]: v-tip 在悬停或键盘聚焦时显示提示。窗口缩放时跟随图标重新定位。
 * [POS]: 左侧菜单收起态、顶栏图标按钮等只有图标的入口共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {positionPopup} from '../components/base/floating'

let bubble=null,anchor=null,timer=0
const opts=v=>typeof v==='string'||v==null?{text:v||'',place:'bottom'}:{place:'bottom',...v}
function position(){
 if(!anchor?.getClientRects().length)return hide()
 positionPopup(bubble,anchor.getBoundingClientRect(),{gap:8,placement:opts(anchor._tip).place})
}
function show(el){
 const {text,place}=opts(el._tip)
 if(!text)return
 clearTimeout(timer)
 timer=setTimeout(()=>{
  if(!bubble){bubble=document.createElement('div');bubble.setAttribute('role','tooltip');document.body.appendChild(bubble)}
  bubble.className='ms-tip float-tip is-'+place
  bubble.textContent=text
  anchor=el
  position()
  if(!anchor)return
  bubble.classList.add('on')
  window.addEventListener('resize',position)
  window.addEventListener('scroll',hide,true)
 },120)
}
function hide(){
 clearTimeout(timer)
 anchor=null
 bubble?.classList.remove('on')
 window.removeEventListener('resize',position)
 window.removeEventListener('scroll',hide,true)
}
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
