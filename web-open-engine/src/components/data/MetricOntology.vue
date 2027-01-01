<!--
[INPUT]: 当前环境可见的模型字段、已登记指标、概念版本及引用它们的关系层级、任务与接口。
[OUTPUT]: 按类型与名称筛选目录。单项查看来源和引用。编辑时推荐候选项，人工确认映射与各来源的时间粒度。
[POS]: PDT 模型管理和共享指标共用。只读元数据，不展示业务行和密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,nextTick} from 'vue'
import {tables,specs} from '../../store/catalog.js'
import {identity,can,canModel,canField} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {candidates,conceptBody,conceptDraft,kinds,periods} from './ontology.js'

const props=defineProps({book:Object,act:Function,reload:Function})
const edit=ref(null),draft=ref(null),confirmed=ref(false),disable=ref(false),skip=ref([])
const search=ref(''),page=ref(1),kind=ref('')
const detail=ref(null),origin=ref(null)
const screen=computed(()=>{
  if(draft.value)return {id:'mapping/edit',title:edit.value?'编辑映射':'新建映射',backLabel:detail.value?'返回映射详情':'返回业务本体',back}
  if(detail.value)return {id:'mapping/view',title:detail.value.body.name,backLabel:'返回业务本体',back}
  return null
})
defineExpose({screen})
function inspect(item){
  origin.value=document.activeElement
  detail.value=item
}
async function back(){
  if(draft.value)draft.value=edit.value=null
  else detail.value=null
  disable.value=false
  await nextTick()
  if(!detail.value&&origin.value?.isConnected){
    origin.value.focus({preventScroll:true})
    origin.value.scrollIntoView({block:'nearest'})
  }
}
const models=tables.filter(([,code])=>canModel(code))
const modelFields=Object.fromEntries(models.map(([,code])=>[code,(specs[code]?.fields||[]).map(([f])=>f).filter(f=>canField(code,f))]))
const mayEdit=can('develop')&&can('query')
const owner=item=>!item.partial&&mayEdit&&(item.owner===identity.user.id||can('system'))
const choices=computed(()=>candidates(modelFields,props.book.metrics,draft.value).filter(b=>!skip.value.includes(b.model+'.'+b.field)))
const filtered=computed(()=>props.book.concepts.filter(({body:d})=>(!kind.value||d.kind===kind.value)&&
 [d.name,d.code,d.meaning,d.space,...d.bindings.map(b=>b.model+'.'+b.field)].join(' ').toLowerCase().includes(search.value.trim().toLowerCase())))
