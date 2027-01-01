<!--
[INPUT]: 环境目录提供已上线的普通 API 与本人订阅，指标工作区独立授权。
[OUTPUT]: 按名称、路径或 ID 搜索。在全部和已订阅之间切换。合并名称与编码，窄屏按条目排列。关闭详情或调试后更新状态。
[POS]: 只列出线上契约。编辑草稿不替换订阅页的请求定义。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref,computed,watch} from 'vue'
import Pager from '../../components/base/Pager.vue'
import ApiDebug from "../../modules/pdd/ApiDebug.vue"
import CopyButton from '../../components/data/CopyButton.vue'
import ApiDetail from "../../modules/pdd/ApiDetail.vue"
import ApiKeyButton from "../../modules/pdd/ApiKeyButton.vue"
import EndpointStatus from "../../modules/pdd/EndpointStatus.vue"
import VanishingInput from "../../components/base/VanishingInput.vue"
import {ui} from '../../store/workspace.js'
import {apiSpecOf} from '../../mock/apiService'
import {onlineRows,useEndpointDirectory,isSubscribed,setSubscription,reloadEndpoints} from '../../store/endpoints.js'
const directory=useEndpointDirectory()
const online=computed(()=>onlineRows.value.map(row=>({row,spec:apiSpecOf(row),sub:isSubscribed(row)})))
const tab=ref('all'),kw=ref(ui.subscriptionTarget)
ui.subscriptionTarget=''
const shown=computed(()=>online.value.filter(x=>(tab.value==='all'||x.sub)&&(!kw.value.trim()||(x.spec.id+x.row.values[0]+x.row.values[1]).toLowerCase().includes(kw.value.trim().toLowerCase()))))
const page=ref(1),size=ref(10)
watch([kw,tab],()=>{page.value=1})
const visible=computed(()=>shown.value.slice((page.value-1)*size.value,page.value*size.value))
const SRC={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
const busy=ref(false),error=ref('')
async function toggle(x){
 if(busy.value)return
 busy.value=true;error.value=''
 try{await setSubscription(x.row,!x.sub)}
 catch(e){error.value=e.message;if(e.status===409)await reloadEndpoints()}
 finally{busy.value=false}
}
const debug=ref(null),detail=ref(null)
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="订阅管理" desc="按当前环境和已上线版本订阅。接口重新发布后，请核对新版参数再订阅。">
  <MetricWorkbench module="pdd"/>
  <ApiKeyButton/>
 </PageHeader>
 <EndpointStatus/>
 <p v-if="error" role="alert" class="text-rose-600 text-sm">{{error}}</p>
 <section v-if="directory.loaded" class="panel ledger flex flex-col p-0 overflow-hidden">
  <div class="flex flex-wrap items-center gap-3 px-4 pt-2 border-b border-slate-100">
   <div class="semi-tabs !border-0" role="tablist" aria-label="订阅范围">
    <button role="tab" :aria-selected="tab==='all'" :class="{on:tab==='all'}" @click="tab='all'">已上线 API<span class="ml-1 text-xs text-slate-400">{{online.length}}</span></button>
    <button role="tab" :aria-selected="tab==='mine'" :class="{on:tab==='mine'}" @click="tab='mine'">我的订阅<span class="ml-1 text-xs text-slate-400">{{online.filter(x=>x.sub).length}}</span></button>
   </div>
   <div class="ml-auto w-72 max-w-full pb-2"><VanishingInput v-model="kw" :placeholders="['输入 API ID 查询','按名称或路径查询']" @submit="v=>kw=v"/></div>
  </div>
  <div class="overflow-x-auto max-[850px]:px-4">
   <table class="semi-table w-full text-sm" aria-label="已上线 API">
    <thead><tr>
     <th class="text-left">接口名称</th><th class="text-left">请求路径</th><th class="text-left">数据来源</th>
     <th class="text-left">订阅状态</th><th class="text-right">操作</th>
    </tr></thead>
    <tbody>
     <tr v-for="x in visible" :key="x.row.id">
      <td data-label="接口名称">
       <div class="flex flex-col items-start gap-1 min-w-0 break-all">
        <button class="font-medium text-slate-900 hover:text-brand-600 text-left" @click="detail=x.row">{{x.row.values[0]}}</button>
        <CopyButton class="inline-flex items-center gap-1.5 font-mono text-xs text-slate-500 hover:text-brand-600" :hint="'复制 API ID '+x.spec.id" :text="x.spec.id">{{x.spec.id}}</CopyButton>
       </div>
      </td>
      <td data-label="请求路径">
       <span class="pill font-mono mr-1.5">{{x.row.values[2]}}</span><code class="text-xs text-slate-500 break-all">{{x.row.values[1]}}</code>
      </td>
      <td data-label="数据来源" class="whitespace-nowrap">
       <span>{{SRC[x.spec.source.kind]}} · {{x.row.values[3]}}</span>
       <span class="block text-xs text-slate-500">{{x.spec.paging?'支持分页':'不分页'}}</span>
      </td>
      <td data-label="订阅状态" class="whitespace-nowrap"><span :class="x.sub?'text-emerald-700':'text-slate-500'">{{x.sub?'已订阅':'未订阅'}}</span></td>
      <td data-label="操作" class="min-[851px]:text-right whitespace-nowrap"><button class="op" :disabled="busy" @click="toggle(x)">{{x.sub?'取消订阅':'订阅'}}</button><button class="op ml-3" @click="debug=x.row">{{x.row.endpoint?'调用':'调试'}}</button></td>
     </tr>
    </tbody>
   </table>
   <EmptyState v-if="!shown.length" :text="kw?'没有匹配的 API':tab==='mine'?'还没有订阅':'还没有已上线的 API'" :hint="kw?'检查 API ID 是否正确，只有已上线的 API 可以订阅':''"/>
  </div>
  <Pager v-if="shown.length" v-model:page="page" v-model:size="size" :total="shown.length" class="!px-4 !pb-3"/>
 </section>
 <ApiDebug v-if="debug" :row="debug" @close="debug=null"/>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null"/>
</main>
</template>
