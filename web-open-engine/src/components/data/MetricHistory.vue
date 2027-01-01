<!--
[INPUT]: 当前环境 PDD 的审计摘要与游标，PDS 的审计权限。
[OUTPUT]: 标识模型采集和数据预览。识别普通 API 的版本操作与密钥签发。展示本体、层级的检查、确认与停用。分别审计服务预览与正式调用。按操作人、操作类型和对象查询。调用监控仅列接口调用。追踪号按列宽截断，复制时保留全文。
[POS]: PDS 与 PDD 通过同一页查看摘要。服务端限制账号范围。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {onMounted,ref} from 'vue'
import {can} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import CopyButton from './CopyButton.vue'

const props=defineProps({calls:Boolean})
const actions={'assistant.query':'AI 查询草稿','assistant.metric':'AI 标签草稿','model.save':'模型登记','model.preview':'模型预览','hierarchy.check':'检查归属','hierarchy.save':'确认层级','hierarchy.disable':'停用层级','concept.save':'本体确认','concept.disable':'停用本体','metric.save':'指标登记','metric.preview':'指标预览','metric.query':'实时查询',
 'job.save':'保存任务','job.disable':'停用任务','job.refresh':'计算任务','job.read':'读取批次',
 'service.preview':'接口响应预览','service.publish':'接口发布','service.disable':'接口停用','service.refresh':'刷新接口',
 'endpoint.save':'保存 API 草稿','endpoint.debug':'普通 API 试运行','endpoint.publish':'发布普通 API',
 'endpoint.subscribe':'订阅普通 API','endpoint.unsubscribe':'取消订阅','endpoint.disable':'下线普通 API',
 'endpoint.delete':'删除普通 API','key.create':'创建密钥',
 'subscription.grant':'授权订阅','subscription.revoke':'撤销订阅','key.rotate':'生成密钥','key.revoke':'撤销密钥',invoke:'接口调用'}
const actor=ref(''),subject=ref(''),action=ref(props.calls?'invoke':'')
const busy=ref(false),error=ref(''),entries=ref([]),stack=ref(['']),next=ref(''),previous=ref('')
async function load(cursors=['']){
 if(busy.value)return
 busy.value=true
 error.value=''
 const params=new URLSearchParams({actor:actor.value.trim(),subject:subject.value.trim(),action:action.value})
 if(params.toString()!==previous.value)cursors=['']
 previous.value=params.toString()
 params.set('before',cursors.at(-1))
 try{
  const res=await metricRequest('pdd','/history?'+params)
  entries.value=res.entries
  stack.value=cursors
  next.value=res.next
 }catch(e){
  error.value=e.message
  entries.value=[]
  next.value=''
  stack.value=['']
 }finally{busy.value=false}
}
function clear(){actor.value=subject.value='';action.value=props.calls?'invoke':'';load()}
onMounted(()=>load())
</script>
<template>
 <section class="panel ledger flex flex-col" :aria-busy="busy">
  <form class="flex flex-wrap gap-2 items-center mb-3" @submit.prevent="load()">
   <h2 class="text-base font-semibold mr-auto">{{calls?(can('audit')?'接口调用':'我的调用'):'指标与服务'}}</h2>
   <input v-if="can('audit')" v-model="actor" class="field !w-40 max-w-full" type="search" maxlength="96" placeholder="完整账号" aria-label="操作账号">
   <input v-model="subject" class="field !w-44 max-w-full" type="search" maxlength="128" :placeholder="calls?'完整 API ID':'完整对象编码'" aria-label="对象编码">
   <select v-if="!calls" v-model="action" v-choice class="field !w-40" aria-label="操作类型">
    <option value="">全部操作</option><option v-for="(name,k) in actions" :key="k" :value="k">{{name}}</option>
   </select>
   <button type="submit" class="primary" :disabled="busy">查询</button>
   <button type="button" class="minor" @click="clear" :disabled="busy">重置</button>
  </form>
  <p v-if="error" role="alert" class="text-rose-600">{{error}}</p>
  <div class="overflow-x-auto">
   <table class="semi-table">
    <thead><tr><th>操作时间</th><th>账号</th><th>操作</th><th>对象</th><th>耗时</th><th>结果</th><th>追踪号</th></tr></thead>
    <tbody>
     <tr v-for="item in entries" :key="item.id">
      <td class="whitespace-nowrap" data-label="操作时间">{{new Date(item.time).toLocaleString('zh-CN',{hour12:false})}}</td>
      <td data-label="账号">{{item.actor}}</td>
      <td data-label="操作">{{actions[item.action]||item.action}}</td>
      <td data-label="对象" class="break-all">{{item.subject||'—'}} {{item.revision?'v'+item.revision:''}} {{item.target?' → '+item.target:''}}</td>
      <td data-label="耗时">{{item.duration}} ms</td>
      <td data-label="结果" :class="item.status>=400||item.code>=4000?'text-rose-600':'text-emerald-700'">{{item.status>=400?'HTTP '+item.status:item.code===3001?'空结果':item.code||'成功'}}</td>
      <td data-label="追踪号">
       <span v-if="item.traceId" class="inline-flex items-center gap-1 min-w-0">
        <code v-tip="item.traceId" class="select-all text-xs truncate max-w-[14ch]">{{item.traceId}}</code>
        <CopyButton class="op-icon" hint="复制追踪号" :text="item.traceId"/>
       </span>
       <span v-else>—</span>
      </td>
     </tr>
    </tbody>
   </table>
   <p v-if="busy" role="status" class="text-slate-500 text-center py-4">读取中…</p>
   <EmptyState v-else-if="!error&&!entries.length" text="暂无匹配记录"/>
  </div>
  <nav v-if="entries.length" aria-label="指标记录分页" class="pager">
   <span class="mr-auto">第 {{stack.length}} 页 · 本页 {{entries.length}} 条</span>
   <button type="button" class="minor" :disabled="busy||stack.length===1" @click="load(stack.slice(0,-1))">上一页</button>
   <button type="button" class="minor" :disabled="busy||!next" @click="load([...stack,next])">下一页</button>
  </nav>
 </section>
</template>