const pages=computed(()=>Math.max(1,Math.ceil(filtered.value.length/8)))
const visible=computed(()=>filtered.value.slice((page.value-1)*8,page.value*8))
watch([search,kind],()=>{page.value=1})
watch(pages,n=>{page.value=Math.min(page.value,n)})
watch(draft,()=>{confirmed.value=false},{deep:true})
function dependencies(item) {
  const related=(props.book.hierarchies||[]).filter(h=>!h.body.disabled&&h.body.levels.some(l=>l.code===item.code&&l.revision===item.revision))
  const uses=[...props.book.jobs,...props.book.services].filter(x=>!x.disabled && (
    x.query?.concepts?.[item.code]===item.revision || related.some(h=>x.query?.hierarchy?.code===h.code&&x.query.hierarchy.revision===h.revision)))
  return [...related.map(h=>({name:'层级 '+h.body.name,revision:h.revision})),...uses]
}
function open(asset) {
  if(!detail.value)origin.value=document.activeElement
  skip.value=[]
  disable.value=false
  edit.value=asset
  draft.value=conceptDraft(asset)
}
function add(model='',field=''){
  draft.value.bindings.push({model,field,mode:'',space:'',grain:'',via:{model:'',from:'',to:''}})
}
function save(asset){
  props.act(async()=>{
    const removing=!!asset
    if(!removing && !confirmed.value)throw Error('请先核对并勾选映射确认项')
    const definition=removing?{code:asset.code,disabled:true}:conceptBody(draft.value)
    await metricRequest('pdt','/concepts',{confirmed:true,revision:asset?.revision||edit.value?.revision||0,definition})
    await props.reload()
    draft.value=edit.value=null
    disable.value=false
    detail.value=null
    if(!asset&&!filtered.value.some(item=>item.code===definition.code))search.value=kind.value=''
    await nextTick()
    const index=filtered.value.findIndex(item=>item.code===definition.code)
    if(index>=0)page.value=Math.floor(index/8)+1
  },asset?'映射已停用，请复核引用方':'映射已确认，可在指标查询和计算任务中使用')
}
</script>
<template>
 <section v-show="!draft&&!detail" class="catalog">
  <div class="toolbar">
   <input v-model="search" type="search" class="field" aria-label="搜索业务本体" placeholder="搜索概念、模型或字段">
   <select class="field" aria-label="筛选概念类型" v-model="kind" v-choice>
    <option value="">全部类型</option><option v-for="(label,k) in kinds" :key="k" :value="k">{{label}}</option>
   </select>
   <InfoTip text="用业务概念连接不同模型的字段。指标需先把对应字段加入可用维度。同名字段不会自动跨表关联。"/>
   <button v-if="mayEdit" type="button" class="primary ml-auto" :disabled="!models.length" @click="open(null)"><i class="fa-solid fa-plus" aria-hidden="true"></i>新建映射</button>
  </div>
  <div class="item cols" aria-hidden="true">
   <span>业务概念</span><span class="kind">类型</span><span>来源</span><span class="author">负责人</span><span>状态</span><span>操作</span>
  </div>
  <p v-if="!visible.length" class="text-slate-500 py-7 text-center">
   {{search||kind?'没有匹配的概念':!models.length?'请先在当前环境配置模型并申请字段权限。':'尚无可见映射。请先新建映射。'}}
   <button v-if="search||kind" type="button" class="op" @click="search=kind=''">清空筛选</button>
  </p>
  <div v-for="item in visible" :key="item.code" class="item">
   <div>
    <button type="button" class="concept-name" @click="inspect(item)">{{item.body.name}}</button>
    <small>{{item.code}}　v{{item.revision}}</small>
   </div>
   <span class="kind">{{kinds[item.body.kind]}}</span>
   <span v-tip="item.body.bindings.map(b=>b.model+'.'+b.field).join('、')">{{item.body.bindings.length}} 个字段</span>
   <span class="author">{{item.author}}</span>
   <span :class="{active:!item.body.disabled&&!item.partial}">{{item.body.disabled?'已停用':item.partial?'部分可见':'已确认'}}</span>
   <button v-if="owner(item)" type="button" class="op" @click="open(item)">{{item.body.disabled?'重新确认':'编辑'}}</button>
   <button v-else type="button" class="op" @click="inspect(item)">查看</button>
  </div>
  <div class="paging">
   <span class="mr-auto">共 {{filtered.length}} 个概念</span>
   <template v-if="pages>1">
    <button type="button" class="minor" :disabled="page===1" @click="page--">上一页</button>
    {{page}} / {{pages}}
    <button type="button" class="minor" :disabled="page>=pages" @click="page++">下一页</button>
   </template>
  </div>
 </section>
 <section v-if="detail&&!draft" class="concept-info">
  <div class="toolbar">
   <code>{{detail.code}} · v{{detail.revision}}</code>
   <span>{{kinds[detail.body.kind]}}</span><span>{{detail.author}}</span>
   <span>{{detail.body.disabled?'已停用':'已确认'}}</span>
   <button v-if="owner(detail)" type="button" class="minor ml-auto" @click="open(detail)">{{detail.body.disabled?'重新确认':'编辑'}}</button>
  </div>
  <p>{{detail.body.meaning}}</p>
  <strong>来源字段 · {{detail.body.space}}</strong>
  <p v-if="detail.partial" class="text-amber-800">仅显示已授权来源</p>
  <div v-for="b in detail.body.bindings" :key="b.model" class="binding">
   <code>{{b.model}}.{{b.field}}</code><span>{{b.space}}</span>
   <span v-if="b.grain">按{{periods[b.grain]}}</span>
   <span v-if="b.via">经 {{b.via.model}}（{{b.via.from}} → {{b.via.to}}）</span>
  </div>
  <details class="refs">
   <summary>引用明细（{{dependencies(detail).length}}）</summary>
   <p v-for="(d,i) in dependencies(detail)" :key="i">{{d.name}} v{{d.revision}}</p>
   <p v-if="!dependencies(detail).length">暂无可见引用</p>
  </details>
  <button v-if="owner(detail)&&!detail.body.disabled&&!disable" type="button" class="op-danger" @click="disable=true">停用</button>
  <div v-if="disable" class="toolbar text-amber-800">
   停用后，关联的层级、任务和 API 需重新配置。
   <button type="button" class="minor" @click="disable=false">取消</button>
   <button type="button" class="op-danger" @click="save(detail)">确认停用</button>
  </div>
 </section>
 <div v-else-if="draft" class="space-y-4 mapping">
  <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
   <label>概念名称<input v-model.trim="draft.name" class="field" placeholder="例 景区" maxlength="50"></label>
   <label>输出编码<input v-model.trim="draft.code" class="field" placeholder="scenic" maxlength="128" :disabled="!!edit"></label>
   <label>概念类型<select v-model="draft.kind" v-choice class="field" aria-label="概念类型">
    <option v-for="(label,k) in kinds" :key="k" :value="k">{{label}}</option>
   </select></label>
   <label>标准编码体系<input v-model.trim="draft.space" class="field" placeholder="例 景区统一码" maxlength="40"></label>
  </div>
  <label class="block">业务含义<textarea v-model.trim="draft.meaning" rows="2" class="field" placeholder="说明一个编码代表什么，以及适用的业务范围" maxlength="400"></textarea></label>
  <div class="flex flex-wrap items-center gap-2">
   <strong>来源字段</strong><InfoTip text="同一模型只能绑定一个字段。不同编码需通过一张对照表映射，每个来源码只能匹配一行。"/>
   <button type="button" class="minor ml-auto" :disabled="draft.bindings.length>=Math.min(32,models.length)" @click="add()">添加来源</button>
  </div>
  <div v-for="(b,i) in draft.bindings" :key="i" class="source-row space-y-3">
   <div class="grid gap-3 items-end" :class="draft.kind==='time'?'sm:grid-cols-2 lg:grid-cols-[1fr_1fr_1fr_7rem_auto]':'sm:grid-cols-[1fr_1fr_1fr_auto]'">
    <label class="min-w-0">模型<select v-choice v-model="b.model" class="field" :aria-label="'来源模型 '+(i+1)" @change="b.field='';b.mode='';b.grain=''">
     <option value="">选择模型</option>
     <option v-for="[name,k] in models" :key="k" :value="k" :disabled="draft.bindings.some((r,j)=>j!==i&&r.model===k)">{{name}} · {{k}}</option>
    </select></label>
    <label class="min-w-0">字段<select v-choice v-model="b.field" class="field" :aria-label="'来源字段 '+(i+1)" @change="b.mode='';b.grain=''">
     <option value="">选择字段</option><option v-for="k in modelFields[b.model]" :key="k">{{k}}</option>
    </select></label>
    <label class="min-w-0">编码关系<select v-choice v-model="b.mode" class="field" :aria-label="'编码关系 '+(i+1)">
     <option value="">请确认</option><option value="direct">同一编码</option><option value="map">通过对照表转换</option>
    </select></label>
    <label v-if="draft.kind==='time'" class="min-w-0">来源粒度
     <InfoTip text="选择该来源能提供的最细时间单位。多个来源按共同周期筛选与汇总。全部选原值时按原字段筛选。"/>
     <select v-choice v-model="b.grain" class="field" :aria-label="'来源粒度 '+(i+1)">
      <option value="">原值</option>
      <option v-for="(label,key) in periods" :key="key" :value="key">按{{label}}</option>
     </select>
    </label>
    <button type="button" class="op py-1" @click="draft.bindings.splice(i,1)">移除</button>
   </div>
   <div v-if="b.mode==='map'" class="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
    <label>来源编码体系<input class="field" v-model.trim="b.space" placeholder="例 POI 编码" maxlength="40"></label>
    <label>对照表<select v-choice v-model="b.via.model" class="field" aria-label="对照表" @change="b.via.from=b.via.to=''">
     <option value="">选择模型</option><option v-for="[name,k] in models" :key="k" :value="k">{{name}}</option>
    </select></label>
    <label v-for="[key,title] in [['from','来源码'],['to','标准码']]" :key="key">{{title}}
     <select v-choice v-model="b.via[key]" class="field" :aria-label="title">
      <option value="">选择字段</option><option v-for="k in modelFields[b.via.model]" :key="k">{{k}}</option>
     </select>
    </label>
   </div>
  </div>
  <details v-if="choices.length&&draft.bindings.length<32" class="refs">
   <summary>推荐来源（{{choices.length}}）<InfoTip text="每次显示前 5 项。选择「加入」并核对后保存。"/></summary>
   <div v-for="b in choices.slice(0,5)" :key="b.model+'.'+b.field" class="flex gap-2 items-center flex-wrap text-xs">
    <code class="break-all">{{b.model}}.{{b.field}}</code><span class="text-slate-500">{{b.reason}}</span>
    <button class="op ml-auto" type="button" @click="add(b.model,b.field)">加入</button>
    <button class="op-muted" type="button" @click="skip.push(b.model+'.'+b.field)">忽略</button>
   </div>
  </details>
  <p v-if="edit" class="text-amber-800 text-xs">保存新版本后，引用旧版本的层级、任务和接口需要重新确认。当前可见引用 {{dependencies(edit).length}} 项。</p>
  <div class="save-bar">
   <label class="flex gap-2 items-center mr-auto"><input type="checkbox" v-model="confirmed">已核对业务含义、来源字段和编码关系</label>
   <button type="button" class="minor" @click="back">取消</button>
   <button type="button" class="primary" :disabled="!confirmed" @click="save()">确认映射</button>
  </div>
 </div>
