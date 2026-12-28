/**
 * [INPUT]: v-tip 接收文字或 {text, place}。v-tip.top 优先向上。positionTip 计算实际位置。
 * [OUTPUT]: 悬停或键盘聚焦显示顶层提示。滚动、移出、点击、失焦和 Esc 收起。
 * [POS]: 图标和菜单共用一个提示。绑定变化或卸载只影响当前触发器。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {positionTip} from '../components/base/floating.js'

const id='pda-action-tip'
let anchor,bubble,timer

function position(){
 if(!anchor?.getClientRects().length)return hide()
 if(bubble)positionTip(bubble,anchor.getBoundingClientRect(),anchor._tip.place)
}

function render(){
 if(!anchor?.getClientRects().length)return hide()
 bubble=document.createElement('div')
 bubble.id=id
 bubble.className='float-tip'
 bubble.setAttribute('role','tooltip')
 bubble.setAttribute('popover','manual')
 bubble.textContent=anchor._tip.text
 // 模态窗口外的元素不可访问。将提示放入触发按钮所属的窗口。
 const parent=anchor.closest('dialog[open]')||document.body
 parent.appendChild(bubble)
 bubble.showPopover?.()
 const described=anchor.getAttribute('aria-describedby')
 anchor.setAttribute('aria-describedby',described?described+' '+id:id)
 position()
}

function show(event){
 const el=event.currentTarget
 const keyboard=event.type==='focus'
 if(!el._tip.text||anchor===el||keyboard&&!el.matches(':focus-visible'))return
 hide()
 anchor=el
 window.addEventListener('resize',position)
 window.addEventListener('scroll',hide,true)
 window.addEventListener('blur',hide)
 document.addEventListener('keydown',escape,true)
 if(keyboard)render()
 else timer=setTimeout(render,150)
}

function escape(event){
 if(event.key!=='Escape')return
 if(bubble){
  event.preventDefault()
  event.stopPropagation()
 }
 hide()
}

function hide(){
 if(!anchor)return
 clearTimeout(timer)
 if(bubble){
  bubble.remove()
  bubble=null
  const ids=(anchor.getAttribute('aria-describedby')||'').split(/\s+/).filter(token=>token&&token!==id)
  if(ids.length)anchor.setAttribute('aria-describedby',ids.join(' '))
  else anchor.removeAttribute('aria-describedby')
 }
 anchor=null
 window.removeEventListener('resize',position)
 window.removeEventListener('scroll',hide,true)
 window.removeEventListener('blur',hide)
 document.removeEventListener('keydown',escape,true)
}

function dismiss(event){
 if(anchor===event.currentTarget)hide()
}

function update(el,{value,modifiers}){
 const {text,place}=typeof value==='string'?{text:value}:value||{}
 const previous=el._tip
 el._tip={text,place:place||(modifiers.top?'top':'bottom')}
 if(el!==anchor)return
 if(!text)return hide()
 if(bubble&&(previous.text!==text||previous.place!==el._tip.place)){
  bubble.textContent=text
  position()
 }
}

export const tip={
 mounted(el,binding){
  update(el,binding)
  if(el._tip.text&&!el.hasAttribute('aria-label')&&!el.textContent.trim())el.setAttribute('aria-label',el._tip.text)
  for(const e of ['mouseenter','focus'])el.addEventListener(e,show)
  for(const e of ['mouseleave','blur','click'])el.addEventListener(e,dismiss)
 },
 updated:update,
 beforeUnmount(el){
  if(el===anchor)hide()
  for(const e of ['mouseenter','focus'])el.removeEventListener(e,show)
  for(const e of ['mouseleave','blur','click'])el.removeEventListener(e,dismiss)
  delete el._tip
 }
}
