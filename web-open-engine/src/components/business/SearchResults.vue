<!--
[INPUT]: 关键词、类型、等级和演示资产。
[OUTPUT]: 可操作的检索结果。
[POS]: 传递查询上下文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {mock} from '../../mock/mock'
import {ui,go} from '../../store/workspace'
const props=defineProps({groups:Array,tab:String,domain:String,kind:String,query:String})
const page=ref(1)
const favorites=ref(JSON.parse(localStorage.getItem('pda.favorites')||'[]'))
function favorite(x){favorites.value=favorites.value.includes(x.name)?favorites.value.filter(n=>n!==x.name):[...favorites.value,x.name];localStorage.setItem('pda.favorites',JSON.stringify(favorites.value))}
const results=computed(()=>props.tab?mock.search(props.query,props.kind,'').filter(x=>
 props.groups.includes(x.domain)&&(!props.domain||x.domain===props.domain)&&({'已收藏':favorites.value.includes(x.name),'我负责的':x.owner==='林晓','我创建的':x.owner==='林晓'&&x.type!=='字段','已获权':x.level==='F1'||ui.records.some(r=>r.name===x.name&&r.status==='已通过')}[props.tab]??true)
 ):mock.search(ui.keyword,ui.type,ui.level).filter(x=>
 (!ui.domains.length||ui.domains.includes(x.domain))&&x.owner.includes(ui.owner.trim())&&(ui.access==='全部'||x.access===ui.access)))
watch(results,()=>page.value=1)
function open(item,page){if(item.type==="API"){ui.endpoint=item.values;ui.path=item.code;ui.method=item.values[2]}ui.asset=item.name;go(page)}
</script>
<template>
<section id="results" class="space-y-3">
 <p class="text-sm text-slate-600">找到 {{ results.length }} 个演示资产 {{ props.tab?"":ui.level }}</p>
 <article v-for="item in results.slice((page-1)*5,page*5)" :key="item.type+item.name" class="panel flex gap-4 items-start flex-wrap">
  <i aria-hidden="true" class="fa-solid fa-layer-group bg-brand-500 text-white p-4 rounded-2xl"></i>
  <div class="flex-1 min-w-[180px]">
   <button class="mr-2 text-brand-600" @click.stop="favorite(item)">{{favorites.includes(item.name)?"★ 已收藏":"☆ 收藏"}}</button><strong>{{ item.name }}</strong> <span class="text-xs bg-brand-50 text-brand-600 rounded-lg px-2 py-1">{{ item.type }} · {{ item.level }}</span>
   <div class="text-xs text-slate-400 font-mono my-2">{{ item.code }} · {{item.domain}} · {{item.owner}} · {{item.access}}</div>
   <p class="text-sm">{{ item.description }}</p>
   <div class="flex gap-2 mt-4 flex-wrap">
    <button @click.stop="open(item,item.type==='API'?'documentation':item.type==='标签'?'analysis':'modelQuery')" class="primary">{{item.type==='API'?'接口文档':item.type==='标签'?'用标签分析':'模型查询'}}</button>
    <button v-if="item.type!=='API'" @click.stop="open(item,'api')" class="minor">创建 API</button>
    <button @click.stop="open(item,'apply')" class="minor">申请权限</button>
   </div>
  </div>
 </article>
 <div v-if="!results.length" class="panel">暂无匹配的演示资产，请调整关键词或筛选条件。</div>
 <div class="flex items-center justify-end gap-3"><button class="minor" :disabled="page===1" @click.stop="page--">上一页</button>{{page}} / {{Math.max(1,Math.ceil(results.length/5))}}<button class="minor" :disabled="page*5>=results.length" @click.stop="page++">下一页</button></div>
</section>
</template>
