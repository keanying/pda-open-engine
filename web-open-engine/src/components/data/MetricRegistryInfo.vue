<!--
[INPUT]: 当前任务或接口、可见本体、账号权限、确认操作及目标账号。
[OUTPUT]: 展示业务口径与当前账号的订阅状态。按需查看冻结版本，确认目标账号的订阅变更与停用。
[POS]: MetricRegistry 的单项管理页。危险操作与接口调试分离，不持有密钥或响应。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {can,identity} from '../../store/identity.js'
import {labels} from '../../store/catalog.js'
import {modes,batchNotice,groupSummary} from './metricPlan.js'
import CopyButton from './CopyButton.vue'

const props=defineProps({item:Object,api:Boolean,book:Object,owner:Boolean,editable:Boolean,levels:Array})
const account=defineModel('account',{type:String})
const confirm=defineModel('confirmation',{type:String})
const emit=defineEmits(['edit','command'])
const label=props.api?'接口':'任务'
const query=computed(()=>props.item.query)
const concepts=computed(()=>Object.fromEntries(props.book.concepts.map(c=>[c.code,c])))
const names=computed(()=>new Map(labels.map(([name,k])=>[k,name])))
const dimension=k=>concepts.value[k]?.body?.name||k
const groups=computed(()=>query.value&&groupSummary(query.value,concepts.value,props.item.timeGrains))
const canCalculate=computed(()=>props.editable&&!props.item.disabled&&!props.item.stale&&!props.item.job&&props.item.mode!=='realtime')
const stateNote=computed(()=>batchNotice(props.item.refresh?.state,props.item.refresh?.batch))
const versions=group=>Object.entries(group||{}).map(([k,v])=>k+' v'+v).join('、')
</script>
<template>
 <section class="record-info">
  <header>
   <strong>{{label}}信息</strong>
   <button v-if="canCalculate" type="button" class="minor" :disabled="!book.ready" @click="emit('command','refresh')">立即计算</button>
   <button v-if="editable" type="button" class="minor" @click="emit('edit')"><i aria-hidden="true" class="fa-solid fa-pen-to-square"></i>{{item.disabled?'重新启用':'编辑'}}</button>
  </header>
  <p v-if="item.disabled" class="notice">当前{{label}}已停用。</p>
  <p v-else-if="item.stale" class="notice">依赖版本已变更，请先复核本体映射或计算任务。</p>
  <p v-else-if="!query" class="notice">当前账号缺少数据权限，请联系负责人。</p>
  <p v-if="query&&stateNote" role="status" class="notice">{{stateNote}}</p>
  <dl>
   <div><dt>{{label}}编码</dt><dd><code>{{item.code}}</code><CopyButton class="op-icon" :text="item.code" :hint="'复制'+label+'编码'"/></dd></div>
   <div><dt>负责人</dt><dd>{{item.owner}}</dd></div>
   <div><dt>当前版本</dt><dd>v{{item.revision}}</dd></div>
   <div><dt>计算方式</dt><dd>{{modes[item.mode]}}<span v-if="item.mode==='scheduled'">每 {{item.interval}} 分钟</span></dd></div>
   <template v-if="query">
    <div v-if="item.job"><dt>引用任务</dt><dd>{{book.jobs?.find(t=>t.code===item.job.code)?.name||item.job.code}} v{{item.job.revision}}</dd></div>
    <div v-if="item.refresh?.ready"><dt>最近成功</dt><dd>{{new Date(item.refresh.ready).toLocaleString('zh-CN',{hour12:false})}}</dd></div>
    <div class="line"><dt>输出指标</dt><dd>{{query.metrics.map(k=>names.get(k)||k).join('、')}}</dd></div>
    <div><dt>默认分组</dt><dd>{{groups}}</dd></div>
    <div v-if="levels.length"><dt>可查层级</dt><dd>{{levels.map(l=>l.name).join(' → ')}}</dd></div>
    <div v-for="(v,k) in query.where" :key="k" class="line"><dt>固定条件</dt><dd>{{dimension(k)}} ∈ {{v.join('、')}}</dd></div>
    <div v-if="item.parameters?.length" class="line"><dt>开放筛选</dt><dd>{{item.parameters.map(dimension).join('、')}}</dd></div>
   </template>
  </dl>
  <details v-if="query">
   <summary>版本与依赖</summary>
   <dl>
    <div v-if="item.job" class="line"><dt>任务版本</dt><dd>{{item.job.code}} v{{item.job.revision}}</dd></div>
    <div v-if="query.hierarchy" class="line"><dt>层级版本</dt><dd>{{query.hierarchy.code}} v{{query.hierarchy.revision}}</dd></div>
    <div v-if="query.concepts" class="line"><dt>本体版本</dt><dd>{{versions(query.concepts)}}</dd></div>
    <div class="line"><dt>冻结版本</dt><dd>{{versions(query.versions)||query.metrics.join('、')}}</dd></div>
    <div v-if="item.refresh?.batch" class="line"><dt>目录批次</dt><dd><code>{{item.refresh.batch}}</code><CopyButton class="op-icon" :text="item.refresh.batch" hint="复制目录批次"/></dd></div>
   </dl>
  </details>
  <section v-if="api&&!item.disabled" class="block-info">
   <header><strong>版本订阅</strong><span :class="item.subscribed?'ok':''">当前账号 {{identity.user.id}} · {{item.subscribed?'已订阅':'未订阅'}}</span></header>
   <template v-if="can('grant')">
    <div class="line-actions">
     <input v-model.trim="account" class="field" aria-label="订阅账号 ID" placeholder="输入订阅账号 ID" @input="confirm=''">
     <button type="button" class="minor" :disabled="!account||!!item.stale" @click="confirm='grant'">授权订阅</button>
     <button type="button" class="op-danger" :disabled="!account" @click="confirm='remove'">撤销订阅</button>
    </div>
   </template>
   <p v-else-if="!item.subscribed">请联系权限管理员，为 {{identity.user.id}} 授权订阅 v{{item.revision}}。</p>
  </section>
  <div v-if="owner&&!item.disabled&&!confirm" class="block-info">
   <button type="button" class="op-danger" @click="confirm='disable'">停用{{label}}</button>
  </div>
  <div v-if="confirm" class="notice line-actions">
   <p>{{confirm==='disable'?'停用后将停止刷新，引用方无法继续读取。':(confirm==='grant'?'授权 ':'撤销 ')+account+' 对 v'+item.revision+' 的订阅。'}}</p>
   <button type="button" class="minor" @click="confirm=''">取消</button>
   <button type="button" class="primary" :class="{danger:confirm!=='grant'}" @click="emit('command',confirm)">确认</button>
  </div>
 </section>
