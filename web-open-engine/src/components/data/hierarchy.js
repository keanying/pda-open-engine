/**
 * [INPUT]: 已授权的业务概念、可见字段、画布节点与下级到上级的有向边。
 * [OUTPUT]: 解释归属检查，生成连线建议，校验路径，按层级顺序保存定义，计算折返布局和端口方向。
 * [POS]: 画布的编辑草稿与服务端定义互相转换。坐标和选择状态不改变业务版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { canLink } from '../base/canvasGeometry.js'

export const maxLevels = 8
export function edgeIssues(edge) {
  if(!edge.rows)return '对照表无可见记录'
  return [
    edge.emptyRows&&'下级码为空 '+edge.emptyRows+' 行',
    edge.invalidParents&&'上级为空或不唯一 '+edge.invalidParents+' 个',
    edge.missingNext&&'未衔接下一层 '+edge.missingNext+' 个'
  ].filter(Boolean).join('，')
}

export function layerDraft(asset) {
  const levels=asset?.body.levels || []
  return {
    name:asset?.body.name || '', code:asset?.code || '',
    nodes:levels.map(l=>l.code),
    edges:levels.slice(0,-1).map((l,i)=>({from:l.code,to:levels[i+1].code,via:{...l.via}}))
  }
}

export function newEdge(edges, from, to) {
  if (!canLink(edges.map(e=>[e.from,e.to]),from,to)) throw Error('不能连接自身、重复连线或形成循环')
  if (edges.some(e=>e.from===from)) throw Error('该概念已有上级，请先移除原连线')
  if (edges.some(e=>e.to===to)) throw Error('一个层级只保留一条下钻路径，其他路径请另建层级')
  return {from,to,via:{model:'',from:'',to:''}}
}

export function orderNodes(nodes, edges) {
  if (nodes.length<2 || nodes.length>maxLevels) throw Error('一个层级需要 2 至 '+maxLevels+' 个概念')
  const checked=[]
  for (const e of edges) {
    if(!nodes.includes(e.from)||!nodes.includes(e.to)) throw Error('连线引用了已移除的概念')
    checked.push(newEdge(checked,e.from,e.to))
  }
  const first=nodes.find(n=>!edges.some(e=>e.to===n))
  const ordered=[]
  for(let code=first;code;code=edges.find(e=>e.from===code)?.to) ordered.push(code)
  if(ordered.length!==nodes.length)throw Error('请将所有概念连成一条从细到粗的路径')
  return ordered
}

export function hierarchyBody(draft,concepts) {
  const {name,code,nodes,edges}=draft
  if(!name.trim()||!/^[A-Za-z_]\w{0,127}$/.test(code)) throw Error('请填写层级名称和编码，编码以字母或下划线开头')
  const levels=orderNodes(nodes,edges).map(k=>{
    const item=concepts.get(k)
    if(!item||item.body.disabled||item.body.kind==='time') throw Error(k+' 已停用或不适用于关系层级')
    const via=edges.find(e=>e.from===k)?.via
    if(via&&(!via.model||!via.from||!via.to||via.from===via.to)) throw Error('请核对「'+item.body.name+'」到上级的对照表和两个不同的字段')
    return {code:k,revision:item.revision,...(via?{via:{...via}}:{})}
  })
  return {code,name:name.trim(),levels}
}

// 只依据已授权的同码字段和名称提出建议。采用后仍需人工确认。
const norm=s=>s.toLowerCase().replaceAll('_','')
function keysFor(concept,model,fields) {
  const direct=concept.body.bindings.filter(b=>b.model===model && !b.via).map(b=>b.field)
  const mapped=concept.body.bindings.filter(b=>b.via?.model===model).map(b=>b.via.to)
  const known=[...direct,...mapped].filter(v=>fields.includes(v))
  if(known.length) return [...new Set(known)]
  const key=norm(concept.code)
  return fields.filter(f=>[key,key+'id',key+'code'].includes(norm(f)))
}
export function suggestEdges(fields,child,parent) {
  if(!child||!parent)return []
  const choices=[]
  for(const [model,cols] of Object.entries(fields)) {
    const fromKeys=keysFor(child,model,cols), toKeys=keysFor(parent,model,cols)
    for(const from of fromKeys)for(const to of toKeys){
      if(from!==to)choices.push({model,from,to})
      if(choices.length===5)return choices
    }
  }
  return choices
}

export function layoutNodes(nodes,vertical) {
  // 长链在宽屏折为两行，转角处向下连接，保留可读的节点字号。
  const columns=nodes.length>4?Math.ceil(nodes.length/2):nodes.length
  return nodes.map((code,i)=>({
    code,x:vertical?0:(i<columns?i:2*columns-i-1)*284,
    y:vertical?i*145:Math.floor(i/columns)*152,w:176,h:86
  }))
}

export function endpoints(a,b,vertical) {
  const dx=b.x-a.x,dy=b.y-a.y
  if (vertical||Math.abs(dx)<a.w&&Math.abs(dy)>a.h)
    return dy>=0?['bottom','top']:['top','bottom']
  return dx>=0?['right','left']:['left','right']
}

export function port(n,side,gap=0) {
  const x=n.x+n.w/2,y=n.y+n.h/2
  switch(side) {
    case 'top':return {x,y:n.y-gap}
    case 'bottom':return {x,y:n.y+n.h+gap}
    case 'left':return {x:n.x-gap,y}
    default:return {x:n.x+n.w+gap,y}
  }
}

export function edgeCurve(a,b,vertical) {
  const dx=b.x-a.x,dy=b.y-a.y
  const delta=vertical?dy:dx
  const reach=Math.sign(delta)*Math.max(30,Math.abs(delta)*.46)
  const x=vertical?0:reach,y=vertical?reach:0
  return {
    d:'M'+a.x+' '+a.y+' C'+(a.x+x)+' '+(a.y+y)+' '+(b.x-x)+' '+(b.y-y)+' '+b.x+' '+b.y,
    x:(a.x+b.x)/2,y:(a.y+b.y)/2
  }
}
