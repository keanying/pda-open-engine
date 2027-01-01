<!--
[INPUT]: assetIndex 返回的授权行、筛选条件与当前账号收藏。
[OUTPUT]: 按编码打开联机模型与标签，传递查询初值。按 API ID 打开文档和订阅。离线保留原有详情。
[POS]: PDA 数据资产与我的资产共用列表。详情复用 PDT 和 PDD，查询执行交给 PDQ。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,nextTick} from 'vue'
import {can,canModule} from '../../store/identity.js'
import ModelInspector from '../pdt/ModelInspector.vue'
import MetricWorkbench from '../../components/data/MetricWorkbench.vue'
import ModelDetail from '../pdt/ModelDetail.vue'
import TagDetail from '../pdt/TagDetail.vue'
import ApiDetail from '../pdd/ApiDetail.vue'
import {mock} from '../../mock/mock'
import {resources} from '../../mock/resources'
import {ui,go} from '../../store/workspace'
import {isFavorite,favorite,matchesTab} from './ownership.js'
const props=defineProps({catalog:Object,groups:Array,tab:String,query:String,types:Array})
const emit=defineEmits(['reset'])
const queryAllowed=canModule('PDQ')&&can('query')
const definition=ref(),analysis=ref(),detail=ref(null)
const page=ref(1),size=ref(10)
const results=computed(()=>{
 const keyword=props.query.trim().toLowerCase()
 return props.catalog.items.filter(item=>
   props.types.includes(item.type)&&matchesTab(item,props.tab,mock.currentUser.name)&&
   (!props.groups||(item.sources||[item.domain]).some(key=>props.groups.includes(key)))&&
   (!keyword||[item.name,item.code,item.description,item.apiId].some(v=>v&&String(v).toLowerCase().includes(keyword))))
})
watch(results,()=>page.value=1)
const visible=computed(()=>results.value.slice((page.value-1)*size.value,page.value*size.value))
function open(item,target){
 if(item.type==='API'){
  ui.endpoint=item.values
  ui.endpointId=item.apiId
  ui.path=item.code
  ui.method=item.values[2]
  if(target==='subscriptions')ui.subscriptionTarget=item.apiId||item.code
  return go(target)
 }
 if(item.live){
  if(item.type==='标签'){
   const query={metrics:[item.code],versions:{[item.code]:item.live.revision}}
   return analysis.value.open({asset:{query}})
  }
  ui.asset=ui.sql=''
  ui.queryModel=item.code
  return go('query')
 }
 ui.asset=item.name
 ui.sql=''
 if(target==='apply')ui.accessIntent={kind:item.type==='标签'?'tag':'model',asset:item.code}
 go(target)
}
const primary=item=>item.type==='API'?['接口文档','documentation']:item.type==='标签'?['用标签分析','analysis']:['模型查询','modelQuery']
const look={标签:['fa-tag','bg-brand-500'],模型:['fa-table','bg-sky-500'],API:['fa-code','bg-slate-800']}
const source={标签:'definition',模型:'models',API:'endpoints'}
// 表格「属性」列展示的属性：标签取类型/模型/状态，模型取数据源/业务域/数据域，API 取方法/版本/状态
const extras=item=>{
 if(item.live){
  const m=item.live
  return [['业务域',m.business],['来源',m.sources?.join('、')],['版本',m.revision?'v'+m.revision:'']].filter(([,v])=>v)
 }
 const key=source[item.type]; if(!key||!item.values)return []
 const pick={definition:[2,3,6],models:[2,3,4],endpoints:[2,3,4]}[key]
 return pick.map(i=>[resources[key].columns[i],item.values[i]]).filter(([,v])=>v)
}
async function showTag(tag){
 detail.value=null
 await nextTick()
 definition.value.open({code:tag.code})
}
function show(item){
 if(item.live&&item.type==='标签')return showTag(item)
 detail.value=item
}
</script>
<template>
<section id="results" class="panel flex flex-col min-w-0" @click.stop>
 <div class="flex flex-wrap items-center gap-2 px-4 pt-4 pb-3 text-sm text-slate-500">
  <h2 class="font-semibold text-slate-900">资产列表</h2><span class="text-xs text-slate-400">{{results.length}}</span>
  <span v-if="catalog.loading" role="status">正在读取资产…</span>
  <span v-else-if="catalog.error" role="alert" class="text-rose-600">模型和标签读取失败 <button class="op" @click="catalog.refresh">重试</button></span>
 </div>
 <div class="asset-wrap overflow-x-auto px-4">
 <table v-if="results.length" class="semi-table asset-table w-full text-sm">
  <thead><tr><th class="text-left">名称</th><th class="text-left c-type">类型</th><th class="text-left c-level">等级</th><th class="text-left c-desc">说明</th><th class="text-left c-attr">属性</th><th class="text-left c-owner">负责人</th><th class="text-left c-domain">数据域</th><th class="text-left c-access">权限状态</th><th class="text-right">操作</th></tr></thead>
  <tbody>
   <tr v-for="item in visible" :key="item.type+(item.apiId||item.code||item.name)" tabindex="0" :aria-label="'查看'+item.name+'详情'" class="cursor-pointer" @click="show(item)" @keydown.enter.self.prevent="show(item)">
    <td><div class="c-name flex items-center gap-2.5">
     <span aria-hidden="true" class="grid place-items-center w-7 h-7 shrink-0 rounded-md text-white text-xs" :class="look[item.type][1]"><i class="fa-solid" :class="look[item.type][0]"></i></span>
     <span class="min-w-0"><b class="cell-link block truncate font-medium">{{item.name}}<small v-if="item.shared" class="pill ml-1">已分享</small></b><code class="block truncate text-11 text-slate-400">{{item.code}}</code></span>
    </div></td>
    <td class="c-type"><span class="pill">{{item.type}}</span></td>
    <td class="c-level"><span class="pill !bg-slate-100 !text-slate-600">{{item.level}}</span></td>
    <td class="c-desc max-w-[16rem]"><span class="cell-text block truncate" :title="item.description">{{item.description}}</span></td>
    <td class="c-attr max-w-[14rem]"><span class="block truncate text-xs text-slate-500" :title="extras(item).map(([k,v])=>k+'：'+v).join('　')">{{extras(item).map(([,v])=>v).join(' · ')||'—'}}</span></td>
    <td class="c-owner"><UserCell :name="item.owner"/></td>
    <td class="c-domain whitespace-nowrap text-slate-600">{{item.domain}}</td>
    <td class="c-access"><StatusTag :text="item.type==='API'?item.values[4]:item.access"/></td>
    <td class="c-ops text-right whitespace-nowrap"><div class="inline-flex items-center gap-3">
     <button v-if="item.type==='API' && item.values[4]!=='已发布'" class="op" @click.stop="show(item)">查看详情</button>
     <button v-else-if="item.type==='API'||(queryAllowed&&(!item.live||item.access==='可直接使用'))" class="op" @click.stop="open(item,primary(item)[1])">{{primary(item)[0]}}</button>
     <button v-if="item.type==='API' && item.values[4]==='已发布'" class="op" @click.stop="open(item,'subscriptions')">订阅管理</button>
     <button v-else-if="!item.live && item.type!=='API' && item.access!=='可直接使用'" class="op" @click.stop="open(item,'apply')">申请权限</button>
     <button class="op-icon" :class="isFavorite(item)?'!text-amber-500':''" :aria-label="isFavorite(item)?'取消收藏':'收藏'" :title="isFavorite(item)?'取消收藏':'收藏'" @click.stop="favorite(item)"><i aria-hidden="true" :class="isFavorite(item)?'fa-solid fa-star':'fa-regular fa-star'"></i></button>
    </div></td>
   </tr>
  </tbody>
 </table>
 </div>
 <EmptyState v-if="!results.length&&!catalog.loading&&!catalog.error" text="没有找到匹配的资产" hint="换个关键词，或调整筛选条件"><button class="minor" @click.stop="emit('reset')">清空筛选</button></EmptyState>
 <Pager class="px-4" v-model:page="page" v-model:size="size" :total="results.length" :sizes="[10,20,50]" unit="个"/>
 <ModelInspector v-if="detail?.live" :initial="detail.live" :models="catalog.data.physical" :tags="catalog.data.tags" @close="detail=null" @tag="showTag"/>
 <ModelDetail v-else-if="detail?.type==='模型'" :model="detail.name" @close="detail=null"/>
 <TagDetail v-else-if="detail?.type==='标签'" :name="detail.name" @close="detail=null" @open-model="detail={type:'模型',name:$event}"/>
 <ApiDetail v-else-if="detail?.type==='API'&&detail.values" :row="detail.api||detail.values" @close="detail=null"/>
 <MetricWorkbench v-if="catalog.live" ref="definition" headless module="pdt" @closed="catalog.refresh"/>
 <MetricWorkbench v-if="catalog.live&&queryAllowed" ref="analysis" headless module="pdq"/>
</section>
</template>
