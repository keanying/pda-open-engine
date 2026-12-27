<!--
[INPUT]: ledger 的 API 列表；mock/apiService 的规格、订阅、全局 API Key。
[OUTPUT]: 订阅管理：页头显示全局 API Key 状态（一个 Key 对全部 API 生效，可打开 ApiKeyDialog）；页签「已上线 API | 我的订阅」，按 API ID 或名称检索；
         每行显示 API ID（可复制）、名称、方法与路径、数据来源、分页、订阅状态；可订阅 / 取消订阅、调试（ApiDebug）、查看详情（ApiDetail）。只有已上线 API 能订阅。
[POS]: PDD 运行与治理 · 订阅管理。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import ApiDebug from "../../components/business/ApiDebug.vue"
import ApiDetail from "../../components/business/ApiDetail.vue"
import ApiKeyDialog from "../../components/business/ApiKeyDialog.vue"
import VanishingInput from "../../components/base/VanishingInput.vue"
import {list} from "../../store/ledger"
import {resources} from "../../mock/resources"
import {apiSpecOf,subscribed,subscribe,apiKey} from "../../mock/apiService"
const rows=list('endpoints',resources.endpoints.seed)
const tick=ref(0)
const online=computed(()=>(tick.value,rows.filter(r=>r.values[4]==='已发布').map(r=>({row:r,spec:apiSpecOf(r),sub:subscribed(apiSpecOf(r).id)}))))
const tab=ref('all'),kw=ref('')
const shown=computed(()=>online.value.filter(x=>(tab.value==='all'||x.sub)&&(!kw.value.trim()||(x.spec.id+x.row.values[0]+x.row.values[1]).toLowerCase().includes(kw.value.trim().toLowerCase()))))
const SRC={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
function toggle(x){subscribe(x.spec.id,!x.sub);tick.value++}
const debug=ref(null),detail=ref(null),keyOpen=ref(false),hasKey=ref(!!apiKey())
const copied=ref('')
function copy(id){navigator.clipboard?.writeText(id);copied.value=id;setTimeout(()=>copied.value='',1200)}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="订阅管理" desc="已上线的 API 订阅后即可按 API ID 调用。一个 API Key 对全部 API 生效，调用时放在请求头 X-API-Key。">
  <button class="minor" @click.stop="keyOpen=true"><i aria-hidden="true" class="fa-solid fa-key text-xs" :class="hasKey?'text-emerald-500':'text-amber-500'"></i>API Key<span class="text-xs font-normal text-slate-400">{{hasKey?'已创建':'未创建'}}</span></button>
 </PageHeader>
 <section class="panel p-0 overflow-hidden">
  <div class="flex flex-wrap items-center gap-3 px-4 pt-2 border-b border-slate-100">
   <div class="semi-tabs !border-0" role="tablist" aria-label="订阅范围">
    <button role="tab" :aria-selected="tab==='all'" :class="{on:tab==='all'}" @click="tab='all'">已上线 API<span class="ml-1 text-xs text-slate-400">{{online.length}}</span></button>
    <button role="tab" :aria-selected="tab==='mine'" :class="{on:tab==='mine'}" @click="tab='mine'">我的订阅<span class="ml-1 text-xs text-slate-400">{{online.filter(x=>x.sub).length}}</span></button>
   </div>
   <div class="ml-auto w-72 pb-2"><VanishingInput v-model="kw" :placeholders="['输入 API ID 查询','按名称或路径查询']" @submit="v=>kw=v"/></div>
  </div>
  <div class="overflow-x-auto">
   <table class="semi-table w-full text-sm" aria-label="已上线 API">
    <thead><tr><th class="text-left">API ID</th><th class="text-left">名称</th><th class="text-left">方法 · 路径</th><th class="text-left">数据来源</th><th class="text-left">分页</th><th class="text-left">订阅</th><th class="text-right">操作</th></tr></thead>
    <tbody>
     <tr v-for="x in shown" :key="x.row.id">
      <td class="whitespace-nowrap"><button class="font-mono text-slate-900 hover:text-brand-600" :title="'复制 '+x.spec.id" @click="copy(x.spec.id)">{{x.spec.id}}<i aria-hidden="true" class="fa-regular ml-1.5 text-xs text-slate-400" :class="copied===x.spec.id?'fa-circle-check text-emerald-500':'fa-copy'"></i></button></td>
      <td><button class="font-medium text-slate-900 hover:text-brand-600 text-left" @click="detail=x.row.values">{{x.row.values[0]}}</button></td>
      <td class="whitespace-nowrap"><span class="pill font-mono mr-1.5">{{x.row.values[2]}}</span><code class="text-xs text-slate-500">{{x.row.values[1]}}</code></td>
      <td>{{SRC[x.spec.source.kind]}}</td>
      <td>{{x.spec.paging?'是':'否'}}</td>
      <td><span :class="x.sub?'text-emerald-600':'text-slate-400'"><i aria-hidden="true" class="fa-solid mr-1 text-xs" :class="x.sub?'fa-circle-check':'fa-circle-minus'"></i>{{x.sub?'已订阅':'未订阅'}}</span></td>
      <td class="text-right whitespace-nowrap"><button class="op" @click="toggle(x)">{{x.sub?'取消订阅':'订阅'}}</button><button class="op ml-3" @click="debug=x.row">调试</button></td>
     </tr>
    </tbody>
   </table>
   <EmptyState v-if="!shown.length" :text="kw?'没有匹配的 API':tab==='mine'?'还没有订阅':'还没有已上线的 API'" :hint="kw?'检查 API ID 是否正确，只有已上线的 API 可以订阅':''"/>
  </div>
 </section>
 <ApiDebug v-if="debug" :row="debug" @close="debug=null;tick++"/>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null;tick++"/>
 <ApiKeyDialog v-if="keyOpen" @close="keyOpen=false;hasKey=!!apiKey()"/>
</main>
</template>
