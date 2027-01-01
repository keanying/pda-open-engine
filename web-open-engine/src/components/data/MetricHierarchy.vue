<!--
[INPUT]: 授权范围内的概念、层级版本、对照字段和任务与服务引用。
[OUTPUT]: 通过画布编排上下级，按可见数据检查归属，确认每条连线的标准码来源，按需查看引用，保存与停用前提示影响范围。
[POS]: PDT 的本体关系入口。复用共享指标的目录和请求状态，草稿不改动已保存的定义。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,nextTick} from 'vue'
import {tables,specs} from '../../store/catalog.js'
import {identity,can,canField,canModel} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {layerDraft,newEdge,hierarchyBody,suggestEdges,maxLevels,edgeIssues} from './hierarchy.js'
import HierarchyCanvas from './HierarchyCanvas.vue'

const props=defineProps({book:Object,act:Function,reload:Function})
const emit=defineEmits(['concepts'])
const chains=computed(()=>props.book.hierarchies||[])
const concepts=computed(()=>new Map(props.book.concepts.map(a=>[a.code,a])))
const name=k=>concepts.value.get(k)?.body.name||k
const layoutKey=a=>a?JSON.stringify([identity.user.id,identity.environment,a.code,a.revision]):''
const mayEdit=can('query')&&can('develop')
const models=tables.filter(([,code])=>canModel(code))
const fields=Object.fromEntries(models.map(([,code])=>[code,(specs[code]?.fields||[]).map(([f])=>f).filter(f=>canField(code,f))]))
const item=ref(null),editing=ref(false),draft=ref(layerDraft()),picked=ref(''),edge=ref(''),canvas=ref()
const search=ref(''),confirmed=ref(false),stopping=ref(false),problem=ref('')
const owner=computed(()=>item.value&&mayEdit&&(item.value.owner===identity.user.id||can('system')))
const links=computed(()=>draft.value.edges)
const focusEdge=computed(()=>links.value.find(e=>e.from===edge.value))
const selected=computed(()=>concepts.value.get(picked.value))
const candidates=computed(()=>props.book.concepts.filter(c=>!c.body.disabled&&c.body.kind!=='time'))
const choices=computed(()=>candidates.value.filter(c=>!draft.value.nodes.includes(c.code)&&
  (c.code+' '+c.body.name).toLowerCase().includes(search.value.trim().toLowerCase())))
const suggestions=computed(()=>focusEdge.value?suggestEdges(fields,concepts.value.get(focusEdge.value.from),concepts.value.get(focusEdge.value.to)):[])
const dependencies=computed(()=>[...props.book.jobs,...props.book.services].filter(x=>
  !x.disabled&&item.value&&x.query?.hierarchy?.code===item.value.code&&x.query.hierarchy.revision===item.value.revision))
const ready=e=>e.via.model&&e.via.from&&e.via.to&&e.via.from!==e.via.to
const missing=computed(()=>links.value.filter(e=>!ready(e)))
const report=ref([])
const issues=computed(()=>Object.fromEntries(report.value.map(row=>[row.from,edgeIssues(row)])))
const canCheck=computed(()=>mayEdit&&props.book.ready&&(editing.value||item.value&&!item.value.stale&&!item.value.body.disabled)
  &&draft.value.nodes.length>=2&&links.value.length===draft.value.nodes.length-1&&!missing.value.length)
watch(draft,()=>{confirmed.value=false;problem.value='';report.value=[]},{deep:true})

function locate(from){
  selectEdge(from)
  canvas.value?.focusEdge(from)
}
function inspect(){
  props.act(async()=>{
    report.value=[]
    const definition=hierarchyBody(draft.value,concepts.value)
    const {edges}=await metricRequest('pdt','/hierarchies/check',{definition})
    report.value=edges
    const issue=edges.find(row=>issues.value[row.from])
    if(issue){confirmed.value=false;locate(issue.from)}
  })
}

