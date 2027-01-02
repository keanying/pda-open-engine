<!--
[INPUT]: 本轮已完成的目录工具摘要。catalog 标明纯检索。
[OUTPUT]: 目录问题直接列命中项。起草时折叠检索依据。按名称请求实时口径与血缘。
[POS]: AI 小数只读视图。只渲染文本，不执行接口，不记录工具参数。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'

const props=defineProps({tools:{type:Array,required:true},catalog:Boolean})
const emit=defineEmits(['trace'])
const labels={search_models:'模型',list_fields:'字段',search_metrics:'标签',get_lineage:'血缘',search_apis:'已发布 API'}
const names=computed(()=>[...new Set(props.tools.map(f=>labels[f.tool]))].join('、'))
const rows=computed(()=>{
 const items=new Map()
 for(const f of props.tools)for(const hit of f.items){
   const key=hit.kind+'.'+hit.code
   items.set(key,{...items.get(key),...hit})
 }
 return [...items.values()]
})
</script>

<template>
 <details class="findings" :open="catalog">
  <summary>{{catalog?'检索结果':'检索依据'}} · {{names}}</summary>
  <p v-if="!rows.length">当前授权范围内没有匹配项，请换个名称或编码。</p>
  <ul v-else>
   <li v-for="item in rows" :key="item.kind+'.'+item.code">
    <button v-if="catalog&&(item.kind==='metric'||item.kind==='model')" type="button" class="op" :title="'查看'+item.name+'的血缘'" @click="emit('trace',{kind:item.kind,code:item.code})">{{item.name}}</button>
    <span v-else>{{item.name}}</span>
    <small v-if="item.method">{{item.kind==='service'?'指标':'普通'}} · {{item.method}}</small>
    <code>{{item.code}}</code><span v-if="item.revision"> · v{{item.revision}}</span>
    <p v-if="item.fields?.length">{{item.fields.join('、')}}</p>
    <p v-if="item.upstream?.length">上游　{{item.upstream.join('、')}}</p>
    <p v-if="item.downstream?.length">下游　{{item.downstream.join('、')}}</p>
   </li>
  </ul>
  <p v-if="tools.some(f=>f.more)">仅展示部分结果，补充名称或编码可缩小范围。</p>
  <p v-if="catalog&&rows.some(h=>h.method)">仅检索接口目录，调用前仍需订阅。</p>
 </details>
</template>

<style scoped>
.findings{min-width:0;overflow-wrap:anywhere;color:#56647a;font-size:12px;margin-block:4px}
summary{cursor:pointer;color:#475675;font-weight:600}
li{margin-top:5px}
small,code{margin-left:.4em;font-size:11px}
small{color:#226b60}
p{margin-top:3px}
</style>
