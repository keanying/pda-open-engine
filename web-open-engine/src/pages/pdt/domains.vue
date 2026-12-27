<!--
[INPUT]: mock/catalog 的业务域 / 数据域文件夹、模型、标签定义。
[OUTPUT]: 数据领域：左侧可收起的文件夹树（DomainTree：业务域为第 1 层，数据域最多嵌套到第 5 层，右键更名 / 删除 / 移动，有内容时删除置灰）；右侧不再显示文件夹头部卡片（路径、名称、编码、负责人、计数都不展示，更名 / 移动 / 删除 / 新建下级走左侧树的悬停按钮和右键菜单）；数据域的表名匹配放在「数据模型」栏顶部；下级文件夹列表；内容按分类左右分栏：数据模型 | 数据标签（业务域汇总其下全部内容并显示所在文件夹）。模型可归入、移动；标签可在弹窗中新建、编辑定义（TagEditor，不跳转标签定义页）、移动到别的文件夹。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；资产组织的起点。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import DomainTree from '../../components/business/DomainTree.vue'
import ModelDetail from '../../components/business/ModelDetail.vue'
import TagDetail from '../../components/business/TagDetail.vue'
import TagEditor from '../../components/business/TagEditor.vue'
import {domainTree,flatDomains,findDomain,domainPath,subtree,models,modelsIn,tagsIn,tagsOf,tagDomain,matchDomain,moveModel,moveTag,M} from '../../mock/catalog'
import {commit,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {go} from '../../store/workspace'
const tree=ref()
const first=domainTree()[0]
const node=ref(first?.children[0]?'d:'+first.children[0].name:first?'b:'+first.name:'')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const business=computed(()=>kind.value==='b'?domainTree().find(b=>b.name===name.value):domainTree().find(b=>b.name===findDomain(name.value)?.business))
const domain=computed(()=>kind.value==='d'?findDomain(name.value):null)
const current=computed(()=>domain.value||business.value)
const children=computed(()=>current.value?.children||[])
// 内容：数据域看直接内容；业务域汇总其下全部数据域
const scope=computed(()=>kind.value==='d'?[name.value]:flatDomains(name.value).map(d=>d.name))
const shownModels=computed(()=>scope.value.flatMap(d=>modelsIn(d)))
const shownTags=computed(()=>scope.value.flatMap(d=>tagsIn(d)))
const all=d=>subtree(d)
const countIn=d=>({models:all(d).reduce((n,x)=>n+modelsIn(x).length,0),tags:all(d).reduce((n,x)=>n+tagsIn(x).length,0)})
const count=(k,n)=>k==='b'?flatDomains(n.name).reduce((s,d)=>s+modelsIn(d.name).length,0):countIn(n.name).models
const model=ref(''),tag=ref(''),editor=ref(null)
// 归入模型：从「未划分」或「待确认」的模型中勾选
const dialog=ref(),picked=ref([])
const free=computed(()=>models().filter(m=>!m.values[M.domain]||m.values[M.assign]==='待确认'))
const suggested=computed(()=>kind.value==='d'?models().filter(m=>m.values[M.domain]===name.value&&m.values[M.assign]==='待确认'):[])
function confirmSuggested(){for(const m of suggested.value)commit('models',{...m,values:m.values.map((v,i)=>i===M.assign?'已确认':v)})}
// 表名匹配
const ruleEdit=ref(false),ruleDraft=ref('')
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
 <PageHeader title="数据领域" desc="业务域下按文件夹（数据域）归类模型和标签，最多 5 层；右键文件夹可更名、删除、移动。"/>
 <SideLayout title="数据领域" width="220px" :count="domainTree().length">
  <template #actions><button class="op-icon" v-tip="'新建业务域'" aria-label="新建业务域" @click.stop="tree.add('')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button></template>
  <template #side><DomainTree ref="tree" v-model="node" editable :count="count"/></template>

  <EmptyState v-if="!current" text="还没有业务域" hint="点左上角「+」新建业务域，再在业务域下新建文件夹"/>
  <div v-else class="space-y-4">
   <!-- 下级文件夹 -->
   <section v-if="children.length||kind==='b'" class="panel">
    <div class="flex items-center gap-2 mb-3"><h2 class="font-semibold mr-auto">文件夹 <small class="text-xs text-slate-400 font-normal">{{children.length}}</small></h2></div>
    <div v-if="children.length" class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
     <button v-for="d in children" :key="d.id" class="flex items-center gap-3 rounded-lg border border-slate-100 px-3 py-2.5 text-left hover:border-brand-200 hover:bg-brand-50/40" @click.stop="node='d:'+d.name">
      <i aria-hidden="true" class="fa-solid fa-folder text-amber-300 text-lg"></i>
      <span class="min-w-0 flex-1"><b class="block truncate text-sm font-medium text-slate-800">{{d.name}}</b><small class="text-11 text-slate-400">模型 {{countIn(d.name).models}} · 标签 {{countIn(d.name).tags}}<template v-if="d.children.length"> · 子文件夹 {{d.children.length}}</template></small></span>
     </button>
    </div>
    <EmptyState v-else text="还没有文件夹" hint="文件夹（数据域）用来归类模型和标签"><button class="primary" @click.stop="tree.add(node)">新建文件夹</button></EmptyState>
   </section>

   <!-- 内容：数据模型 | 数据标签 -->
   <div id="folder-content" class="grid gap-4 xl:grid-cols-2 items-start">
    <section id="folder-models" class="panel min-w-0">
     <div class="flex flex-wrap items-center gap-2 mb-3">
      <h2 class="font-semibold mr-auto"><i aria-hidden="true" class="fa-solid fa-table text-sky-500 mr-1.5"></i>数据模型 <small class="text-xs text-slate-400 font-normal">{{shownModels.length}}</small></h2>
      <button v-if="kind==='d'" class="minor" @click.stop="assign"><i aria-hidden="true" class="fa-solid fa-right-to-bracket text-xs"></i>归入模型<span v-if="free.length" class="pill">{{free.length}}</span></button>
     </div>
    <div v-if="domain" id="domain-rule" class="mb-3 flex flex-wrap items-center gap-2 text-xs" @click.stop>
      <span class="text-slate-500">表名匹配</span>
      <template v-if="!ruleEdit"><code class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-700">{{domain.rule||'未设置'}}</code><span v-if="domain.rule" class="text-slate-400">现有 {{hits}} 张表命中</span><button class="op" @click="editRule">编辑</button></template>
      <form v-else class="flex items-center gap-2" @submit.prevent="saveRule"><input v-model="ruleDraft" class="control !h-7 w-52 font-mono" placeholder="如 *_order_*，多条用逗号分隔" aria-label="表名匹配"><button class="primary !h-7">保存</button><button type="button" class="minor !h-7" @click="ruleEdit=false">取消</button></form>
      <InfoTip text="同步数据源表时，表名命中的新表会预划分到本数据域并标为「待确认」，确认后进入目录。* 为通配；命中多个数据域时取匹配文字最长的一条。"/>
     </div>
     <div v-if="suggested.length" id="suggested" class="mb-3 flex flex-wrap items-center gap-2 rounded-lg border border-amber-200 bg-amber-50/60 px-3 py-2 text-xs text-amber-800" @click.stop>
      <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i><span>按表名匹配，<b>{{suggested.map(m=>m.values[0]).join('、')}}</b> 待确认归入</span>
      <button class="primary !h-7 ml-auto" @click="confirmSuggested">确认归入</button><button class="minor !h-7" @click="go('models')">去模型管理</button>
     </div>
     <div v-if="shownModels.length" class="overflow-x-auto -mx-1 px-1"><table class="semi-table w-full text-sm">
      <thead><tr><th class="text-left">模型</th><th v-if="kind==='b'" class="text-left">文件夹</th><th class="text-left">数据源</th><th class="text-left">等级</th><th class="text-right">标签</th><th class="text-right">操作</th></tr></thead>
      <tbody><tr v-for="m in shownModels" :key="m.id" class="cursor-pointer" tabindex="0" @click="model=m.values[0]" @keydown.enter="model=m.values[0]">
       <td><b class="cell-link">{{m.values[0]}}</b><code class="block text-11 text-slate-400">{{m.values[M.table]}}</code></td>
       <td v-if="kind==='b'" class="text-slate-500 whitespace-nowrap">{{m.values[M.domain]}}</td>
       <td class="whitespace-nowrap">{{m.values[M.source]}}</td><td>{{m.values[M.level]}}</td><td class="text-right tabular-nums">{{tagsOf(m.values[0]).length}}</td>
       <td class="text-right whitespace-nowrap"><button class="op" @click.stop="startMove('模型',m.values[0])">移动</button></td>
      </tr></tbody>
     </table></div>
     <EmptyState v-else :text="kind==='b'?'这个业务域下还没有模型':'这个文件夹还没有模型'" hint="新增数据源后，表会出现在模型管理中，可在数据域里归入"><button v-if="kind==='d'" class="primary" @click.stop="assign">归入模型</button></EmptyState>
    </section>
    <section id="folder-tags" class="panel min-w-0">
     <div class="flex flex-wrap items-center gap-2 mb-3">
      <h2 class="font-semibold mr-auto"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500 mr-1.5"></i>数据标签 <small class="text-xs text-slate-400 font-normal">{{shownTags.length}}</small></h2>
      <button class="primary" :disabled="!shownModels.length" :title="shownModels.length?'':'先归入模型，标签要挂在模型上'" @click.stop="newTag"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
     </div>
     <div v-if="shownTags.length" class="overflow-x-auto -mx-1 px-1"><table class="semi-table w-full text-sm">
      <thead><tr><th class="text-left">标签</th><th class="text-left">类型</th><th class="text-left">状态</th><th class="text-right">操作</th></tr></thead>
      <tbody><tr v-for="t in shownTags" :key="t.id" class="cursor-pointer" tabindex="0" @click="tag=t.values[0]" @keydown.enter="tag=t.values[0]">
       <td><b class="cell-link">{{t.values[0]}}</b><span class="block text-11 text-slate-400 truncate max-w-[14rem]" :title="'挂载模型 '+t.values[3]"><code>{{t.values[1]}}</code> · {{t.values[3]}}</span></td><td><span class="pill">{{t.values[2]}}</span></td>
       <td class="whitespace-nowrap"><StatusTag :text="t.values[6]"/></td>
       <td class="text-right whitespace-nowrap"><button class="op" @click.stop="editTag(t.values[0])">编辑定义</button><button class="op ml-2" @click.stop="startMove('标签',t.values[0])">移动</button></td>
      </tr></tbody>
     </table></div>
     <EmptyState v-else text="还没有标签" :hint="shownModels.length?'标签基于模型字段定义，点「新建标签」在弹窗中填写':'先归入模型，再基于模型字段新建标签'"/>
    </section>
   </div>
  </div>
 </SideLayout>

 <dialog ref="dialog" class="semi-modal w-[520px]" aria-label="归入模型" @click.stop>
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
 <dialog ref="mover" class="semi-modal w-[448px]" aria-label="移动" @click.stop>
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
