/**
 * [INPUT]: Node 测试框架、positionPopup、positionTip 和可变的视口尺寸。
 * [OUTPUT]: 验证菜单和气泡翻转、边界、箭头对齐、可滚动高度和放大后的恢复。
 * [POS]: 在内存中模拟浏览器测量值，覆盖菜单和提示的共同定位规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {positionPopup,positionTip} from '../src/components/base/floating.js'

function popup(width,height,viewport){
 return {
  ownerDocument:{documentElement:viewport},
  style:{},
  offsetWidth:width,
  get offsetHeight(){
   return this.style.maxHeight?Math.min(height,parseFloat(this.style.maxHeight)):height
  }
 }
}

test('菜单靠近右下角时上翻，缩小视口后仍留在屏幕内',()=>{
 const viewport={clientWidth:800,clientHeight:600}
 const menu=popup(160,120,viewport)
 const point={left:770,right:770,top:570,bottom:570}
 assert.equal(positionPopup(menu,point,{gap:0}),true)
 assert.deepEqual(menu.style,{left:'632px',top:'450px',maxHeight:''})
 Object.assign(viewport,{clientWidth:320,clientHeight:240})
 positionPopup(menu,point,{gap:0})
 assert.deepEqual(menu.style,{left:'152px',top:'112px',maxHeight:''})
})

test('长菜单在窄屏向空间更大的一侧展开，放大时恢复原高',()=>{
 const viewport={clientWidth:390,clientHeight:360}
 const menu=popup(144,300,viewport)
 const trigger={left:100,right:228,top:194,bottom:230}
 assert.equal(positionPopup(menu,trigger,{placement:'bottom-end'}),true)
 assert.deepEqual(menu.style,{left:'84px',top:'8px',maxHeight:'182px'})
 viewport.clientHeight=450
 assert.equal(positionPopup(menu,trigger),false)
 assert.deepEqual(menu.style,{left:'100px',top:'234px',maxHeight:'208px'})
 viewport.clientHeight=800
 positionPopup(menu,trigger)
 assert.equal(menu.offsetHeight,300)
 assert.equal(menu.style.maxHeight,'')
})

test('居中提示和侧栏提示都避开屏幕边缘',()=>{
 const tip=popup(72,30,{clientWidth:320,clientHeight:480})
 const button={left:264,right:308,top:20,bottom:60}
 positionPopup(tip,button,{placement:'bottom',gap:8})
 assert.deepEqual(tip.style,{left:'240px',top:'68px',maxHeight:''})
 positionPopup(tip,{left:8,right:40,top:1,bottom:25},{placement:'right',gap:8})
 assert.deepEqual(tip.style,{left:'48px',top:'8px',maxHeight:''})
})

function bubble(viewport){
 const tip=popup(88,30,viewport)
 tip.dataset={}
 tip.style.setProperty=(name,value)=>tip.style[name]=value
 return tip
}

test('复制提示优先上方居中，靠右时箭头跟随按钮，靠上时改为下方',()=>{
 const viewport={clientWidth:800,clientHeight:600}
 const tip=bubble(viewport)
 const button={left:400,right:424,top:120,bottom:144}
 positionTip(tip,button,'top')
 assert.equal(tip.dataset.side,'top')
 assert.equal(tip.style.left,'368px')
 assert.equal(tip.style.top,'82px')
 assert.equal(tip.style['--tip-arrow'],'44px')
 viewport.clientWidth=432
 positionTip(tip,button,'top')
 assert.equal(tip.style.left,'336px')
 assert.equal(tip.style['--tip-arrow'],'76px')
 positionTip(tip,{...button,top:8,bottom:32},'top')
 assert.equal(tip.dataset.side,'bottom')
 assert.equal(tip.style.top,'40px')
})

test('右侧空间不足时气泡移到左侧，箭头不碰圆角',()=>{
 const tip=bubble({clientWidth:320,clientHeight:480})
 positionTip(tip,{left:285,right:309,top:0,bottom:24},'right')
 assert.equal(tip.dataset.side,'left')
 assert.equal(tip.style.left,'189px')
 assert.equal(tip.style.top,'8px')
 assert.equal(tip.style['--tip-arrow'],'10px')
})
