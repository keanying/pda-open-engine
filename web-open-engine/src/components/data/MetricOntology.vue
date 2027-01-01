<!--
[INPUT]: 当前环境可见的模型字段、已登记指标、概念版本及引用它们的关系层级、任务与接口。
[OUTPUT]: 推荐候选字段，人工确认映射与各来源的时间粒度，展示变更影响。
[POS]: PDT 模型管理和共享指标共用。只读元数据，不展示业务行和密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {tables,specs} from '../../store/catalog.js'
import {identity,can,canModel,canField} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {candidates,conceptBody,conceptDraft,kinds,periods} from './ontology.js'

const props=defineProps({book:Object,act:Function,reload:Function})
const edit=ref(null),draft=ref(null),confirmed=ref(false),disable=ref(''),skip=ref([])
const search=ref(''),page=ref(1)
const models=tables.filter(([,code])=>canModel(code))
const modelFields=Object.fromEntries(models.map(([,code])=>[code,(specs[code]?.fields||[]).map(([f])=>f).filter(f=>canField(code,f))]))
const mayEdit=can('develop')&&can('query')
const owner=item=>!item.partial&&mayEdit&&(item.owner===identity.user.id||can('system'))
const choices=computed(()=>candidates(modelFields,props.book.metrics,draft.value).filter(b=>!skip.value.includes(b.model+'.'+b.field)))
const filtered=computed(()=>props.book.concepts.filter(({body:d})=>
 [d.name,d.code,d.meaning,d.space,...d.bindings.map(b=>b.model+'.'+b.field)].join(' ').toLowerCase().includes(search.value.trim().toLowerCase())))
const pages=computed(()=>Math.max(1,Math.ceil(filtered.value.length/5)))
const visible=computed(()=>filtered.value.slice((page.value-1)*5,page.value*5))
watch(search,()=>{page.value=1})
watch(draft,()=>{confirmed.value=false},{deep:true})
function dependencies(item) {
  const related=(props.book.hierarchies||[]).filter(h=>!h.body.disabled&&h.body.levels.some(l=>l.code===item.code&&l.revision===item.revision))
  const uses=[...props.book.jobs,...props.book.services].filter(x=>!x.disabled && (
    x.query?.concepts?.[item.code]===item.revision || related.some(h=>x.query?.hierarchy?.code===h.code&&x.query.hierarchy.revision===h.revision)))
  return [...related.map(h=>({name:'层级 '+h.body.name,revision:h.revision})),...uses]
}
function open(asset) {
  skip.value=[]
  disable.value=''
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
    disable.value=''
    search.value=''
  },asset?'映射已停用，请复核引用方':'映射已确认，可在指标查询和计算任务中使用')
}
</script>
<template>
 <div v-if="!draft" class="space-y-3">
  <div class="flex flex-wrap items-center gap-2">
   <strong>业务本体</strong>
   <InfoTip text="用一个业务概念连接不同模型中的字段。指标需先把对应字段加入可用维度。同名字段不会自动跨表关联。"/>
   <input v-model="search" type="search" class="field !w-60 max-w-full ml-auto" aria-label="搜索业务本体" placeholder="概念、模型或字段">
   <button v-if="mayEdit" type="button" class="primary" :disabled="!models.length" @click="open(null)">新建映射</button>
  </div>
  <p v-if="!visible.length" class="bg-slate-50 rounded-lg text-slate-500 px-4 py-7 text-center">
   {{search?'没有匹配的概念':!models.length?'请先在当前环境配置模型并申请字段权限。':'尚无可见映射。可将不同来源的门店编码绑定到同一个门店概念。'}}
  </p>
  <article v-for="item in visible" :key="item.code" class="rounded-lg border border-slate-200 p-4 space-y-3 break-words">
   <div class="flex gap-2 items-center flex-wrap">
    <span class="pill">{{kinds[item.body.kind]}}</span>
    <strong>{{item.body.name}}</strong><code class="text-xs text-slate-500">{{item.code}} · v{{item.revision}}</code>
    <span class="text-xs" :class="item.body.disabled?'text-slate-500':'text-emerald-700'">{{item.body.disabled?'已停用':'已确认'}}</span>
    <span v-if="item.partial" class="text-xs text-slate-500">仅显示已授权来源</span>
    <span class="ml-auto text-slate-500 text-xs">{{item.author}}</span>
    <button v-if="owner(item)" type="button" class="op" @click="open(item)">{{item.body.disabled?'重新确认':'编辑'}}</button>
    <button v-if="owner(item)&&!item.body.disabled" type="button" class="op-danger" @click="disable=item.code">停用</button>
   </div>
   <p>{{item.body.meaning}}</p>
   <div class="bg-slate-50 rounded-md divide-y divide-slate-100 px-3">
    <div v-for="b in item.body.bindings" :key="b.model" class="flex flex-wrap gap-x-3 gap-y-1 py-2 items-center">
     <code class="text-xs break-all">{{b.model}}.{{b.field}}</code>
     <span class="text-slate-500 text-xs">{{b.space}}</span>
     <span v-if="b.grain" class="pill">按{{periods[b.grain]}}</span>
     <span v-if="b.via" class="text-xs">→ {{b.via.model}}（{{b.via.from}} → {{b.via.to}}）</span>
     <span class="ml-auto text-brand-600 text-xs">→ {{item.body.name}} · {{item.body.space}}</span>
    </div>
   </div>
   <p class="text-xs text-slate-500">可见引用 · {{dependencies(item).map(d=>d.name+' v'+d.revision).join('、')||'暂无'}}</p>
   <div v-if="disable===item.code" class="flex flex-wrap items-center gap-3 text-amber-800">
    停用后关联的层级、任务和 API 需要重新配置。
    <button type="button" class="minor" @click="disable=''">取消</button>
    <button type="button" class="op-danger" @click="save(item)">确认停用</button>
   </div>
  </article>
  <div v-if="pages>1" class="flex justify-end items-center gap-2">
   <button type="button" class="minor" :disabled="page===1" @click="page--">上一页</button>
   {{page}} / {{pages}}
   <button type="button" class="minor" :disabled="page>=pages" @click="page++">下一页</button>
  </div>
 </div>
 <div v-else class="space-y-4">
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
  <div v-for="(b,i) in draft.bindings" :key="i" class="space-y-3 bg-slate-50 rounded-lg p-3">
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
  <div v-if="choices.length&&draft.bindings.length<32" class="space-y-1">
   <p class="text-xs text-slate-500">候选字段 · 仅在加入并确认后生效</p>
   <div v-for="b in choices.slice(0,5)" :key="b.model+'.'+b.field" class="flex gap-2 items-center flex-wrap text-xs">
    <code class="break-all">{{b.model}}.{{b.field}}</code><span class="text-slate-500">{{b.reason}}</span>
    <button class="op ml-auto" type="button" @click="add(b.model,b.field)">加入</button>
    <button class="op-muted" type="button" @click="skip.push(b.model+'.'+b.field)">忽略</button>
   </div>
  </div>
  <p v-if="edit" class="text-amber-800 text-xs">保存新版本后，引用旧版本的层级、任务和接口需要重新确认。当前可见引用 {{dependencies(edit).length}} 项。</p>
  <div class="border-t border-slate-100 pt-3 flex flex-wrap gap-3 items-center">
   <label class="flex gap-2 items-center mr-auto"><input type="checkbox" v-model="confirmed">已核对业务含义、来源字段和编码关系</label>
   <button type="button" class="minor" @click="draft=null">取消</button>
   <button type="button" class="primary" :disabled="!confirmed" @click="save()">确认映射</button>
  </div>
 </div>
</template>
