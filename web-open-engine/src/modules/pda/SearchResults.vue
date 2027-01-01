<!--
[INPUT]: PDD 接口行、关键词、类型、等级、登录账号的收藏和实时授权状态。
[OUTPUT]: 资产表格：点击行打开详情（模型看字段与数据阅览，字段仅定位到实际所属模型，标签看口径与血缘，API 看请求与返回），行内主操作、按类型跳转查询、订阅或申请权限，支持收藏，按表格宽度隐藏次要列，分页贴底。
[POS]: 数据资产、我的资产共用（types 限定类型、groups 限定数据域范围），传递查询上下文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import ModelDetail from '../pdt/ModelDetail.vue'
import TagDetail from '../pdt/TagDetail.vue'
import ApiDetail from '../pdd/ApiDetail.vue'
import {fieldModel} from '../../mock/catalog'
import {mock} from '../../mock/mock'
import {resources} from '../../mock/resources'
import {ui,go} from '../../store/workspace'
// types 限定资产类型（数据资产页只看模型和标签）
const props=defineProps({groups:Array,tab:String,domain:String,kind:String,query:String,types:Array})
const emit=defineEmits(['reset'])
// 清空筛选：交给父组件（数据资产 / 我的资产）清空自己的筛选；无 tab 时清空全局条件
function reset(){if(props.tab)return emit('reset');Object.assign(ui,{type:'全部',keyword:'',level:'',domains:[],owner:'',access:'全部'})}
const page=ref(1),size=ref(10)
import {favorites,favorite,matchesTab} from './ownership.js'
const results=computed(()=>props.tab
 ?mock.search(props.query,props.kind,'',ui.records).filter(x=>
   (!props.types||props.types.includes(x.type))&&(!props.groups||props.groups.includes(x.domain))&&
   (!props.domain||x.domain===props.domain)&&matchesTab(x,props.tab,mock.currentUser.name))
 :mock.search(ui.keyword,ui.type,ui.level,ui.records).filter(x=>
   (!ui.domains.length||ui.domains.includes(x.domain))&&x.owner.includes(ui.owner.trim())&&
   (ui.access==='全部'||x.access===ui.access)))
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
 ui.asset=item.type==='字段' ? fieldModel(item.code) : item.name
 ui.sql=''
 if(target==='apply')ui.accessIntent={kind:item.type==='标签'?'tag':'model',asset:item.code}
 go(target)
}
const primary=item=>item.type==='API'?['接口文档','documentation']:item.type==='标签'?['用标签分析','analysis']:['模型查询','modelQuery']
const look={标签:['fa-tag','bg-brand-500'],模型:['fa-table','bg-sky-500'],字段:['fa-table-columns','bg-teal-500'],API:['fa-code','bg-slate-800']}
const source={标签:'definition',模型:'models',API:'endpoints'}
// 表格「属性」列展示的属性：标签取类型/模型/状态，模型取数据源/业务域/数据域，API 取方法/版本/状态
const extras=item=>{
 const key=source[item.type]; if(!key||!item.values)return []
 const pick={definition:[2,3,6],models:[2,3,4],endpoints:[2,3,4]}[key]
 return pick.map(i=>[resources[key].columns[i],item.values[i]]).filter(([,v])=>v)
}
// 点击行打开对应详情：模型看字段和数据阅览，字段打开所在模型并定位该字段，标签看口径与血缘，API 看请求与返回
const detail=ref(null)
function show(item){
 if(item.type==='字段'){
  const name=fieldModel(item.code)
  if(name)detail.value={kind:'模型',name,field:item.code}
  return
 }
 detail.value={kind:item.type,name:item.name,values:item.values,api:item.api}
}
</script>
<template>
<section id="results" class="panel flex flex-col min-w-0" @click.stop>
 <div class="flex flex-wrap items-center gap-2 px-4 pt-4 pb-3 text-sm text-slate-500">
  <h2 class="font-semibold text-slate-900">资产列表</h2><span class="text-xs text-slate-400">{{results.length}}</span>
  <span v-if="!props.tab&&ui.level" class="pill">{{ui.level}}</span>
  <span v-if="!props.tab&&ui.keyword" class="pill gap-1">关键词：{{ui.keyword}}<button class="ml-0.5 text-brand-500 hover:text-brand-700" aria-label="清除关键词" @click.stop="ui.keyword=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
 </div>
 <div class="asset-wrap overflow-x-auto px-4">
 <table v-if="results.length" class="semi-table asset-table w-full text-sm">
  <thead><tr><th class="text-left">名称</th><th class="text-left c-type">类型</th><th class="text-left c-level">等级</th><th class="text-left c-desc">说明</th><th class="text-left c-attr">属性</th><th class="text-left c-owner">负责人</th><th class="text-left c-domain">数据域</th><th class="text-left c-access">权限状态</th><th class="text-right">操作</th></tr></thead>
  <tbody>
   <tr v-for="item in visible" :key="item.type+(item.apiId||item.name)" tabindex="0" :aria-label="'查看'+item.name+'详情'" class="cursor-pointer" @click="show(item)" @keydown.enter.prevent="show(item)">
    <td><div class="c-name flex items-center gap-2.5">
     <span aria-hidden="true" class="grid place-items-center w-7 h-7 shrink-0 rounded-md text-white text-xs" :class="look[item.type][1]"><i class="fa-solid" :class="look[item.type][0]"></i></span>
     <span class="min-w-0"><b class="cell-link block truncate font-medium">{{item.name}}</b><code class="block truncate text-11 text-slate-400">{{item.code}}</code></span>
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
     <button v-else class="op" @click.stop="open(item,primary(item)[1])">{{primary(item)[0]}}</button>
     <button v-if="item.type==='API' && item.values[4]==='已发布'" class="op" @click.stop="open(item,'subscriptions')">订阅管理</button>
     <button v-else-if="item.type!=='API' && item.access!=='可直接使用'" class="op" @click.stop="open(item,'apply')">申请权限</button>
     <button class="op-icon" :class="favorites.includes(item.name)?'!text-amber-500':''" :aria-label="favorites.includes(item.name)?'取消收藏':'收藏'" :title="favorites.includes(item.name)?'取消收藏':'收藏'" @click.stop="favorite(item)"><i aria-hidden="true" :class="favorites.includes(item.name)?'fa-solid fa-star':'fa-regular fa-star'"></i></button>
    </div></td>
   </tr>
  </tbody>
 </table>
 </div>
 <EmptyState v-if="!results.length" text="没有找到匹配的资产" :hint="props.tab?'换个关键词，或调整业务域、数据域和类型':'换个关键词，或调整左侧筛选条件'"><button class="minor" @click.stop="reset">清空筛选</button></EmptyState>
 <Pager class="px-4" v-model:page="page" v-model:size="size" :total="results.length" :sizes="[10,20,50]" unit="个"/>
 <ModelDetail v-if="detail?.kind==='模型'" :model="detail.name" :field="detail.field" @close="detail=null"/>
 <TagDetail v-if="detail?.kind==='标签'" :name="detail.name" @close="detail=null" @open-model="detail={kind:'模型',name:$event}"/>
 <ApiDetail v-if="detail?.kind==='API'&&detail.values" :row="detail.api||detail.values" @close="detail=null"/>
</section>
</template>
