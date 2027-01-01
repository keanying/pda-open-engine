<!--
[INPUT]: model 和 field 预填挂载模型与字段。name 选择已有标签。mode 指定定义方式。v-choice 选择模型、关联键和标签规则。
[OUTPUT]: 显示挂载模型的划分状态。选择关联模型后再配置关联键。SQL 草稿保存在本地。模板只引用可用字段。按勾选顺序生成多字段分组，提交前校验关联和聚合。
[POS]: 数据源浏览、数据领域、标签目录、模型详情和标签定义共用。CodeSample 按需展示可视化生成的 SQL。SQL 编辑器旁只保留样例预览。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeSample from '../../components/data/CodeSample.vue'
import SqlEditor from '../../components/editor/SqlEditor.vue'
import ScriptDraftStatus from '../../components/editor/ScriptDraftStatus.vue'
import {useScriptDraft} from '../../store/scriptDraft'
import {ref,reactive,computed,onMounted,watch} from 'vue'
import {dimensions} from '../../mock/metric'
import {models,confirmed,modelRow,modelSpec,tags,tagSpec,specSql,parseSql,saveTag,previewSpec,TAG_FUNCS,maxLevel,M} from '../../mock/catalog'
const props=defineProps({model:String,name:String,field:String,type:String,mode:{type:String,default:'visual'}})
const emit=defineEmits(['close','saved'])
const dialog=ref(),showSql=ref(false)
const editing=computed(()=>tags().find(t=>t.values[0]===props.name))
const TYPES=['基础','统计','组合','规则','SQL']
const pool=computed(()=>models().filter(confirmed))
const old=editing.value?.values,oldSpec=props.name?tagSpec(props.name):null
// 数据源浏览可以打开还未进入标签目录的模型。只补显当前挂载项，关联模型仍取自目录。
const initialModel=old?.[3]||props.model
const pendingModel=computed(()=>{
 const row=initialModel&&modelRow(initialModel)
 return row&&!confirmed(row)?row.values:null
})
const form=reactive({
 name:old?.[0]||'',code:old?.[1]||'',type:old?.[2]||props.type||(props.field?'基础':'统计'),model:initialModel||pool.value[0]?.values[0]||'',note:old?.[5]||'',
 mode:oldSpec?.mode||props.mode,
 fn:oldSpec?.fn||(props.field?'SUM':'SUM'),field:oldSpec?.field||props.field||'',grain:dimensions(oldSpec?.grain),filter:oldSpec?.filter||'',
 join:{model:oldSpec?.join?.model||'',key:oldSpec?.join?.key||'',on:oldSpec?.join?.on||''},
 sql:oldSpec?.sql||'',
})
const fieldsOf=m=>modelSpec(m).fields.filter(f=>f.change!=='已删除')
const mainFields=computed(()=>fieldsOf(form.model))
watch(()=>form.mode,()=>{showSql.value=false})
watch(()=>form.join.model,()=>{form.join.key=form.join.on=''})
const joinFields=computed(()=>form.join.model?fieldsOf(form.join.model):[])
const allFields=computed(()=>[...mainFields.value.map(f=>({...f,from:form.model})),...joinFields.value.filter(f=>!mainFields.value.some(x=>x.field===f.field)).map(f=>({...f,from:form.join.model}))])
watch(()=>form.model,()=>{if(!mainFields.value.some(f=>f.field===form.field))form.field=mainFields.value.find(f=>/amt|cnt|id/.test(f.field))?.field||mainFields.value[0]?.field||''},{immediate:true})
const table=m=>modelRow(m)?.values[M.table]||''
// 只有用户选择模板时才写入 SQL。关联模板要求两表存在同名字段。
const joinTemplate=computed(()=>{
 for(const row of pool.value){
  if(row.values[0]===form.model)continue
  const fields=fieldsOf(row.values[0])
  const key=mainFields.value.find(f=>fields.some(other=>other.field===f.field))
  if(key)return {table:row.values[M.table],key:key.field}
 }
 return null
})
function template(kind){
 const t=table(form.model),field=mainFields.value.find(f=>f.field===form.field)?.field||mainFields.value[0]?.field
 if(!t||!field)return
 const other=joinTemplate.value
 if(kind==='join'&&other){
  form.sql=`SELECT a.${other.key}, COUNT(a.${field}) AS tag_value\nFROM ${t} a\nLEFT JOIN ${other.table} b ON a.${other.key} = b.${other.key}\nGROUP BY a.${other.key}`
 }else form.sql=`SELECT COUNT(${field}) AS tag_value\nFROM ${t}`
}
const identity=editing.value?['tag',editing.value.id]:['tag','new',props.model||'',props.field||'',props.type||'']
const draft=useScriptDraft(form,'mode',dialog,identity)
function openSQL(){
 if(form.mode==='sql')return
 form.mode='sql'
}
// 过滤条件：逐条添加（字段下拉 + 运算符 + 值），多条之间为 AND；拼成 field op value 交给标签计算
const OPS=['=','!=','>','>=','<','<=']
const toConds=f=>(f||'').split(/\s+AND\s+/i).map(c=>c.match(/^\s*(\w+)\s*(!=|>=|<=|=|>|<)\s*'?(.*?)'?\s*$/)).filter(Boolean).map(m=>({field:m[1],op:m[2],value:m[3]}))
const conds=ref(toConds(form.filter))
const addCond=()=>conds.value.push({field:'',op:'=',value:''})
const lit=v=>/^-?\d+(\.\d+)?$/.test(v)?v:"'"+v.replace(/'/g,'')+"'"
watch(conds,c=>{form.filter=c.filter(x=>x.field&&String(x.value).trim()!=='').map(x=>x.field+' '+x.op+' '+lit(String(x.value).trim())).join(' AND ')},{deep:true})
const spec=computed(()=>form.mode==='sql'?{mode:'sql',sql:form.sql}:{mode:'visual',fn:form.fn,field:form.field,grain:form.fn==='FLAG'?'':form.grain.join(','),filter:form.filter.trim(),...(form.join.model?{join:{...form.join}}:{})})
const sql=computed(()=>specSql(spec.value,form.model))
const parsed=computed(()=>form.mode==='sql'?parseSql(form.sql,table(form.model)):spec.value)
const level=computed(()=>{const used=[parsed.value?.field,...dimensions(parsed.value?.grain)].filter(Boolean);return maxLevel(modelRow(form.model)?.values[M.level]||'F1',...used.map(f=>/mobile|phone|id_no/.test(f)?'F3':''))})
// 校验：名称、挂载模型必填，名称不重复；SQL 须为只读查询、引用挂载模型的表、能识别出聚合函数
const error=computed(()=>{
 if(!form.name.trim())return '请填写标签名称'
 if(tags().some(t=>t.values[0]===form.name.trim()&&t!==editing.value))return '标签名称已存在'
 if(!form.model)return '请选择挂载模型'
 if(form.mode==='sql'){
  if(!/^\s*(select|with)\b/i.test(form.sql))return 'SQL 须以 SELECT 或 WITH 开头（只读查询）'
  if(!form.sql.includes(table(form.model)))return `SQL 须引用挂载模型的表 ${table(form.model)}`
  if(!parsed.value)return '请核对来源表、单个聚合函数和全部分组字段，筛选条件用 AND 连接'
 }else{
  if(!form.field)return '请选择字段'
  if(form.fn!=='FLAG'&&form.grain.some(k=>!allFields.value.some(f=>f.field===k)))return '分组字段已失效，请清空后重新选择'
  if(form.join.model&&(!form.join.key||!form.join.on))return '请选择关联键'
  if(form.fn==='FLAG'&&!form.filter.trim())return '条件标记至少添加一条过滤条件'
 }
 return preview.value.issue
})
const touched=ref(false)
const preview=computed(()=>{
 if(!parsed.value?.field||!form.model)return {rows:[],issue:''}
 try{return {rows:previewSpec(spec.value,form.model),issue:''}}
 catch(e){return {rows:[],issue:e.message}}
})
const previewValues=computed(()=>preview.value.rows)
function submit(){
 touched.value=true
 if(error.value)return
 const ascii=form.name.trim().replace(/[^A-Za-z0-9]+/g,'_').replace(/^_|_$/g,'').toUpperCase().slice(0,16)
 const code=form.code.trim()||'TAG_'+(ascii?ascii+'_':'')+Date.now().toString(36).toUpperCase().slice(-5)
 const values=[form.name.trim(),code,form.mode==='sql'?(form.type==='基础'?'SQL':form.type):form.type,form.model,level.value,form.note.trim()||sql.value.split('\n')[0],old?.[6]||'草稿']
 const row=saveTag(values,spec.value,editing.value?.id)
 draft.clear()
 emit('saved',row.values[0]);dialog.value.close();emit('close')
}
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal tag-editor" :aria-label="editing?'编辑标签定义':'新建标签'" @close="draft.flush()?emit('close'):dialog.showModal()" @click.stop>
 <form @submit.prevent="submit">
  <header class="semi-modal-h">
   <h2 tabindex="-1" autofocus>{{editing?'编辑标签定义':'新建标签'}}</h2>
   <InfoTip text="标签挂在数据模型上，保存后会出现在该模型的数据阅览中。"/>
   <ScriptDraftStatus v-if="form.mode==='sql'" :draft="draft" @discard="dialog.close()"/>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="semi-modal-b tag-layout">
   <div class="space-y-4 min-w-0">
    <div class="grid gap-3 sm:grid-cols-2">
     <label class="text-sm">标签名称<span class="text-coral-500">*</span><input v-model="form.name" class="field" placeholder="如：门店支付金额" aria-label="标签名称"></label>
     <label class="text-sm">编码<input v-model="form.code" class="field font-mono" placeholder="留空自动生成" aria-label="编码"></label>
     <label class="text-sm">挂载模型<span class="text-coral-500">*</span>
      <select v-choice v-model="form.model" class="field" aria-label="挂载模型">
       <option v-if="pendingModel" :value="pendingModel[M.name]">{{pendingModel[M.name]}} · {{pendingModel[M.table]}}（{{pendingModel[M.src]==='已归档'?'已归档':pendingModel[M.assign]}}）</option>
       <option v-for="m in pool" :key="m.id" :value="m.values[M.name]">{{m.values[M.name]}} · {{m.values[M.table]}}</option>
      </select>
     </label>
     <label class="text-sm">类型<select v-choice v-model="form.type" class="field" aria-label="类型"><option v-for="t in TYPES" :key="t">{{t}}</option></select></label>
    </div>
    <div class="semi-tabs" role="tablist" aria-label="定义方式">
     <button type="button" role="tab" :aria-selected="form.mode==='visual'" :class="{on:form.mode==='visual'}" @click="form.mode='visual'"><i aria-hidden="true" class="fa-solid fa-sliders"></i>可视化新建</button>
     <button type="button" role="tab" :aria-selected="form.mode==='sql'" :class="{on:form.mode==='sql'}" @click="openSQL"><i aria-hidden="true" class="fa-solid fa-code"></i>SQL 新建</button>
    </div>
    <div v-if="form.mode==='visual'" id="tag-visual" class="space-y-3">
     <div class="grid gap-3 sm:grid-cols-3">
      <label class="text-sm">关联模型<select v-choice v-model="form.join.model" class="field" aria-label="关联模型"><option value="">不关联</option><option v-for="m in pool.filter(x=>x.values[0]!==form.model)" :key="m.id" :value="m.values[0]">{{m.values[0]}}</option></select></label>
      <label v-if="form.join.model" class="text-sm">主模型关联键<select v-choice v-model="form.join.key" class="field" :disabled="!form.join.model" aria-label="主模型关联键"><option value="">选择字段</option><option v-for="f in mainFields" :key="f.field" :value="f.field">{{f.cn}} {{f.field}}</option></select></label>
      <label v-if="form.join.model" class="text-sm">关联模型关联键<select v-choice v-model="form.join.on" class="field" :disabled="!form.join.model" aria-label="关联模型关联键"><option value="">选择字段</option><option v-for="f in joinFields" :key="f.field" :value="f.field">{{f.cn}} {{f.field}}</option></select></label>
     </div>
     <div class="grid gap-3 sm:grid-cols-3">
      <label class="text-sm">标签函数<select v-choice v-model="form.fn" class="field" aria-label="标签函数"><option v-for="[k,l] in TAG_FUNCS" :key="k" :value="k">{{l}} {{k==='FLAG'?'':k.replace('_',' ')}}</option></select></label>
      <label class="text-sm">字段<select v-choice v-model="form.field" class="field" aria-label="字段"><option v-for="f in allFields" :key="f.from+f.field" :value="f.field">{{f.cn}} {{f.field}}{{f.from!==form.model?' · '+f.from:''}}</option></select></label>
      <label class="text-sm">统计粒度
       <span class="field flex items-center truncate" :title="form.grain.join(' × ')">{{form.fn==='FLAG'?'逐行判断':form.grain.join(' × ')||'整表'}}</span></label>
     </div>
     <fieldset v-if="form.fn!=='FLAG'" class="text-xs">
      <legend class="mb-1 text-slate-500">分组字段 <InfoTip text="可选择多个分组字段，留空汇总整表。"/></legend>
      <div class="flex flex-wrap gap-1.5 max-h-28 overflow-auto">
       <label v-for="f in allFields" :key="f.field" class="chip cursor-pointer flex items-center gap-1" :class="form.grain.includes(f.field)?'text-indigo-600 bg-indigo-50':''">
        <input type="checkbox" v-model="form.grain" :value="f.field">{{f.cn || f.field}}
       </label>
       <button v-if="form.grain.length" type="button" class="op" @click="form.grain=[]">清空分组</button>
      </div>
     </fieldset>
     <div id="tag-conds" class="text-sm">
      <div class="flex items-center gap-2">过滤条件<InfoTip :text="form.fn==='FLAG'?'满足全部条件时为 1':'可选，多条同时满足'"/></div>
      <div v-for="(c,i) in conds" :key="i" class="cond-row mt-1.5 flex items-center gap-2">
       <span class="w-8 shrink-0 text-center text-xs text-slate-400">{{i?'且':'当'}}</span>
       <select v-choice v-model="c.field" class="field !mt-0 flex-[2]" :aria-label="'条件 '+(i+1)+' 字段'"><option value="" disabled>选择字段</option><option v-for="f in allFields" :key="f.from+f.field" :value="f.field">{{f.cn}} {{f.field}}</option></select>
       <select v-choice v-model="c.op" class="field !mt-0 w-20 shrink-0 font-mono" :aria-label="'条件 '+(i+1)+' 运算符'"><option v-for="o in OPS" :key="o">{{o}}</option></select>
       <input v-model="c.value" class="field !mt-0 flex-[2]" placeholder="输入值，如 SUCCESS 或 1000" :aria-label="'条件 '+(i+1)+' 值'">
       <button type="button" class="op-icon shrink-0" :aria-label="'删除条件 '+(i+1)" @click="conds.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button>
      </div>
      <button type="button" class="op mt-2 text-xs" @click="addCond"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加条件</button>
     </div>
    </div>
    <div v-else id="tag-sql" class="space-y-2">
     <div class="flex flex-wrap items-center gap-2 text-xs text-slate-500">模板<button type="button" class="chip" :disabled="!mainFields.length" @click="template('single')">单函数</button><button type="button" class="chip" :disabled="!joinTemplate" @click="template('join')">关联其他表</button><InfoTip :text="'须引用 '+table(form.model)+'，输出一个聚合列。'"/></div>
     <div class="tag-code"><SqlEditor v-model="form.sql" label="标签 SQL"/></div>
     <p v-if="parsed" class="text-xs text-slate-500">识别为：<b class="text-slate-700">{{TAG_FUNCS.find(f=>f[0]===parsed.fn)?.[1]}}</b> {{parsed.field}}<template v-if="parsed.grain">，按 {{parsed.grain}} 统计</template><template v-if="parsed.filter">，条件 {{parsed.filter}}</template></p>
    </div>
    <label class="block text-sm">业务口径<textarea v-model="form.note" class="field !h-16" placeholder="用业务语言说明这个标签怎么算，如：支付成功订单的实付金额合计，不含退款" aria-label="业务口径"></textarea></label>
   </div>
   <aside class="preview">
    <div class="preview-header">
     <div v-if="form.mode!=='sql'" role="group" aria-label="标签预览" class="semi-tabs">
      <button type="button" :aria-pressed="!showSql" :class="{on:!showSql}" @click="showSql=false">数据预览</button>
      <button type="button" :aria-pressed="showSql" :class="{on:showSql}" @click="showSql=true">生成的 SQL</button>
     </div>
     <strong v-else>数据预览</strong>
     <span class="pill">{{level}}</span>
    </div>
    <CodeSample v-if="showSql&&form.mode!=='sql'" :items="[{name:'标签 SQL',language:'sql',text:sql||'—'}]"/>
    <template v-else>
     <table v-if="previewValues.length" class="w-full text-xs"><tbody><tr v-for="(r,i) in previewValues.slice(0,4)" :key="i" class="border-t border-slate-100 first:border-0"><td class="py-1 font-mono text-slate-500">{{r.key}}</td><td class="py-1 text-right font-medium tabular-nums">{{r.value}}</td></tr></tbody></table>
     <p v-else-if="preview.issue" class="text-xs text-coral-600" role="alert">{{preview.issue}}</p>
     <p v-else class="text-xs text-slate-500">暂无可预览的数据</p>
    </template>
   </aside>
  </div>
  <footer class="semi-modal-f">
   <p v-if="touched&&error" role="alert" class="mr-auto text-xs text-coral-600"><i aria-hidden="true" class="fa-solid fa-circle-exclamation mr-1"></i>{{error}}</p>
   <button type="button" class="minor" @click="dialog.close()">取消</button>
   <button class="primary">{{editing?'保存定义':'创建标签'}}</button>
  </footer>
 </form>
</dialog>
</template>
<style scoped>
.tag-editor{width:1060px;font-size:13px;color:#202942}
.tag-editor :is(.text-sm,.field,.semi-tabs button,.primary,.minor){font-size:13px}
.tag-editor .text-xs{font-size:12px;line-height:1.5}
.tag-layout{display:grid;grid-template-columns:minmax(0,1fr) minmax(238px,31%);gap:24px}
.tag-layout .field{min-height:34px;background:white;border:1px solid #dfe4ef;border-radius:7px}
.tag-layout .grid>*{min-width:0}
.tag-code{height:clamp(165px,23dvh,280px)}
.tag-editor .semi-modal-h{flex-wrap:wrap}
.tag-editor .semi-modal-f{border-top:1px solid #e6e9f0;padding-block:15px;margin-top:8px}
.preview{min-width:0;overflow-wrap:anywhere;padding-left:20px;border-left:1px solid #e6e9f0;color:#52617a;--sample-height:42dvh}
.preview-header{display:flex;align-items:center;gap:8px;justify-content:space-between;margin-bottom:16px}
.preview-header .semi-tabs{gap:14px;flex:1}
.preview-header .semi-tabs .on{color:#4c4edb}
.preview td{padding:10px 5px}
@media(max-width:900px){
 .tag-layout{grid-template-columns:minmax(0,1fr);gap:14px}
 .preview{padding-left:0;border:0}
}
@media(max-width:540px){
 .cond-row{display:grid;grid-template-columns:4.5rem minmax(0,1fr) 2rem;gap:.375rem}
 .cond-row select:first-of-type{grid-column:2/4}
 .cond-row .field{width:100%;margin-bottom:0}
}
</style>
