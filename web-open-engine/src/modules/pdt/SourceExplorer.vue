<!--
[INPUT]: source 指定初始数据源。mock/catalog 提供模型、授权字段与引用。CodeBlock 和 CopyButton 展示并复制 DDL。v-choice 选择数据源和数据模型。
[OUTPUT]: 选择数据源或模型后先展示数据阅览。仅在字段类型齐全时提供 DDL。可查看下游依赖和标签。
[POS]: 数据源管理页的浏览弹窗。查看详情时 suspended 只收起弹窗，保留当前选择。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeBlock from '../../components/editor/CodeBlock.vue'
import CopyButton from '../../components/data/CopyButton.vue'
import {ref,computed,watch} from 'vue'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {sourceTables,sourceRefs,modelServices,modelSpec,modelRow,tagsOf,tagValues,M,UNASSIGNED} from '../../mock/catalog'
import TagEditor from './TagEditor.vue'
const props=defineProps({source:String,fresh:Boolean,suspended:Boolean})
const emit=defineEmits(['close','open-model','open-tag','go'])
const dialog=ref()
const sources=computed(()=>list('sources',resources.sources.seed))
const current=ref(props.source),model=ref(''),tab=ref('data')
const row=computed(()=>sources.value.find(r=>r.values[0]===current.value)?.values||[])
const tables=computed(()=>sourceTables(current.value))
const modelled=computed(()=>tables.value.filter(t=>t.model))
const refs=computed(()=>sourceRefs(current.value))
const modelCount=s=>sourceTables(s).filter(t=>t.model).length
function selectModel(name){
 model.value=name
 tab.value='data'
}
watch(current,()=>selectModel(modelled.value[0]?.model||''),{immediate:true})
// 模型内容
const mrow=computed(()=>modelRow(model.value)?.values||[])
const spec=computed(()=>modelSpec(model.value))
const tags=computed(()=>tagsOf(model.value))
const tagCols=computed(()=>tags.value.map(t=>({name:t.values[0],values:tagValues(t.values[0],model.value)})).filter(t=>t.values))
const ddl=computed(()=>{
 const f=spec.value.fields.filter(x=>x.change!=='已删除')
 if(!f.length||f.some(x=>!x.type))return ''
 const w=Math.max(...f.map(x=>x.field.length),4)
 return `CREATE TABLE ${mrow.value[M.table]} (\n`+f.map((x,i)=>`  ${x.field.padEnd(w)} ${String(x.type).toUpperCase()} COMMENT '${x.cn}'${i<f.length-1?',':''}`).join('\n')+`\n) COMMENT='${model.value}';`
})
const downstream=computed(()=>[
 ...tags.value.map(t=>({kind:'标签',name:t.values[0],detail:t.values[2]+'标签 · '+t.values[6]})),
 ...modelServices(model.value)
])
const icon={标签:'fa-tag text-brand-500',API:'fa-plug text-emerald-600',查询方案:'fa-magnifying-glass-chart text-amber-500',模型:'fa-table text-sky-500'}
function follow(d){if(d.kind==='标签')emit('open-tag',d.name);else if(d.kind==='模型')emit('open-model',d.name);else emit('go',d.page)}
const editor=ref(null)
watch(dialog,el=>el?.showModal(),{flush:'post'})
const tabs=computed(()=>[
 ['data','数据阅览'],
 ['ddl','DDL'],
 ['down','下游依赖 '+downstream.value.length],
 ['tags','标签 '+tags.value.length]
])
</script>
<template>
<dialog v-if="!suspended" ref="dialog" class="semi-modal work-modal" aria-label="数据源浏览" @close="emit('close')" @click.stop>
 <div class="work-body">
  <header class="semi-modal-h !pb-3">
   <h2 tabindex="-1" autofocus>{{fresh?'数据源已添加':'数据源浏览'}}</h2>
   <InfoTip :text="(fresh?'同步已配置的模型后，表会出现在这里。':'')+'选择模型后默认打开「数据阅览」。点击其他页签查看 DDL、下游依赖或标签。'"/>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="grid grid-cols-2 shrink-0 gap-3 px-4 pb-2 text-xs text-slate-500 lg:hidden">
   <label>数据源
    <select v-choice v-model="current" class="field" aria-label="选择数据源">
     <option v-for="s in sources" :key="s.id" :value="s.values[0]">{{s.values[0]}} · {{s.values[1]}} · {{s.values[4]}}</option>
    </select>
   </label>
   <label>数据模型 {{modelled.length}}
    <select v-choice :value="model" @change="selectModel($event.target.value)" :disabled="!modelled.length" class="field" aria-label="选择数据模型">
     <option v-if="!modelled.length" value="">暂无模型</option>
     <option v-for="t in modelled" :key="t.table" :value="t.model">{{t.model}} · {{t.table}}</option>
    </select>
   </label>
  </div>
  <div class="src-x flex-1 min-h-[18rem] grid grid-cols-1 lg:grid-cols-[13rem_14rem_minmax(0,1fr)] grid-rows-1 border-t border-slate-100">
   <!-- 数据源 -->
   <nav class="hidden lg:block min-h-0 overflow-y-auto border-r border-slate-100 p-2" aria-label="数据源">
    <button v-for="s in sources" :key="s.id" class="src-item" :class="{on:current===s.values[0]}" :aria-current="current===s.values[0]?'true':undefined" @click="current=s.values[0]">
     <span class="src-ico" :class="s.values[4]==='异常'?'bg-rose-50 text-rose-500':'bg-slate-800 text-white'"><i aria-hidden="true" class="fa-solid fa-database"></i></span>
     <span class="min-w-0 flex-1"><b class="flex items-center gap-1.5 truncate text-sm font-medium">{{s.values[0]}}<span v-if="fresh&&s.values[0]===source" class="pill !text-10 !bg-emerald-50 !text-emerald-600">新增</span></b><small class="block truncate text-11 text-slate-400">{{s.values[1]}} · 模型 {{modelCount(s.values[0])}}</small></span>
     <i v-if="s.values[4]==='异常'" aria-hidden="true" class="fa-solid fa-circle-exclamation text-rose-500 text-xs" title="连接异常"></i>
    </button>
   </nav>
   <!-- 数据模型 -->
   <nav aria-label="数据模型" class="hidden lg:block min-h-0 overflow-y-auto border-r border-slate-100 p-2">
    <p class="px-2 pt-1 pb-2 text-11 text-slate-400">数据模型 {{modelled.length}}<template v-if="tables.length>modelled.length"> · 未建模表 {{tables.length-modelled.length}}</template></p>
    <button v-for="t in modelled" :key="t.table" class="src-item" :class="{on:model===t.model}" :aria-current="model===t.model?'true':undefined" @click="selectModel(t.model)">
     <i aria-hidden="true" class="fa-solid fa-table text-sky-500 w-4"></i>
     <span class="min-w-0 flex-1"><b class="block truncate text-sm font-medium" :class="{'line-through text-slate-400':t.src==='来源已删除'}">{{t.model}}</b><code class="block truncate text-11 text-slate-400">{{t.table}}</code></span>
     <span v-if="tagsOf(t.model).length" class="cat-tag"><i aria-hidden="true" class="fa-solid fa-tag"></i>{{tagsOf(t.model).length}}</span>
    </button>
    <EmptyState v-if="!modelled.length" :text="tables.length?'表还没有建模':'暂无可见表'" :hint="tables.length?'到模型管理把表划分到数据域':'请检查当前环境的模型目录与权限，再到模型管理同步'"/>
   </nav>
   <!-- 模型内容 -->
   <section class="min-h-0 min-w-0 flex flex-col p-3 sm:p-4">
    <template v-if="model">
     <div class="flex flex-wrap items-start gap-2 mb-2">
      <div class="min-w-0 flex-1"><h3 class="font-semibold">{{model}}</h3><p class="text-xs text-slate-500"><code>{{mrow[M.table]}}</code> · {{mrow[M.level]}} · {{mrow[M.domain]||UNASSIGNED}}</p></div>
      <button class="minor !h-7" @click="emit('open-model',model)">模型详情</button>
     </div>
     <div class="semi-tabs shrink-0 mb-2" role="tablist" aria-label="模型内容">
      <button v-for="[k,label] in tabs" :id="'src-tab-'+k" :key="k" role="tab" aria-controls="src-panel" :aria-selected="tab===k" :class="{on:tab===k}" @click="tab=k">{{label}}</button>
     </div>
     <div id="src-panel" :key="model+'-'+tab" role="tabpanel" :aria-labelledby="'src-tab-'+tab" class="flex-1 min-h-0 overflow-auto" tabindex="0">
      <table v-if="tab==='data'" id="src-data" class="semi-table w-full text-sm" :aria-label="model+'数据阅览'">
       <thead class="sticky top-0"><tr>
        <th v-for="f in spec.fields" :key="f.field" scope="col" class="text-left whitespace-nowrap">{{f.cn}}<code class="block text-10 font-normal text-slate-400">{{f.field}}</code></th>
        <th v-for="t in tagCols" :key="t.name" scope="col" class="tag-col text-left whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-tag text-10 mr-1"></i>{{t.name}}</th>
       </tr></thead>
       <tbody><tr v-if="!spec.rows.length"><td :colspan="spec.fields.length+tagCols.length||1" class="py-5 text-center text-slate-500">暂无可预览的数据</td></tr><tr v-for="(r,i) in spec.rows" :key="i">
        <td v-for="(v,j) in r" :key="j" class="whitespace-nowrap">{{v===''||v==null?'—':v}}</td>
        <td v-for="t in tagCols" :key="t.name" class="tag-col whitespace-nowrap text-right tabular-nums">{{t.values[i]}}</td>
       </tr></tbody>
      </table>
      <div v-else-if="tab==='ddl'" id="src-ddl" class="flex flex-col gap-1">
       <template v-if="ddl">
        <CopyButton class="minor !h-7 self-end" hint="复制建表语句（DDL）" label="复制" :text="ddl"/>
        <CodeBlock class="sql-block" :text="ddl"/>
       </template>
       <EmptyState v-else text="暂无建表语句" hint="当前目录缺少完整的字段类型。"/>
      </div>
      <div v-else-if="tab==='down'">
       <div v-if="downstream.length" class="rounded-lg border border-slate-100 divide-y divide-slate-100">
        <button v-for="d in downstream" :key="d.kind+d.name" class="flex w-full items-center gap-3 px-3 py-2 text-left hover:bg-slate-50" @click="follow(d)">
         <i aria-hidden="true" class="fa-solid w-4" :class="icon[d.kind]"></i><span class="min-w-0 flex-1"><b class="text-sm font-medium">{{d.name}}</b><span class="block truncate text-xs text-slate-500">{{d.detail}}</span></span><span class="pill">{{d.kind}}</span>
        </button>
       </div>
       <EmptyState v-else text="还没有下游依赖" hint="基于这个模型建标签、API 或查询后会出现在这里"/>
      </div>
      <div v-else>
       <div class="flex items-center mb-2"><span class="text-xs text-slate-500 mr-auto">「{{model}}」的标签</span><button class="primary !h-7" @click="editor={model}"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button></div>
       <table v-if="tags.length" class="semi-table w-full text-sm">
        <thead><tr><th class="text-left">标签</th><th class="text-left">类型</th><th class="text-left">口径</th><th class="text-left">状态</th></tr></thead>
        <tbody><tr v-for="t in tags" :key="t.id"><td><button class="cell-link" @click="emit('open-tag',t.values[0])">{{t.values[0]}}</button><code class="block text-11 text-slate-400">{{t.values[1]}}</code></td><td><span class="pill">{{t.values[2]}}</span></td><td class="max-w-[16rem] truncate" :title="t.values[5]">{{t.values[5]}}</td><td class="whitespace-nowrap"><StatusTag :text="t.values[6]"/></td></tr></tbody>
       </table>
       <EmptyState v-else text="还没有标签" hint="点击「新建标签」，为当前模型定义标签"/>
      </div>
     </div>
    </template>
    <template v-else>
     <h3 class="font-semibold">{{current}}</h3>
     <p class="text-xs text-slate-500 mt-0.5">{{row[1]}} · <code>{{row[2]}} / {{row[3]}}</code> · 连接{{row[4]}} · 创建人 {{row[6]}} · {{row[7]}}</p>
     <h4 class="drawer-h mt-4">被引用 · {{refs.length}} 处</h4>
     <div v-if="refs.length" class="rounded-lg border border-slate-100 divide-y divide-slate-100 overflow-y-auto">
      <button v-for="r in refs" :key="r.kind+r.name" class="flex w-full items-center gap-3 px-3 py-2 text-left hover:bg-slate-50" @click="follow(r)"><i aria-hidden="true" class="fa-solid w-4" :class="icon[r.kind]"></i><span class="min-w-0 flex-1"><b class="text-sm font-medium">{{r.name}}</b><span class="block truncate text-xs text-slate-500">{{r.detail}}</span></span><span class="pill">{{r.kind}}</span></button>
     </div>
     <EmptyState v-else text="还没有被引用" hint="把这个数据源的表划分到数据域后，即可基于它建模型和标签"/>
    </template>
   </section>
  </div>
 </div>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</dialog>
</template>