</template>
<style scoped>
.record-info{color:var(--metric-ink);font-size:13px;line-height:1.6;display:grid;gap:18px;padding-bottom:4px}
header,.line-actions,dd{display:flex;align-items:center;flex-wrap:wrap;gap:10px}
header strong{font-size:15px;margin-right:auto}
header span,.block-info p,dt{color:var(--metric-muted)}
header .ok{color:var(--metric-ok)}
dl{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(300px,100%),1fr));gap:14px 24px}
dl div{display:grid;grid-template-columns:78px minmax(0,1fr);align-items:baseline}
.line{grid-column:1/-1}
dd{min-width:0;overflow-wrap:anywhere;gap:5px}
code{font-size:12px;min-width:0}
details{background:var(--metric-surface);padding:12px 15px;border-radius:7px;min-width:0}
summary{cursor:pointer;color:#485771}
details dl{margin-top:16px}
.block-info{padding-top:16px;border-top:1px solid var(--metric-line)}
.block-info p,.block-info .line-actions{margin-top:10px}
.notice{background:#fffaeb;color:#8e4709;padding:12px;border-radius:6px}
.notice p{margin-right:auto}
.field{width:min(260px,100%);font-size:13px;margin:0}
.minor,.primary{height:32px;font-size:13px}
</style>
