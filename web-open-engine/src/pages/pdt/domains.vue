<!--
[INPUT]: domainTree 读取账号文件夹。StarCatalog 提供获授权的模型分组。
[OUTPUT]: 同一棵树展示账号目录和模型所在域。默认显示全部表。选中节点后按来源筛选资产。
[POS]: PDT 数据领域页。联机右栏复用 StarCatalog。离线保留表名规则和资产移动。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {mergeDomainTree} from '../../modules/pdt/pdtAssets.js'
import {source as catalogSource} from '../../store/catalog.js'
import {ref,computed,nextTick,watch} from 'vue'
import DomainTree from '../../modules/pdt/DomainTree.vue'
import ModelDetail from '../../modules/pdt/ModelDetail.vue'
import TagDetail from '../../modules/pdt/TagDetail.vue'
import TagEditor from '../../modules/pdt/TagEditor.vue'
import {domainTree,flatDomains,findDomain,domainPath,subtree,models,modelsIn,tagsIn,tagsOf,tagDomain,matchDomain,moveModel,moveTag,M} from '../../mock/catalog'
import {commit,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {go} from '../../store/workspace'
const tree=ref(),catalog=ref()
const live=catalogSource.starrocks
const directory=computed(()=>live?mergeDomainTree(domainTree(),catalog.value?.groups||[]):null)
const first=live?null:domainTree()[0]
const node=ref(first?.children[0]?'d:'+first.children[0].name:first?'b:'+first.name:'')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const domain=computed(()=>kind.value==='d'?findDomain(name.value):null)
const current=computed(()=>live?directory.value.nodes.get(node.value):kind.value==='b'?domainTree().find(b=>b.name===name.value):domain.value)
// 内容：数据域看直接内容；业务域汇总其下全部数据域
const scope=computed(()=>kind.value==='d'?[name.value]:flatDomains(name.value).map(d=>d.name))
const shownModels=computed(()=>scope.value.flatMap(d=>modelsIn(d)))
const shownTags=computed(()=>scope.value.flatMap(d=>tagsIn(d)))
const count=(k,n)=>{
 if(live)return n.codes.length
 const names=k==='b'?flatDomains(n.name).map(d=>d.name):subtree(n.name)
 return names.reduce((sum,d)=>sum+modelsIn(d).length,0)
}
const tab=ref('models')
const tabs=computed(()=>[
 {key:'models',label:'数据模型',icon:'fa-table',count:shownModels.value.length},
 {key:'tags',label:'数据标签',icon:'fa-tag',count:shownTags.value.length}
])
function navigateTabs(event){
 const keys=tabs.value.map(t=>t.key)
 const i=keys.indexOf(tab.value)
 const index={ArrowLeft:(i+keys.length-1)%keys.length,ArrowRight:(i+1)%keys.length,Home:0,End:keys.length-1}[event.key]
 if(index===undefined)return
 event.preventDefault()
 tab.value=keys[index]
 event.currentTarget.children[index].focus()
}
const model=ref(''),tag=ref(''),editor=ref(null)
// 归入模型：从「未划分」或「待确认」的模型中勾选
const dialog=ref(),picked=ref([])
const free=computed(()=>models().filter(m=>!m.values[M.domain]||m.values[M.assign]==='待确认'))
const suggested=computed(()=>kind.value==='d'?models().filter(m=>m.values[M.domain]===name.value&&m.values[M.assign]==='待确认'):[])
function confirmSuggested(){for(const m of suggested.value)commit('models',{...m,values:m.values.map((v,i)=>i===M.assign?'已确认':v)})}
// 表名匹配
const ruleEdit=ref(false),ruleDraft=ref('')
watch(node,()=>{ruleEdit.value=false;ruleDraft.value=''})
function editRule(){ruleDraft.value=domain.value.rule;ruleEdit.value=true}
function saveRule(){
 const row=list('domains',resources.domains.seed).find(r=>r.id===domain.value.id)
 commit('domains',{...row,values:row.values.map((v,i)=>i===5?ruleDraft.value.trim():v)});ruleEdit.value=false
}
const hits=computed(()=>kind.value==='d'?models().filter(m=>matchDomain(m.values[M.table])?.domain===name.value).length:0)
async function assign(){picked.value=[];await nextTick();dialog.value.showModal()}
function save(){for(const n of picked.value)moveModel(n,name.value);dialog.value.close()}
// 移动模型 / 标签到别的数据域
const mover=ref(),moving=ref(null),dest=ref('')
const folders=computed(()=>flatDomains().map(d=>({name:d.name,depth:d.depth,label:domainPath(d.name).join(' › ')})))
async function startMove(kind,item){moving.value={kind,name:item,from:kind==='模型'?models().find(m=>m.values[0]===item)?.values[M.domain]:tagDomain(item)};dest.value='';await nextTick();mover.value.showModal()}
function doMove(){(moving.value.kind==='模型'?moveModel:moveTag)(moving.value.name,dest.value);mover.value.close()}
const newTag=()=>editor.value={model:shownModels.value[0]?.values[0]||''}
const editTag=t=>editor.value={name:t}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="数据领域" :desc="live?'按业务域和数据域筛选模型与标签。已采集模型的归属在同步模型时修改。':'按文件夹归类模型和标签，最多 5 层。右键文件夹可更名、删除或移动。'"/>
 <SideLayout title="数据领域" width="220px" :count="directory?.roots.length??domainTree().length">
  <template v-if="live" #head><button type="button" class="op" :aria-pressed="!current" @click.stop="node=''">全部数据域</button></template>
  <template #actions><button class="op-icon" v-tip="'新建业务域'" aria-label="新建业务域" @click.stop="tree.add('')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button></template>
  <template #side><DomainTree ref="tree" v-model="node" editable :count="count" :directory="directory"/></template>

  <StarCatalog v-if="live" ref="catalog" page="domains" :domain="current" @model-saved="node=''"/>
  <EmptyState v-else-if="!current" text="还没有业务域" hint="点左上角「+」新建业务域，再在业务域下新建文件夹"/>
  <section v-else id="folder-content" class="panel min-w-0">
   <div class="flex flex-wrap items-center gap-x-4 gap-y-2 mb-4 border-b border-slate-100">
    <div class="semi-tabs !border-0 mr-auto" role="tablist" aria-label="领域资产" @keydown="navigateTabs">
     <button v-for="t in tabs" :id="'tab-'+t.key" :key="t.key" type="button" role="tab" :aria-selected="tab===t.key" :aria-controls="'folder-'+t.key" :tabindex="tab===t.key?0:-1" :class="{on:tab===t.key}" @click="tab=t.key">
      <i aria-hidden="true" class="fa-solid" :class="t.icon"></i>{{t.label}}<small class="text-xs text-slate-400 font-normal tabular-nums">{{t.count}}</small>
     </button>
    </div>
    <button v-if="kind==='b'&&!current.children.length" class="minor mb-1" @click.stop="tree.add(node)"><i aria-hidden="true" class="fa-solid fa-folder-plus text-xs"></i>新建文件夹</button>
    <button v-else-if="tab==='models'&&domain" class="minor mb-1" @click.stop="assign"><i aria-hidden="true" class="fa-solid fa-right-to-bracket text-xs"></i>归入模型<span v-if="free.length" class="pill">{{free.length}}</span></button>
    <button v-else-if="tab==='tags'" class="primary mb-1" :disabled="!shownModels.length" :title="shownModels.length?'':'先归入模型，标签要挂在模型上'" @click.stop="newTag"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
   </div>
   <div v-show="tab==='models'" id="folder-models" role="tabpanel" aria-labelledby="tab-models">
     <div v-if="domain" id="domain-rule" class="mb-3 flex flex-wrap items-center gap-2 text-xs" @click.stop>
      <span class="text-slate-500">表名匹配</span>
      <template v-if="!ruleEdit"><code class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-700">{{domain.rule||'未设置'}}</code><span v-if="domain.rule" class="text-slate-400">现有 {{hits}} 张表命中</span><button class="op" @click="editRule">编辑</button></template>
      <form v-else class="flex flex-wrap items-center gap-2" @submit.prevent="saveRule"><input v-model="ruleDraft" class="control !h-7 w-52 font-mono" placeholder="如 *_order_*，多条用逗号分隔" aria-label="表名匹配"><button class="primary !h-7">保存</button><button type="button" class="minor !h-7" @click="ruleEdit=false">取消</button></form>
      <InfoTip text="同步数据源表时，表名命中的新表会预划分到本数据域并标为「待确认」，确认后进入目录。* 为通配；命中多个数据域时取匹配文字最长的一条。"/>
     </div>
     <div v-if="suggested.length" id="suggested" class="mb-3 flex flex-wrap items-center gap-2 rounded-lg border border-amber-200 bg-amber-50/60 px-3 py-2 text-xs text-amber-800" @click.stop>
      <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i><span>按表名匹配，<b>{{suggested.map(m=>m.values[0]).join('、')}}</b> 待确认归入</span>
      <button class="primary !h-7 ml-auto" @click="confirmSuggested">确认归入</button><button class="minor !h-7" @click="go('models')">去模型管理</button>
     </div>
     <div v-if="shownModels.length" class="overflow-x-auto -mx-1 px-1"><table class="semi-table w-full text-sm">
      <thead><tr><th class="text-left">模型</th><th v-if="kind==='b'" class="text-left">文件夹</th><th class="text-left">数据源</th><th class="text-left">等级</th><th class="text-right">标签</th><th class="text-right">操作</th></tr></thead>
      <tbody><tr v-for="m in shownModels" :key="m.id" class="cursor-pointer" tabindex="0" @click="model=m.values[0]" @keydown.enter.self="model=m.values[0]">
       <td><b class="cell-link">{{m.values[0]}}</b><code class="block text-11 text-slate-400">{{m.values[M.table]}}</code></td>
       <td v-if="kind==='b'" class="text-slate-500 whitespace-nowrap">{{m.values[M.domain]}}</td>
       <td class="whitespace-nowrap">{{m.values[M.source]}}</td><td>{{m.values[M.level]}}</td><td class="text-right tabular-nums">{{tagsOf(m.values[0]).length}}</td>
       <td class="text-right whitespace-nowrap"><button class="op" @click.stop="startMove('模型',m.values[0])">移动</button></td>
      </tr></tbody>
     </table></div>
     <EmptyState v-else :text="kind==='b'?'这个业务域下还没有模型':'这个文件夹还没有模型'" hint="新增数据源后，表会出现在模型管理中，可在数据域里归入"/>
   </div>
   <div v-show="tab==='tags'" id="folder-tags" role="tabpanel" aria-labelledby="tab-tags">
     <div v-if="shownTags.length" class="overflow-x-auto -mx-1 px-1"><table class="semi-table w-full text-sm">
      <thead><tr><th class="text-left">标签</th><th class="text-left">类型</th><th class="text-left">状态</th><th class="text-right">操作</th></tr></thead>
      <tbody><tr v-for="t in shownTags" :key="t.id" class="cursor-pointer" tabindex="0" @click="tag=t.values[0]" @keydown.enter.self="tag=t.values[0]">
       <td><b class="cell-link">{{t.values[0]}}</b><span class="block text-11 text-slate-400 truncate max-w-[14rem] lg:max-w-[30rem]" :title="'挂载模型 '+t.values[3]"><code>{{t.values[1]}}</code> · {{t.values[3]}}</span></td><td><span class="pill">{{t.values[2]}}</span></td>
       <td class="whitespace-nowrap"><StatusTag :text="t.values[6]"/></td>
       <td class="text-right whitespace-nowrap"><button class="op" @click.stop="editTag(t.values[0])">编辑定义</button><button class="op ml-2" @click.stop="startMove('标签',t.values[0])">移动</button></td>
      </tr></tbody>
     </table></div>
     <EmptyState v-else text="还没有标签" :hint="shownModels.length?'标签基于模型字段定义，点「新建标签」在弹窗中填写':'先归入模型，再基于模型字段新建标签'"/>
   </div>
  </section>
 </SideLayout>

 <dialog v-if="!live" ref="dialog" class="semi-modal w-[520px]" aria-label="归入模型" @click.stop>
  <form @submit.prevent="save">
   <header class="semi-modal-h"><h2>归入「{{name}}」</h2></header>
   <div class="semi-modal-b">
    <p class="text-xs text-slate-500 mb-3">以下是未划分或待确认的模型（来自已登记数据源的表）。</p>
    <div v-if="free.length" class="max-h-72 overflow-y-auto divide-y divide-slate-100 rounded-lg border border-slate-100">
     <label v-for="m in free" :key="m.id" class="flex items-center gap-3 px-3 py-2.5 text-sm hover:bg-slate-50"><input type="checkbox" v-model="picked" :value="m.values[0]"><span class="flex-1"><b>{{m.values[0]}}</b><code class="block text-11 text-slate-400">{{m.values[M.source]}} · {{m.values[M.table]}}</code></span><span class="text-11 text-slate-400">{{m.values[M.assign]==='待确认'?'建议 '+m.values[M.domain]:'未划分'}}</span></label>
    </div>
    <EmptyState v-else text="没有未划分的模型" hint="新增数据源并采集元数据后，新表会出现在这里"/>
   </div>
   <footer class="semi-modal-f"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!picked.length">归入 {{picked.length||''}} 个模型</button></footer>
  </form>
 </dialog>
 <dialog v-if="!live" ref="mover" class="semi-modal w-[448px]" aria-label="移动" @click.stop>
  <form v-if="moving" @submit.prevent="doMove">
   <header class="semi-modal-h"><h2>移动{{moving.kind}}「{{moving.name}}」</h2></header>
   <div class="semi-modal-b">
    <p class="text-xs text-slate-500 mb-2">当前在「{{moving.from||'未划分'}}」。{{moving.kind==='标签'?'标签仍挂在原模型上，只改变在目录中的位置。':'模型下的标签默认跟着模型一起移动。'}}</p>
    <div class="max-h-72 overflow-y-auto rounded-lg border border-slate-100 py-1">
     <label v-for="f in folders" :key="f.name" class="flex items-center gap-2 px-3 py-1.5 text-sm hover:bg-slate-50 cursor-pointer" :class="{'opacity-40 pointer-events-none':f.name===moving.from}" :style="{paddingLeft:(f.depth*12)+'px'}"><input type="radio" v-model="dest" :value="f.name" :disabled="f.name===moving.from"><i aria-hidden="true" class="fa-solid fa-folder text-amber-300"></i><span class="truncate">{{f.name}}</span><small class="ml-auto text-11 text-slate-400 truncate max-w-[50%]">{{f.label.split(' › ').slice(0,-1).join(' › ')}}</small></label>
    </div>
   </div>
   <footer class="semi-modal-f"><button type="button" class="minor" @click="mover.close()">取消</button><button class="primary" :disabled="!dest">移动</button></footer>
  </form>
 </dialog>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''" @edit="editTag($event);tag=''"/>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</main>
</template>
