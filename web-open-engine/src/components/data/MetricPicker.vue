<!--
[INPUT]: 当前账号、可读取的指标、负责人、指标名称和选择顺序。
[OUTPUT]: 就地标识已分享的指标。按名称、编码或来源搜索，随时切换到已选项。保留已失效的选择供用户移除。
[POS]: 即席查询、计算任务和指标 API 共用的选择栏。结果列沿用用户的勾选顺序。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {isShared} from '../../store/identity.js'
import {labels} from '../../store/catalog.js'
const props=defineProps({metrics:Array})
const selected=defineModel({type:Array,required:true})
const keywords=ref(''),only=ref(false)
const names=computed(()=>new Map(labels.map(([name,code])=>[code,name])))
const name=k=>names.value.get(k)||k
const catalog=computed(()=>new Map(props.metrics.map(m=>[m.code,m])))
const visible=computed(()=>{
  const list=only.value?selected.value.map(k=>catalog.value.get(k)).filter(Boolean):props.metrics
  const match=keywords.value.trim().toLowerCase()
  return match?list.filter(m=>[name(m.code),m.code,m.body.model].join(' ').toLowerCase().includes(match)):list
})
const absent=computed(()=>selected.value.filter(code=>!catalog.value.has(code)))
watch(()=>selected.value.length,n=>{if(!n)only.value=false})
function toggle(){
  only.value=!only.value
  keywords.value=''
}
</script>
<template>
 <section class="metric-picker">
  <header><strong>输出指标</strong>
   <button type="button" :disabled="!selected.length" :aria-pressed="only" @click="toggle">
    {{only?'显示全部':'已选 '+selected.length+' 项'}} <i v-if="selected.length" class="fa-solid fa-filter" aria-hidden="true"></i>
   </button>
  </header>
  <label class="search"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i>
   <input v-model="keywords" type="search" aria-label="查找指标" :placeholder="only?'搜索已选指标':'搜索名称、编码或模型'">
  </label>
  <div class="choices">
   <button v-for="k in absent" :key="k" type="button" class="op-danger" @click="selected=selected.filter(s=>s!==k)">移除不可用指标 {{k}}</button>
   <label v-for="m in visible" :key="m.code" v-tip="name(m.code)+' · '+m.code+' v'+m.revision+' · '+(m.body.model||'组合公式')">
    <input v-model="selected" type="checkbox" :value="m.code" :aria-label="name(m.code)">
    <span>{{name(m.code)}}</span><small v-if="isShared(m)" class="pill shrink-0">已分享</small><small>{{m.body.unit}}</small>
   </label>
   <p v-if="!visible.length">{{metrics.length?'未找到匹配的指标':'暂无指标，请先在标签中心登记并申请权限。'}}</p>
  </div>
 </section>
</template>

<style scoped>
.metric-picker{display:flex;flex-direction:column;min-height:0;gap:10px;flex:1}
header,.search,.choices label{display:flex;align-items:center;gap:9px}
header{justify-content:space-between}
header button{color:var(--metric-accent);font-size:12px}
header button:disabled{color:var(--metric-muted)}
header button[aria-pressed=true]{font-weight:600}
header i{font-size:10px}
.search{background:white;border:1px solid #dfe4ef;border-radius:7px;height:34px;flex:none;padding:0 10px;color:var(--metric-muted)}
.search:focus-within{border-color:var(--metric-accent)}
.search input{outline:none;flex:1;min-width:0;font-size:12px;color:var(--metric-ink)}
.choices{overflow:auto;overscroll-behavior:contain;min-height:65px}
.choices label{min-height:35px;padding:6px 9px;cursor:pointer;border-radius:6px}
.choices label:hover{background:#edf0f8}
.choices label:has(input:checked){color:var(--metric-accent);font-weight:500;background:#eeefff}
.choices label+label{margin-top:2px}
.choices span{flex:1;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.choices p,.choices small{color:var(--metric-muted);font-size:12px;font-weight:400}
.choices p{padding:8px;text-align:center}
@media(max-width:740px){.choices{max-height:157px}}
</style>
