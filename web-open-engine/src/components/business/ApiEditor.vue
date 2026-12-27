<!--
[INPUT]: row 编辑的 API 行（不传为新建），preset 新建时的预设（来源类型、引用资产、目录）；mock/apiService 的规格、默认参数与预览；mock/catalog 的模型、字段与标签；store/workspace 的 API 目录。
[OUTPUT]: 新建 / 编辑 API 弹窗（Semi Modal，三个页签逐步填写）：
 ① 数据来源：数据标签（不同模型的标签组合成一个 API，非主模型的标签配置关联键）| 数据模型（单模型，或可视化添加多个模型关联）| 自定义 SQL（开发者写 SQL，:参数名 为占位符，可一键识别参数）；
 ② 请求参数：GET 为标准参数、POST 为 JSON（可用 array / object 复杂参数）；默认带 apiId，开启分页时带 page（默认 1）/ pageSize（默认 50）；业务参数设类型（number / string / bool）、是否可为空、映射字段与运算符；
 ③ 返回与分页：分页开关、返回字段，按标准输出结构 {traceId, code, msg, schemaVersion, data, page, pageSize} 预览。
 保存为草稿或保存并上线。
[POS]: PDD API 目录的新建 / 编辑入口；其他页面的「创建 API」经 startFlow 进到这里。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,reactive,computed,onMounted,watch} from 'vue'
import SqlEditor from './SqlEditor.vue'
import {apiSpecOf,fieldsOf,saveApi,newApiId,DEFAULT_PARAMS,PARAM_TYPES,previewEnvelope} from '../../mock/apiService'
import {models,modelSpec,tags,M} from '../../mock/catalog'
import {apiDirs} from '../../store/workspace'
const props=defineProps({row:Object,preset:Object})
const emit=defineEmits(['close','saved'])
const dialog=ref()
const editing=!!props.row
const old=props.row?apiSpecOf(props.row):null
const pool=computed(()=>models().filter(m=>m.values[M.domain]&&m.values[M.assign]!=='待确认'&&m.values[M.src]!=='已归档').map(m=>m.values[0]))
const tagPool=computed(()=>tags().filter(t=>pool.value.includes(t.values[3])))
const presetKind=props.preset?.kind||'tag'
const form=reactive({
 name:props.row?.values[0]||(props.preset?.asset?props.preset.asset+'接口':''),
 path:props.row?.values[1]||'/api/v1/',
 method:props.row?.values[2]||'POST',
 dir:props.preset?.dir??apiDirs.map[props.row?.values[0]]??'',
 kind:old?.source.kind||presetKind,
 tags:old?.source.tags?[...old.source.tags]:props.preset?.kind==='tag'&&tags().some(t=>t.values[0]===props.preset.asset)?[props.preset.asset]:[],
 models:old?.source.models?[...old.source.models]:[props.preset?.kind==='model'&&pool.value.includes(props.preset.asset)?props.preset.asset:pool.value[0]],
 joins:old?.source.joins?old.source.joins.map(j=>({...j})):[],
 sql:old?.source.sql||props.preset?.sql||"SELECT store_id, SUM(pay_amt) AS pay_amt_sum\nFROM dwd_order_detail\nWHERE store_id = :storeId\nGROUP BY store_id",
 params:old?old.params.map(p=>({...p})):[],
 paging:old?old.paging:true,
 fields:null,
})
const tab=ref('source')
const TABS=[['source','① 数据来源'],['params','② 请求参数'],['response','③ 返回与分页']]
const KINDS=[['tag','数据标签','fa-tags','不同模型的标签组合成一个 API'],['model','数据模型','fa-table','单模型，或多个模型关联'],['sql','自定义 SQL','fa-code','开发者写 SQL 作为逻辑']]
// 标签来源：主模型取第一个选中标签所在的模型；其他模型的标签要配关联键
const tagModel=t=>tags().find(x=>x.values[0]===t)?.values[3]
const tagModels=computed(()=>[...new Set(form.tags.map(tagModel).filter(Boolean))])
watch(()=>[form.kind,tagModels.value.join()],()=>{
 if(form.kind!=='tag')return
 form.models=tagModels.value.length?[tagModels.value[0]]:form.models
 const others=tagModels.value.slice(1)
 form.joins=others.map(m=>form.joins.find(j=>j.model===m)||guessJoin(form.models[0],m))
})
const fieldsOfModel=m=>m?modelSpec(m).fields.filter(f=>f.change!=='已删除'):[]
function guessJoin(main,m){const a=fieldsOfModel(main).map(f=>f.field),b=fieldsOfModel(m).map(f=>f.field);const k=a.find(f=>b.includes(f)&&/_id$/.test(f))||a.find(f=>b.includes(f))||'';return {model:m,left:k,right:k}}
function addJoin(){const m=pool.value.find(x=>x!==form.models[0]&&!form.joins.some(j=>j.model===x));if(m)form.joins.push(guessJoin(form.models[0],m))}
const source=computed(()=>form.kind==='sql'?{kind:'sql',sql:form.sql}:{kind:form.kind,models:[form.models[0]],joins:form.joins.filter(j=>j.model&&j.left&&j.right),...(form.kind==='tag'?{tags:[...form.tags]}:{})})
const allFields=computed(()=>fieldsOf(source.value))
// 返回字段：默认全选，改来源后重置
watch(()=>JSON.stringify(source.value),()=>{form.fields=null})
const chosen=computed(()=>form.fields??allFields.value.map(f=>f.name))
// 参数可映射的字段（SQL 来源用占位符，不需要映射）
const mapFields=computed(()=>form.kind==='sql'?[]:[...fieldsOfModel(form.models[0]),...form.joins.flatMap(j=>fieldsOfModel(j.model))].map(f=>f.field).filter((f,i,a)=>a.indexOf(f)===i))
const types=computed(()=>form.method==='POST'?[...PARAM_TYPES,'array','object']:PARAM_TYPES)
// 参数名与字段同名（驼峰转下划线）时自动映射
const snake=n=>n.replace(/[A-Z]/g,c=>'_'+c.toLowerCase())
function autoMap(p){const f=snake(p.name.trim());if(mapFields.value.includes(f))p.field=f}
function addParam(){form.params.push({name:'',type:'string',nullable:true,desc:'',field:mapFields.value[0]||'',op:'='})}
function sqlParams(){const names=[...new Set([...(form.sql.replace(/'[^']*'/g,'').matchAll(/:(\w+)/g))].map(m=>m[1]))];for(const n of names)if(!form.params.some(p=>p.name===n))form.params.push({name:n,type:/amt|cnt|num|size|count/i.test(n)?'number':'string',nullable:true,desc:''})}
watch(()=>form.method,m=>{if(m==='GET')form.params.forEach(p=>{if(['array','object'].includes(p.type))p.type='string'})})
const fixed=computed(()=>DEFAULT_PARAMS.filter(p=>!p.paging||form.paging))
const spec=computed(()=>({id:old?.id||draftId,method:form.method,source:source.value,params:form.params.filter(p=>p.name.trim()).map(p=>({...p,name:p.name.trim()})),paging:form.paging,fields:allFields.value.filter(f=>chosen.value.includes(f.name))}))
const draftId=newApiId()
const preview=computed(()=>{try{return JSON.stringify(previewEnvelope(spec.value),null,2)}catch(e){return '// '+e.message}})
const error=computed(()=>{
 if(!form.name.trim())return '请填写 API 名称'
 if(!/^\/api\/v\d+\/[\w\-/]+$/.test(form.path.trim()))return '路径格式如 /api/v1/sales/summary'
 if(form.kind==='tag'&&!form.tags.length)return '请至少选择一个标签'
 if(form.kind!=='sql'&&!form.models[0])return '请选择数据模型'
 if(form.joins.some(j=>!j.left||!j.right))return '请为关联的模型选择关联键'
 if(form.kind==='sql'&&!/^\s*(--[^\n]*\n\s*)*(select|with)\b/i.test(form.sql))return 'SQL 须为只读查询（SELECT / WITH）'
 const names=spec.value.params.map(p=>p.name)
 if(names.some(n=>!/^[A-Za-z_]\w*$/.test(n)))return '参数名只能用字母、数字和下划线，且不能以数字开头'
 if(new Set(names).size!==names.length||names.some(n=>DEFAULT_PARAMS.some(d=>d.name===n)))return '参数名重复，或与默认参数 apiId / page / pageSize 重名'
 if(!chosen.value.length)return '请至少返回一个字段'
 return ''
})
const tried=ref(false)
function submit(status){
 tried.value=true
 if(error.value)return
 const row=saveApi({name:form.name.trim(),path:form.path.trim(),method:form.method,spec:spec.value,status},props.row?.id)
 if(form.dir)apiDirs.map[row.values[0]]=form.dir;else delete apiDirs.map[row.values[0]]
 emit('saved',row);dialog.value.close()
}
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal w-[1080px]" :aria-label="editing?'编辑 API':'新建 API'" @close="emit('close')" @click.stop>
 <form class="flex flex-col h-[min(720px,90dvh)]" @submit.prevent="submit('已发布')">
  <header class="semi-modal-h !pb-3">
   <h2>{{editing?'编辑 API':'新建 API'}}</h2>
   <span class="pill font-mono !bg-slate-100 !text-slate-600">{{old?.id||draftId}}</span>
   <span class="text-xs text-slate-500">选择数据来源、配置请求参数和返回，标准输出结构统一</span>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="px-6 grid gap-3 sm:grid-cols-[minmax(0,1.2fr)_minmax(0,1.4fr)_auto_minmax(0,1fr)] items-end">
   <label class="text-sm">API 名称<span class="text-rose-500">*</span><input v-model="form.name" class="field" placeholder="如 门店销售汇总" aria-label="API 名称"></label>
   <label class="text-sm">路径<span class="text-rose-500">*</span><input v-model="form.path" class="field font-mono" placeholder="/api/v1/sales/summary" aria-label="路径"></label>
   <div class="text-sm"><span class="block">方法</span><div class="seg mt-1" role="radiogroup" aria-label="请求方法"><button v-for="m in ['GET','POST']" :key="m" type="button" role="radio" :aria-checked="form.method===m" :class="{on:form.method===m}" @click="form.method=m">{{m}}</button></div></div>
   <label class="text-sm">目录<select v-model="form.dir" class="field" aria-label="目录"><option value="">未分组</option><option v-for="d in apiDirs.list" :key="d" :value="d">{{d.replaceAll('/',' › ')}}</option></select></label>
  </div>
  <div class="semi-tabs mx-6 mt-3" role="tablist" aria-label="API 配置"><button v-for="[k,l] in TABS" :key="k" type="button" role="tab" :aria-selected="tab===k" :class="{on:tab===k}" @click="tab=k">{{l}}</button></div>
  <div class="flex-1 min-h-0 overflow-y-auto px-6 py-4">
   <!-- ① 数据来源 -->
   <div v-if="tab==='source'" id="api-source" class="space-y-4">
    <div class="grid gap-2 sm:grid-cols-3" role="radiogroup" aria-label="数据来源">
     <button v-for="[k,l,ic,d] in KINDS" :key="k" type="button" role="radio" :aria-checked="form.kind===k" class="way-card" :class="{'!border-brand-400 !bg-brand-50/60':form.kind===k}" @click="form.kind=k">
      <span class="way-ico"><i aria-hidden="true" class="fa-solid" :class="ic"></i></span><span class="min-w-0"><b class="block text-sm">{{l}}</b><small class="block text-xs text-slate-500">{{d}}</small></span>
     </button>
    </div>
    <template v-if="form.kind==='tag'">
     <div class="text-sm">选择标签<span class="text-xs text-slate-400 ml-2">可跨模型组合；第一个标签所在的模型为主模型</span></div>
     <div class="grid gap-x-4 gap-y-1 sm:grid-cols-2 lg:grid-cols-3 max-h-48 overflow-y-auto rounded-lg border border-slate-100 p-2">
      <label v-for="t in tagPool" :key="t.id" class="flex items-center gap-2 px-2 py-1 rounded hover:bg-slate-50 text-sm"><input v-model="form.tags" type="checkbox" :value="t.values[0]"><span class="truncate">{{t.values[0]}}</span><small class="ml-auto text-11 text-slate-400 truncate">{{t.values[3]}}</small></label>
     </div>
     <div v-if="form.joins.length" class="space-y-2">
      <div class="text-sm">关联键<span class="text-xs text-slate-400 ml-2">其他模型的标签按关联键对齐到主模型「{{form.models[0]}}」</span></div>
      <div v-for="j in form.joins" :key="j.model" class="flex flex-wrap items-center gap-2 text-sm"><b class="w-32 truncate">{{j.model}}</b><select v-model="j.left" class="field !mt-0 w-40" :aria-label="j.model+' 主模型关联键'"><option v-for="f in fieldsOfModel(form.models[0])" :key="f.field" :value="f.field">{{f.field}}</option></select><span class="text-slate-400">=</span><select v-model="j.right" class="field !mt-0 w-40" :aria-label="j.model+' 关联键'"><option v-for="f in fieldsOfModel(j.model)" :key="f.field" :value="f.field">{{f.field}}</option></select></div>
     </div>
    </template>
    <template v-else-if="form.kind==='model'">
     <label class="block text-sm">主模型<select v-model="form.models[0]" class="field max-w-md" aria-label="主模型"><option v-for="m in pool" :key="m">{{m}}</option></select></label>
     <div class="space-y-2">
      <div class="flex items-center gap-2 text-sm">关联模型<span class="text-xs text-slate-400">按关联键左关联，关联模型的字段补到每一行</span><button type="button" class="op ml-auto text-xs" @click="addJoin"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加关联</button></div>
      <div v-for="(j,i) in form.joins" :key="i" class="join-row flex flex-wrap items-center gap-2 text-sm">
       <span class="pill">LEFT JOIN</span>
       <select v-model="j.model" class="field !mt-0 w-40" :aria-label="'关联模型 '+(i+1)" @change="Object.assign(j,guessJoin(form.models[0],j.model))"><option v-for="m in pool.filter(x=>x!==form.models[0])" :key="m">{{m}}</option></select>
       <span class="text-slate-400">ON</span>
       <select v-model="j.left" class="field !mt-0 w-36" :aria-label="'主模型关联键 '+(i+1)"><option v-for="f in fieldsOfModel(form.models[0])" :key="f.field" :value="f.field">{{f.field}}</option></select>
       <span class="text-slate-400">=</span>
       <select v-model="j.right" class="field !mt-0 w-36" :aria-label="'关联模型关联键 '+(i+1)"><option v-for="f in fieldsOfModel(j.model)" :key="f.field" :value="f.field">{{f.field}}</option></select>
       <button type="button" class="op-icon" :aria-label="'删除关联 '+(i+1)" @click="form.joins.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button>
      </div>
      <p v-if="!form.joins.length" class="text-xs text-slate-400">只用主模型</p>
     </div>
    </template>
    <template v-else>
     <div class="flex items-center gap-2 text-sm">查询 SQL<span class="text-xs text-slate-400">用 <code>:参数名</code> 作占位符，参数为空且允许为空时自动去掉该条件</span><button type="button" class="op ml-auto text-xs" @click="sqlParams">识别参数</button></div>
     <div class="h-56"><SqlEditor v-model="form.sql" label="API 查询 SQL"/></div>
    </template>
   </div>
   <!-- ② 请求参数 -->
   <div v-else-if="tab==='params'" id="api-params" class="space-y-3">
    <p class="text-xs text-slate-500"><span class="pill font-mono mr-1">{{form.method}}</span>{{form.method==='GET'?'参数放在查询字符串，标准参数类型 number / string / bool':'参数放在 JSON 请求体，支持 array / object 等复杂结构'}}；不可为空的参数会校验 null 和空字符串，不通过返回 4001。</p>
    <table class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">参数名</th><th class="text-left">类型</th><th class="text-left">可为空</th><th v-if="form.kind!=='sql'" class="text-left">映射字段</th><th class="text-left">说明</th><th></th></tr></thead>
     <tbody>
      <tr v-for="p in fixed" :key="p.name" class="text-slate-500"><td class="font-mono">{{p.name}}<span class="pill ml-1 !text-10">默认</span></td><td class="font-mono">{{p.type}}</td><td>{{p.nullable?'是':'否'}}</td><td v-if="form.kind!=='sql'">—</td><td>{{p.desc}}</td><td></td></tr>
      <tr v-for="(p,i) in form.params" :key="i">
       <td><input v-model="p.name" class="field !mt-0 font-mono w-32" placeholder="storeId" :aria-label="'参数名 '+(i+1)" @change="autoMap(p)"></td>
       <td><select v-model="p.type" class="field !mt-0 w-28 font-mono" :aria-label="'参数类型 '+(i+1)"><option v-for="t in types" :key="t">{{t}}</option></select></td>
       <td><label class="switch"><input v-model="p.nullable" type="checkbox" :aria-label="'参数 '+(p.name||i+1)+' 可为空'"><span></span></label></td>
       <td v-if="form.kind!=='sql'" class="whitespace-nowrap"><select v-model="p.field" class="field !mt-0 w-32 font-mono inline-block" :aria-label="'映射字段 '+(i+1)"><option v-for="f in mapFields" :key="f">{{f}}</option></select> <select v-model="p.op" class="field !mt-0 w-16 font-mono inline-block" :aria-label="'运算符 '+(i+1)"><option v-for="o in ['=','!=','>','>=','<','<=']" :key="o">{{o}}</option></select></td>
       <td><input v-model="p.desc" class="field !mt-0" placeholder="说明" :aria-label="'参数说明 '+(i+1)"></td>
       <td><button type="button" class="op-icon" :aria-label="'删除参数 '+(p.name||i+1)" @click="form.params.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button></td>
      </tr>
     </tbody>
    </table>
    <button type="button" class="op text-sm" @click="addParam"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加参数</button>
   </div>
   <!-- ③ 返回与分页 -->
   <div v-else id="api-response" class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
    <div class="space-y-3">
     <label class="flex items-center gap-3 text-sm"><span class="switch"><input v-model="form.paging" type="checkbox" aria-label="分页"><span></span></span>分页<span class="text-xs text-slate-400">{{form.paging?'返回 page / pageSize，默认第 1 页、每页 50 条':'不分页，一次返回全部数据'}}</span></label>
     <div class="text-sm">返回字段<span class="text-xs text-slate-400 ml-2">{{chosen.length}} / {{allFields.length}}</span></div>
     <div class="rounded-lg border border-slate-100 divide-y divide-slate-100 max-h-80 overflow-y-auto">
      <label v-for="f in allFields" :key="f.name" class="flex items-center gap-2 px-3 py-1.5 text-sm"><input type="checkbox" :checked="chosen.includes(f.name)" @change="form.fields=$event.target.checked?[...chosen,f.name]:chosen.filter(x=>x!==f.name)"><span class="font-mono">{{f.name}}</span><small class="ml-auto text-11 text-slate-400">{{f.from}}</small></label>
     </div>
    </div>
    <div>
     <div class="text-sm mb-1">标准输出预览<span class="text-xs text-slate-400 ml-2">data 默认为 []，放查询到的数据</span></div>
     <pre class="sql-block !text-xs max-h-96">{{preview}}</pre>
    </div>
   </div>
  </div>
  <footer class="semi-modal-f !justify-between border-t border-slate-100">
   <p class="text-xs" :class="tried&&error?'text-rose-600':'text-slate-400'" role="status">{{tried&&error?error:'API Key 创建后对全部 API 生效；上线后订阅即可用 API ID 调用'}}</p>
   <div class="flex gap-2">
    <button v-if="tab!=='source'" type="button" class="minor" @click="tab=TABS[TABS.findIndex(t=>t[0]===tab)-1][0]">上一步</button>
    <button v-if="tab!=='response'" type="button" class="minor" @click="tab=TABS[TABS.findIndex(t=>t[0]===tab)+1][0]">下一步</button>
    <button type="button" class="minor" @click="submit('草稿')">保存草稿</button>
    <button class="primary">保存并上线</button>
   </div>
  </footer>
 </form>
</dialog>
</template>