function selectNode(code){picked.value=code;edge.value='';problem.value=''}
function selectEdge(from){edge.value=from;picked.value='';problem.value=''}
function open(asset,edit=false){
  item.value=asset||null
  editing.value=edit
  confirmed.value=stopping.value=false
  draft.value=layerDraft(asset)
  search.value=''
  if(draft.value.edges.length)selectEdge(draft.value.edges[0].from)
  else selectNode('')
  nextTick(()=>canvas.value?.reset(true))
}
open(chains.value[0],mayEdit&&!chains.value.length)
function add(code){
  if(draft.value.nodes.length>=maxLevels||draft.value.nodes.includes(code))return
  draft.value.nodes.push(code)
  search.value=''
  selectNode(code)
}
function remove(code){
  draft.value.edges=links.value.filter(e=>e.from!==code&&e.to!==code)
  draft.value.nodes=draft.value.nodes.filter(k=>k!==code)
  selectNode('')
}
function connect(from,to){
  if(!editing.value)return
  try{
    links.value.push(newEdge(links.value,from,to))
    selectEdge(from)
  }catch(e){problem.value=e.message}
}
function chainAll(){
  const nodes=draft.value.nodes
  draft.value.edges=nodes.slice(0,-1).map((code,i)=>newEdge([],code,nodes[i+1]))
  selectEdge(nodes[0])
}
function unlink(){
  draft.value.edges=links.value.filter(e=>e.from!==edge.value)
  selectNode('')
}
function save(disabled=false){
  props.act(async()=>{
    if(!disabled&&!confirmed.value)throw Error('请确认本层级中每个下级编码仅有一个上级')
    const definition=disabled?{code:item.value.code,disabled:true}:hierarchyBody(draft.value,concepts.value)
    const saved=await metricRequest('pdt','/hierarchies',{revision:item.value?.revision||0,confirmed:true,definition})
    if(!disabled)canvas.value?.remember(layoutKey(saved))
    await props.reload()
    open(chains.value.find(c=>c.code===saved.code))
  },disabled?'层级已停用，请复核关联任务和接口':'层级已保存，可在指标查询、任务和 API 中选择')
}
</script>
<template>
 <section class="space-y-3 min-w-0">
  <div v-if="editing" class="flex flex-wrap items-end gap-3">
   <label class="flex-1 min-w-40">层级名称<input v-model.trim="draft.name" class="field" placeholder="如 景区行政归属" maxlength="50"></label>
   <label class="flex-1 min-w-40">层级编码<input v-model.trim="draft.code" class="field" placeholder="如 geography" :disabled="!!item" maxlength="128"></label>
   <div class="flex gap-2 items-center text-xs text-slate-500 pb-1">
    {{draft.nodes.length}} / {{maxLevels}} 个概念
    <InfoTip text="从明细到汇总连成一条路径。上级码须在当前层级内唯一，名称相同的城市请使用区划代码。"/>
   </div>
  </div>
  <div v-else class="flex flex-wrap gap-2 items-center">
   <label v-if="item" class="min-w-0 max-w-full">
    <select v-choice class="field" aria-label="选择关系层级" :value="item.code" @change="open(chains.find(c=>c.code===$event.target.value))">
     <option v-for="a in chains" :key="a.code" :value="a.code">{{a.body.name}} · v{{a.revision}}{{a.body.disabled?'（已停用）':a.stale?'（需复核）':''}}</option>
    </select>
   </label>
   <span v-if="item" class="text-xs text-slate-500 break-all">{{item.code}}　{{item.author}}</span>
   <div v-if="mayEdit" class="ml-auto flex flex-wrap gap-2">
    <button v-if="canCheck" type="button" class="minor" v-tip="'检查可见对照表的归属是否完整、唯一'" @click="inspect">检查归属</button>
    <button v-if="owner" type="button" class="minor" @click="open(item,true)">{{item.body.disabled?'重新启用':'编辑层级'}}</button>
    <button type="button" class="primary" @click="open(null,true)">新建层级</button>
   </div>
  </div>
  <div v-if="item?.stale" class="rounded-md bg-amber-50 px-3 py-2 text-amber-800">概念已变更。请核对来源和所有连线，保存新版本后再使用。</div>
  <div v-if="editing" class="flex flex-wrap items-center gap-2">
   <template v-if="candidates.length>=2">
    <strong>添加概念</strong>
    <input v-if="candidates.length>6" v-model="search" type="search" class="field !w-36" placeholder="查找名称或编码" aria-label="查找概念">
    <button v-for="c in choices.slice(0,6)" :key="c.code" type="button" class="minor max-w-full truncate" :disabled="draft.nodes.length>=maxLevels" @click="add(c.code)" :aria-label="'添加'+c.body.name" :title="c.code">＋ {{c.body.name}}</button>
    <span v-if="!choices.length&&search" class="text-xs text-slate-500">没有匹配的概念</span>
    <span v-if="!choices.length&&!search" class="text-xs text-slate-500">已添加全部可用概念</span>
    <button v-if="!links.length&&draft.nodes.length>=2" type="button" class="op ml-auto" @click="chainAll">按添加顺序连线</button>
   </template>
   <template v-else>
    <span class="text-slate-500">需要至少两个已确认的实体或分类概念。</span>
    <button type="button" class="op" @click="emit('concepts')">去配置业务本体</button>
   </template>
  </div>
  <div v-if="canCheck&&(editing||report.length)" class="flex flex-wrap gap-2 items-center">
   <button v-if="editing" type="button" class="minor" @click="inspect">检查归属</button>
   <InfoTip v-if="editing" text="只检查当前可见的对照表。相同的重复归属按一个计算。检查不保存草稿，事实表是否缺少映射请通过指标预览核实。"/>
   <div aria-live="polite" class="flex flex-wrap items-center gap-2 text-xs min-w-0">
    <button v-for="r in report" :key="r.from" type="button" class="text-left rounded-md px-2 py-1.5 break-all"
     :class="issues[r.from]?'bg-amber-50 text-amber-900':'bg-emerald-50 text-emerald-800'" @click="locate(r.from)">
     {{name(r.from)}} → {{name(r.to)}} · {{issues[r.from]||('已检查 '+r.children+' → '+r.parents+' 个编码')}}
    </button>
   </div>
  </div>
  <HierarchyCanvas ref="canvas" :issues="issues" :view-key="layoutKey(item)" :nodes="draft.nodes" :edges="links" :concepts="concepts" :selected="picked" :edge="edge" :editable="editing"
    @connect="connect" @node="selectNode" @edge="selectEdge"/>
  <nav v-if="draft.nodes.length>3" class="flex flex-wrap gap-2 items-center text-xs" aria-label="定位概念">
   <span class="text-slate-500">快速定位</span>
   <button v-for="k in draft.nodes" :key="k" type="button" class="op" @click="selectNode(k);canvas.focusNode(k)">{{name(k)}}</button>
  </nav>
  <p v-if="problem" role="alert" class="text-rose-600">{{problem}}</p>
  <div v-if="focusEdge" class="space-y-3">
   <div class="flex gap-2 flex-wrap items-center">
    <strong class="break-all">{{name(focusEdge.from)}} 归属 {{name(focusEdge.to)}}</strong>
    <InfoTip text="多个下级可归到同一个上级。一个下级只能有一个上级。"/>
    <span v-if="issues[focusEdge.from]" class="text-xs text-amber-800" role="alert">{{issues[focusEdge.from]}}</span>
    <button v-if="editing" type="button" class="op-danger ml-auto" @click="unlink">移除连线</button>
   </div>
   <template v-if="editing">
    <div class="grid gap-3 sm:grid-cols-3">
     <label class="min-w-0">对照表
      <select v-model="focusEdge.via.model" v-choice class="field" aria-label="层级对照表" @change="focusEdge.via.from=focusEdge.via.to=''">
       <option value="">选择模型</option>
       <option v-for="[title,k] in models" :key="k" :value="k">{{title}} · {{k}}</option>
      </select>
     </label>
     <label v-for="k in ['from','to']" :key="k" class="min-w-0">{{k==='from'?'下级码':'上级码'}} · {{concepts.get(focusEdge[k])?.body.space}}
      <select v-choice v-model="focusEdge.via[k]" class="field" :aria-label="k==='from'?'下级码':'上级码'">
       <option value="">选择字段</option>
       <option v-for="field in fields[focusEdge.via.model]" :key="field" :value="field">{{field}}</option>
      </select>
     </label>
    </div>
    <div v-if="!ready(focusEdge)&&suggestions.length" class="flex gap-2 flex-wrap items-center text-xs">
     <span class="text-slate-500">建议映射</span>
     <button v-for="s in suggestions" :key="s.model+s.from+s.to" type="button" class="op break-all" @click="focusEdge.via={...s}">采用 {{s.model}}（{{s.from}} → {{s.to}}）</button>
    </div>
   </template>
   <p v-else class="text-sm break-all"><code>{{focusEdge.via.model}}.{{focusEdge.via.from}}</code> → <code>{{focusEdge.via.model}}.{{focusEdge.via.to}}</code></p>
  </div>
  <div v-else-if="selected" class="space-y-2">
   <div class="flex gap-2 flex-wrap items-center">
    <strong class="break-all">{{selected.body.name}}</strong>
    <span class="text-xs text-slate-500 break-all">{{selected.body.meaning}}</span>
    <button v-if="editing" type="button" class="op-danger ml-auto" @click="remove(picked)">移除节点</button>
   </div>
   <div class="flex flex-wrap gap-2 text-xs">
    <span class="pill break-all" v-for="b in selected.body.bindings" :key="b.model">{{b.model}}.{{b.field}} {{b.via?'经 '+b.via.model+' 转换':''}}</span>
   </div>
  </div>
  <div v-if="item" class="used-by">
   <details :key="item.code">
    <summary>引用明细（{{dependencies.length}}）</summary>
    <ul v-if="dependencies.length">
     <li v-for="(d,i) in dependencies" :key="i">{{d.name}} <span>v{{d.revision}}</span></li>
    </ul>
    <p v-else>暂无可见引用</p>
   </details>
   <span v-if="editing&&dependencies.length" class="text-amber-800">保存新版本后，旧引用需重新绑定。</span>
   <button v-if="!editing&&owner&&!item.body.disabled&&!stopping" type="button" class="op-danger ml-auto" @click="stopping=true">停用</button>
  </div>
  <div v-if="stopping" class="flex flex-wrap items-center gap-3 text-amber-800 bg-amber-50 p-3 rounded-md">
   停用后，引用此版本的查询、任务和接口将无法使用。当前可见 {{dependencies.length}} 项引用。
   <button type="button" class="minor" @click="stopping=false">取消</button>
   <button type="button" class="op-danger" @click="save(true)">确认停用</button>
  </div>
  <footer v-if="editing" class="flex flex-wrap gap-3 items-center pt-3 border-t border-slate-100">
   <span v-if="draft.nodes.length<2||links.length!==draft.nodes.length-1" class="mr-auto text-xs text-slate-500">拖动节点可调整位置。点击圆点再点上级，或从圆点拖出连线。</span>
   <button v-else-if="missing.length" type="button" class="op mr-auto" @click="selectEdge(missing[0].from)">还有 {{missing.length}} 条连线待配置，继续配置</button>
   <label v-else class="flex gap-2 items-center mr-auto"><input v-model="confirmed" type="checkbox">已确认编码体系，每个下级只归属一个上级</label>
   <button type="button" class="minor" @click="open(item||chains[0])">取消</button>
   <button type="button" class="primary" :disabled="!confirmed" @click="save()">保存层级</button>
  </footer>
 </section>
</template>

<style scoped>
.used-by{display:flex;align-items:baseline;gap:8px;flex-wrap:wrap;font-size:12px;color:var(--metric-muted);border-top:1px solid var(--metric-line);padding-top:12px}
details{flex:1;min-width:140px}
summary{width:fit-content;cursor:pointer}
summary:hover{color:var(--metric-accent)}
ul{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,220px),1fr));gap:8px 16px;padding-top:10px;color:var(--metric-ink)}
li span{color:var(--metric-muted)}
</style>