</template>

<style scoped>
.toolbar,.paging,.binding,.save-bar{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.catalog .toolbar{margin-bottom:16px}
.toolbar input{max-width:310px;flex:1;min-width:144px!important}
.toolbar select{width:122px}
.item{position:relative;display:grid;grid-template-columns:minmax(0,2.3fr) .9fr 1fr 1fr 1fr 72px;align-items:center;gap:12px;padding:12px 15px;border-bottom:1px solid var(--metric-line);color:#475672;overflow-wrap:anywhere}
.item.cols{background:#f5f7fb;border:none;border-radius:7px 7px 0 0;color:var(--metric-muted);font-size:12px;padding-block:10px}
.item:not(.cols):hover{background:#f8f9ff}
.item small{display:block;color:var(--metric-muted);font-size:11px}
.concept-name{display:block;font-weight:600;text-align:left;color:var(--metric-ink);margin-bottom:3px}
.concept-name::after{position:absolute;content:'';inset:0}
.item .op{justify-self:start;position:relative}
.item .active{color:var(--metric-ok)}
.paging{color:var(--metric-muted);font-size:12px;padding-top:14px}
.concept-info{display:grid;gap:14px;overflow-wrap:anywhere}
.concept-info .op-danger{justify-self:start}
.binding{background:var(--metric-surface);padding:13px;border-radius:7px;color:#475672}
.refs{font-size:12px;color:var(--metric-muted);padding:10px 0}
.refs summary{cursor:pointer;width:fit-content}
.refs summary:hover{color:var(--metric-accent)}
.refs p,.refs>div{padding-top:8px}
.mapping .field{margin-top:5px}
.source-row{border-bottom:1px solid var(--metric-line);padding-bottom:13px}
.save-bar{position:sticky;bottom:0;z-index:2;justify-content:flex-end;border-top:1px solid var(--metric-line);padding-top:15px;background:white}
@media(max-width:740px){
 .item{grid-template-columns:minmax(0,1fr) 65px 56px 54px;font-size:12px;padding:11px 5px;gap:6px}
 .item .author,.item .kind{display:none}
}
@media(max-width:460px){
 .item{grid-template-columns:minmax(0,1fr) 53px 50px}
 .item span:nth-child(3){display:none}
 .toolbar{gap:8px}
 .toolbar input{flex-basis:100%;max-width:none}
}
</style>
