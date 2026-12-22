/**
 * [INPUT]: 元素在视口中的位置、所在 main 的底部留白（含底部结果窗口预留）。
 * [OUTPUT]: v-fill 指令：桌面端让左侧面板从当前位置一直延伸到视口底部。
 * [POS]: 标签目录、统一搜索和查询页的左侧面板共用；窄屏不生效。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const desktop=matchMedia('(min-width:1024px)')
export const fill={
 mounted(el){
  const update=()=>{
   if(!desktop.matches){el.style.height='';return}
   const main=el.closest('main')
   const gap=main?parseFloat(getComputedStyle(main).paddingBottom)||0:12
   el.style.height=Math.max(160,innerHeight-Math.max(el.getBoundingClientRect().top,0)-gap)+'px'
  }
  let frame=0
  const schedule=()=>{cancelAnimationFrame(frame);frame=requestAnimationFrame(update)}
  const observer=new MutationObserver(schedule)
  observer.observe(document.documentElement,{attributes:true,attributeFilter:['class','style']})
  addEventListener('scroll',schedule,true)
  addEventListener('resize',schedule)
  desktop.addEventListener('change',schedule)
  el._fill={schedule,observer}
  schedule()
 },
 updated(el){el._fill?.schedule()},
 unmounted(el){
  const {schedule,observer}=el._fill||{}
  observer?.disconnect()
  removeEventListener('scroll',schedule,true)
  removeEventListener('resize',schedule)
  desktop.removeEventListener('change',schedule)
 }
}
