/**
 * [INPUT]: Node 测试框架、positionPopup 和可变的视口尺寸。
 * [OUTPUT]: 验证浮层的展开方向、边界、可滚动高度和放大后的恢复。
 * [POS]: 在内存中模拟浏览器测量值，覆盖菜单和提示的共同定位规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {positionPopup} from '../src/components/base/floating.js'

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
