<!--
[INPUT]: assetIndex 的授权资产与领域树。离线按账号目录筛选。
[OUTPUT]: 数据资产按全部、数据模型、数据标签切换。业务域和数据域点击展开，鼠标移出收起。数据域筛选覆盖下级目录，支持关键词搜索和清除。
[POS]: 顶栏新搜索清空旧条件。选中分类或领域后显示页内搜索。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import SearchResults from '../../modules/pda/SearchResults.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'
import Dropdown from '../../components/base/dropdown/Dropdown.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import DropdownDivider from '../../components/base/dropdown/DropdownDivider.vue'
import {subtree} from '../../mock/catalog'
import {canModule} from '../../store/identity.js'
import {useAssets} from '../../modules/pda/assetIndex.js'
import {ui} from '../../store/workspace'
const catalog=useAssets(ui)
const CATS=[['全部','全部','fa-layer-group'],['模型','数据模型','fa-table'],['标签','数据标签','fa-tag']]
const cat=ref('全部'),business=ref(''),domain=ref('')
// 全局搜索带来的关键词用一次后清掉
const query=ref(ui.keyword||'');ui.keyword=''
// 已在本页时再用顶栏搜索
watch(()=>ui.keyword,k=>{if(k){reset();query.value=k;ui.keyword=''}})
const businesses=computed(()=>catalog.tree.roots.map(b=>b.name))
const domains=computed(()=>[...catalog.tree.nodes.values()].filter(n=>n.depth>1&&(!business.value||n.business===business.value)))
const selected=computed(()=>catalog.tree.nodes.get(domain.value))
const label=node=>!business.value&&domains.value.some(d=>d.name===node.name&&d.business!==node.business)
 ?node.business+' / '+node.name:node.name
const groups=computed(()=>{
 if(!domain.value&&!business.value)return null
 if(catalog.live)return catalog.tree.nodes.get(domain.value||'b:'+business.value)?.codes||[]
 return selected.value?subtree(selected.value.name):domains.value.map(d=>d.name)
})
const types=computed(()=>cat.value==='全部'?['模型','标签']:[cat.value])
function pickBusiness(b){business.value=b;domain.value=''}
function reset(){cat.value='全部';business.value='';domain.value='';query.value=''}
const hints=['在筛选结果中查找']
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="数据资产" desc="按数据模型、数据标签分类浏览资产，可按业务域、数据域筛选。搜索「全部」时同时返回模型和标签。"><a v-if="canModule('PDT')" class="minor" href="#/tags">在标签中心管理</a></PageHeader>
 <section aria-label="资产筛选" class="panel !py-3 space-y-3 !overflow-visible [&_.dd-menu]:max-h-[min(24rem,60vh)]" @click.stop>
  <div class="flex flex-wrap items-center gap-3">
   <div class="semi-tabs !border-0 mr-auto" role="tablist" aria-label="资产分类">
    <button v-for="[k,l,ic] in CATS" :key="k" role="tab" :aria-selected="cat===k" :class="{on:cat===k}" @click="cat=k"><i aria-hidden="true" class="fa-solid" :class="ic"></i>{{l}}</button>
   </div>
   <Dropdown class="filter-dd" close-on-leave>
    <template #label><i aria-hidden="true" class="fa-solid fa-briefcase text-xs text-slate-400"></i>{{business||'全部业务域'}}</template>
    <DropdownItem :active="!business" @click="pickBusiness('')"><i aria-hidden="true" class="fa-solid fa-border-all dd-ico"></i>全部业务域</DropdownItem>
    <DropdownDivider/>
    <DropdownItem v-for="b in businesses" :key="b" :active="business===b" @click="pickBusiness(b)"><i aria-hidden="true" class="fa-solid fa-briefcase dd-ico"></i>{{b}}</DropdownItem>
   </Dropdown>
   <Dropdown class="filter-dd" close-on-leave>
    <template #label><i aria-hidden="true" class="fa-solid fa-folder text-xs text-amber-300"></i>{{selected?label(selected):'全部数据域'}}</template>
    <DropdownItem :active="!domain" @click="domain=''"><i aria-hidden="true" class="fa-solid fa-border-all dd-ico"></i>全部数据域</DropdownItem>
    <DropdownDivider/>
    <DropdownItem v-for="d in domains" :key="d.key" :active="domain===d.key" :style="{paddingLeft:16+(d.depth-2)*14+'px'}" @click="domain=d.key"><i aria-hidden="true" class="fa-solid fa-folder dd-ico text-amber-300"></i>{{label(d)}}</DropdownItem>
   </Dropdown>
   <VanishingInput v-if="cat!=='全部'||business||domain" class="w-full sm:w-[20rem]" label="搜索资产" :placeholders="hints" @submit="query=$event"/>
  </div>
  <div v-if="query||business||domain" class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
   <span>筛选</span>
   <span v-if="query" class="pill gap-1">关键词：{{query}}<button class="ml-0.5 text-brand-500" aria-label="清除关键词" @click="query=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
   <span v-if="business" class="pill gap-1">{{business}}<button class="ml-0.5 text-brand-500" aria-label="清除业务域" @click="pickBusiness('')"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
   <span v-if="selected" class="pill gap-1">{{label(selected)}}<button class="ml-0.5 text-brand-500" aria-label="清除数据域" @click="domain=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
   <button class="op" @click="reset">清空</button>
  </div>
 </section>
 <SearchResults :catalog="catalog" tab="目录" :types="types" :groups="groups" :query="query" @reset="reset"/>
</main>
</template>
