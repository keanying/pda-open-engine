<!--
[INPUT]: StarCatalog 按会话环境读取 StarRocks 目录。以下为个人目录。当前账号的数据授权、本地业务域 / 数据域、已确认划分的模型和标签；ModelView 的数据阅览、字段、标签与血缘。
[OUTPUT]: 联机环境优先显示共享资产。个人视图提供以下操作。收起显示即席目录。目录树按业务域、数据域、模型组织。单独授权的标签可直接打开。右侧阅览模型并提供查询和新建标签入口。窄屏将模型信息和操作分行显示。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；新建的标签在「标签定义」中维护；待确认划分和已归档的模型不进目录，来源异常的模型在树上标红并显示暂停计算的标签。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {source as catalogSource} from '../../store/catalog.js'
import {ref as toggleRef} from 'vue'
const personalView=toggleRef(false)
import {ref,computed} from 'vue'
import CatalogTree from '../../modules/pdt/CatalogTree.vue'
import ModelView from '../../modules/pdt/ModelView.vue'
import TagDetail from '../../modules/pdt/TagDetail.vue'
import TagEditor from '../../modules/pdt/TagEditor.vue'
import Dropdown from '../../components/base/dropdown/Dropdown.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import {domainTree,flatDomains,findDomain,domainPath,subtree,modelsIn,tagsOf,tags,modelSpec,modelSQL,modelRow,modelIssue,M} from '../../mock/catalog'
import {ui,go} from '../../store/workspace'
import {canModule,mayApply} from '../../store/identity'
// 默认选中第一个有模型的数据域里的第一个模型
const firstModel=flatDomains().map(d=>modelsIn(d.name)[0]).find(Boolean)
const node=ref(firstModel?'m:'+firstModel.values[0]:'')
const term=ref('')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const model=computed(()=>kind.value==='m'?name.value:'')
const row=computed(()=>modelRow(model.value)?.values||[])
// 当前数据域：选模型时取模型所在的数据域
const domainName=computed(()=>kind.value==='d'?name.value:kind.value==='m'?row.value[M.domain]:'')
const business=computed(()=>domainTree().find(b=>kind.value==='b'?b.name===name.value:b.name===findDomain(domainName.value)?.business))
const crumbs=computed(()=>domainName.value?domainPath(domainName.value).join(' › '):business.value?.name||'')
const deepModels=d=>subtree(d).reduce((n,x)=>n+modelsIn(x).length,0)
const tagCount=d=>subtree(d).reduce((n,x)=>n+modelsIn(x).reduce((k,m)=>k+tagsOf(m.values[0]).length,0),0)
// 选中数据域（没有直接模型）时列出它的下级文件夹
const folderKids=computed(()=>kind.value==='d'?findDomain(name.value)?.children||[]:business.value?.children||[])
// 按可见模型总数判断空状态。来源异常时在阅览区顶部提示。
const modelCount=computed(()=>flatDomains().reduce((n,d)=>n+modelsIn(d.name).length,0))
const matched=computed(()=>{const q=term.value.trim().toLowerCase();return flatDomains().some(d=>modelsIn(d.name).some(m=>[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(q)))})
const issue=computed(()=>model.value?modelIssue(model.value):null)
const tag=ref('')
const independent=computed(()=>tags().filter(t=>!modelRow(t.values[3]) &&
 t.values.slice(0,2).join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
// 新建标签：弹窗（SQL 新建 / 可视化新建），保存后标签挂到当前模型，数据阅览里出现该标签列
const editor=ref(null)
function newTag(mode='visual'){editor.value={model:model.value,mode}}
// 即席查询：带上当前模型的查询语句
function query(){ui.asset=model.value;ui.sql=modelSQL(model.value);go('query')}
</script>
<template>
<StarCatalog v-if="catalogSource.starrocks&&!personalView" page="tags" @personal="personalView=true"/>
<main v-else id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <button v-if="catalogSource.starrocks" type="button" class="op" @click="personalView=false"><i class="fa-solid fa-arrow-left mr-2" aria-hidden="true"></i>返回 StarRocks 共享目录</button>
 <SideLayout title="即席目录" icon="fa-folder-tree" width="232px">
  <template #head><label class="search-box !w-full" @click.stop><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="term" type="search" placeholder="搜索模型、表名或独立标签" aria-label="搜索模型"></label></template>
  <template #side>
   <CatalogTree id="domain-tree" v-model="node" :filter="term"/>
   <section v-if="independent.length" class="pt-3 border-t mt-3">
    <h3 class="px-2 text-xs font-semibold text-slate-500 mb-1">单独授权的标签</h3>
    <button v-for="t in independent" type="button" :key="t.id" class="flex items-center gap-2 text-left w-full p-2 rounded-lg hover:bg-brand-50" @click.stop="tag=t.values[0]">
      <i class="fa-solid fa-tag text-brand-500"></i>{{ t.values[0] }}
    </button>
   </section>
   <EmptyState v-if="term&&!matched&&!independent.length" text="没有匹配的模型" hint="换个关键词"/>
  </template>

  <div id="content">
   <!-- 选中业务域：列出数据域 -->
   <!-- 选中业务域或没有直接模型的数据域：列出下级文件夹 -->
   <section v-if="!modelCount" class="panel">
    <EmptyState :text="independent.length ? '从左侧选择已授权标签' : '暂无可查看的模型'"
     :hint="mayApply() ? '可分别申请模型和标签权限。' : '请联系平台管理员开通数据权限。'">
      <a v-if="mayApply()" class="minor" href="#/apply">申请数据权限</a>
    </EmptyState>
   </section>
   <section v-else-if="kind!=='m'||!node" class="panel">
    <h2 class="font-semibold mb-1">{{kind==='d'?name:business?.name||'数据目录'}}</h2>
    <p class="text-xs text-slate-500 mb-4">{{kind==='d'?crumbs:'选择文件夹，展开查看其中的模型'}}</p>
    <div v-if="folderKids.length" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
     <button v-for="d in folderKids" :key="d.id" class="text-left rounded-lg border border-slate-100 p-4 hover:border-brand-300 hover:bg-brand-50/40" @click="node=modelsIn(d.name)[0]?'m:'+modelsIn(d.name)[0].values[0]:'d:'+d.name">
      <div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-folder text-amber-300"></i><b>{{d.name}}</b></div>
      <p class="mt-1 text-xs text-slate-500">{{d.note||'暂无说明'}}</p>
      <p class="mt-3 text-xs text-slate-400">模型 {{deepModels(d.name)}} · 标签 {{tagCount(d.name)}}<template v-if="d.children.length"> · 子文件夹 {{d.children.length}}</template></p>
     </button>
    </div>
    <EmptyState v-else-if="kind==='d'" text="这个文件夹还没有模型" hint="在「模型管理」或「数据领域」中把模型归入这个文件夹"><button class="minor" @click.stop="go('domains')">去数据领域</button></EmptyState>
    <EmptyState v-else text="还没有数据域" hint="在「数据领域」中为业务域新建文件夹"><button class="minor" @click.stop="go('domains')">去数据领域</button></EmptyState>
   </section>

   <!-- 选中模型：数据阅览 / 字段 / 标签 / 血缘 -->
   <section v-else id="model-view" class="panel">
    <div class="flex flex-wrap items-start gap-3 mb-4">
     <div class="min-w-0 w-full sm:flex-1 [overflow-wrap:anywhere]">
      <p class="text-xs text-slate-400">{{crumbs}}</p>
      <h2 class="!text-base font-semibold mt-0.5">{{model}}</h2>
      <p class="text-xs text-slate-500 mt-0.5"><code>{{row[M.source]}} · {{row[M.table]}}</code> · {{row[M.level]}} · 字段 {{modelSpec(model).fields.length}} · 标签 {{tagsOf(model).length}}</p>
     </div>
     <button v-if="canModule('PDQ')" class="minor" @click.stop="query"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-xs"></i>即席查询</button>
     <Dropdown placement="bottom-end" :tag="'button'" class="new-tag">
      <template #label><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</template>
      <DropdownItem @click="newTag('visual')"><i aria-hidden="true" class="fa-solid fa-sliders dd-ico"></i><span>可视化新建<small class="block text-11 text-slate-400 font-normal">选模型、关联键和标签函数</small></span></DropdownItem>
      <DropdownItem @click="newTag('sql')"><i aria-hidden="true" class="fa-solid fa-code dd-ico"></i><span>SQL 新建<small class="block text-11 text-slate-400 font-normal">单函数或关联其他表</small></span></DropdownItem>
     </Dropdown>
    </div>
    <p v-if="issue" class="mb-3 rounded-lg border border-rose-200 bg-rose-50/70 px-3 py-2 text-xs text-rose-700" @click.stop><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i><b>{{issue.state}}</b>：暂停计算的标签 {{issue.paused.join('、')||'无'}}<button class="ml-2 underline" @click="go('models')">去模型管理处理</button></p>
    <ModelView :key="model" :model="model" @open-tag="tag=$event"/>
   </section>
  </div>
 </SideLayout>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="node='m:'+$event;tag=''"/>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</main>
</template>
