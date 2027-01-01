<!--
[INPUT]: MetricWorkbench 连接服务端指标发布与订阅。resources 提供 API 列。workspace 提供当前环境的目录树。apiService 提供 API Key。
[OUTPUT]: 收起后显示服务目录。左侧目录树（全部 / 多级目录 / 未分组；标题「+」新建目录，目录悬停「+」新建子目录、删除，点三角或目录文字可展开 / 收起），
         右侧按目录（含子目录）筛选的 API 列表；「新建 API」「配置」打开 ApiEditor 弹窗（数据标签 / 数据模型 / 自定义 SQL），「调试」打开 ApiDebug。关闭调试和详情时同步本机 Key 状态。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref,computed,nextTick,watch} from 'vue'
import DataList from "../../components/data/DataList.vue"
import ApiDetail from "../../modules/pdd/ApiDetail.vue"
import ApiEditor from "../../modules/pdd/ApiEditor.vue"
import ApiDebug from "../../modules/pdd/ApiDebug.vue"
import ApiKeyDialog from "../../modules/pdd/ApiKeyDialog.vue"
import {apiKey} from "../../mock/apiService"
import {resources} from "../../mock/resources"
import {list} from "../../store/ledger"
import {apiDirs,dirTree,dirName,ui} from "../../store/workspace"
const detail=ref(null)
const rows=list('endpoints',resources.endpoints.seed)
const UNGROUPED='__none',MAX_DEPTH=3
const current=ref('')
const folded=ref([])
const tree=computed(()=>dirTree(folded.value))
const dirOf=name=>apiDirs.list.includes(apiDirs.map[name])?apiDirs.map[name]:UNGROUPED
const within=(dir,target)=>target===dir||target.startsWith(dir+'/')
const count=dir=>rows.filter(r=>!dir||(dir===UNGROUPED?dirOf(r.values[0])===UNGROUPED:within(dir,dirOf(r.values[0])))).length
const scope=computed(()=>{const dir=current.value;if(!dir)return null;return dir===UNGROUPED?v=>dirOf(v[0])===UNGROUPED:v=>within(dir,dirOf(v[0]))})
const title=computed(()=>current.value===UNGROUPED?'未分组':current.value?dirName(current.value):'全部 API')
const toggle=path=>folded.value=folded.value.includes(path)?folded.value.filter(p=>p!==path):[...folded.value,path]
// 点有子目录的目录文字：折叠时展开并选中；已展开且选中在其中时收起；否则只选中
function pickDir(d){
 if(!d.kids)return current.value=d.path
 if(folded.value.includes(d.path)){toggle(d.path);return current.value=d.path}
 if(current.value===d.path||current.value.startsWith(d.path+'/'))return toggle(d.path)
 current.value=d.path
}
// 新建目录 / 子目录：在父目录下方出现行内输入，回车确认，Esc 或清空后失焦取消
const adding=ref(null),draft=ref(''),error=ref(''),input=ref()
async function add(parent=''){
 adding.value={parent};draft.value='';error.value=''
 if(parent)folded.value=folded.value.filter(p=>p!==parent)
 await nextTick();(Array.isArray(input.value)?input.value[0]:input.value)?.focus()
}
function confirm(){
 const name=draft.value.trim(),parent=adding.value.parent
 if(!name)return error.value='请输入目录名称'
 if(name.includes('/'))return error.value='名称不能包含 /'
 const path=parent?parent+'/'+name:name
 if(apiDirs.list.includes(path))return error.value='同级已有该目录'
 const at=apiDirs.list.indexOf(parent)
 // 插在父目录的最后一个子孙之后，保持先序
 let i=at<0?apiDirs.list.length:at+1
 while(parent&&i<apiDirs.list.length&&apiDirs.list[i].startsWith(parent+'/'))i++
 apiDirs.list.splice(i,0,path);current.value=path;adding.value=null
}
function blur(){if(!draft.value.trim())adding.value=null}
function remove(dir){
 const n=count(dir),subs=apiDirs.list.filter(p=>p!==dir&&within(dir,p)).length
 if((n||subs)&&!window.confirm(`删除目录「${dirName(dir)}」${subs?`及其 ${subs} 个子目录`:''}？${n?`其中 ${n} 个 API 将移到未分组。`:''}`))return
 apiDirs.list=apiDirs.list.filter(p=>!within(dir,p))
 for(const k of Object.keys(apiDirs.map))if(within(dir,apiDirs.map[k]))delete apiDirs.map[k]
 if(current.value!==UNGROUPED&&current.value&&within(dir,current.value))current.value=''
}
// 新建 / 编辑 / 调试都在弹窗里完成
const editor=ref(null),debug=ref(null),keyOpen=ref(false),hasKey=ref(!!apiKey())
const create=()=>editor.value={preset:{kind:'tag',dir:current.value===UNGROUPED?'':current.value}}
const byName=n=>rows.find(r=>r.values[0]===n)
const onAction=(a,r)=>{if(a==='配置'){editor.value={row:r};return true}if(a==='调试'){debug.value=r;return true}return false}
// 其他页面「创建 API」「编辑配置」经 startFlow 带过来的意图
watch(()=>ui.apiIntent,it=>{if(!it)return;ui.apiIntent=null;if(it.mode==='edit'&&byName(it.name))editor.value={row:byName(it.name)};else editor.value={preset:{kind:it.kind,asset:it.asset,dir:it.dir,sql:it.sql}}},{immediate:true})
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="API 目录" desc="列表供个人配置和调试。通过「指标 API」发布内网服务、管理订阅和调用密钥。">
  <MetricWorkbench module="pdd"/>
  <button class="minor" @click.stop="keyOpen=true"><i aria-hidden="true" class="fa-solid fa-key text-xs" :class="hasKey?'text-emerald-500':'text-amber-500'"></i>本机调试 Key<span class="text-xs font-normal text-slate-400">{{hasKey?'已创建':'未创建'}}</span></button></PageHeader>
 <SideLayout title="服务目录" icon="fa-folder-tree" width="188px">
  <template #actions>
   <button class="op-icon" title="新建目录" aria-label="新建目录" @click.stop="add('')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button>
  </template>
  <template #side>
   <nav class="-mx-2 space-y-0.5" aria-label="API 分组" @click.stop>
    <div class="dir-row" :class="{on:current===''}" style="--d:0"><span class="dir-caret"></span>
     <button class="dir-name" @click="current=''"><i aria-hidden="true" class="fa-solid fa-layer-group"></i><span class="truncate">全部 API</span></button><small>{{count('')}}</small></div>
    <template v-for="d in tree" :key="d.path">
     <div class="dir-row group" :class="{on:current===d.path}" :style="{'--d':d.depth}">
      <button v-if="d.kids" class="dir-caret" :aria-label="(folded.includes(d.path)?'展开':'折叠')+' '+d.name" :aria-expanded="!folded.includes(d.path)" @click="toggle(d.path)"><i aria-hidden="true" class="fa-solid fa-caret-right transition-transform" :class="{'rotate-90':!folded.includes(d.path)}"></i></button><span v-else class="dir-caret"></span>
      <button class="dir-name" :title="d.path" @click="pickDir(d)"><i aria-hidden="true" :class="current===d.path?'fa-solid fa-folder-open':'fa-regular fa-folder'"></i><span class="truncate">{{d.name}}</span></button>
      <small class="group-hover:hidden group-focus-within:hidden">{{count(d.path)}}</small>
      <span class="dir-ops">
       <button v-if="d.depth<MAX_DEPTH-1" class="op-icon" :title="'在「'+d.name+'」下新建子目录'" :aria-label="'新建子目录 '+d.name" @click="add(d.path)"><i aria-hidden="true" class="fa-solid fa-plus"></i></button>
       <button class="op-icon hover:!text-coral-500" :title="'删除目录 '+d.name" :aria-label="'删除目录 '+d.name" @click="remove(d.path)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button>
      </span>
     </div>
     <form v-if="adding&&adding.parent===d.path" class="dir-add" :style="{'--d':d.depth+1}" @submit.prevent="confirm">
      <input ref="input" v-model="draft" placeholder="子目录名称，回车确认" maxlength="20" aria-label="新子目录名称" @keydown.esc="adding=null" @blur="blur" @input="error=''">
      <p v-if="error" role="alert">{{error}}</p>
     </form>
    </template>
    <form v-if="adding&&adding.parent===''" class="dir-add" style="--d:0" @submit.prevent="confirm">
     <input ref="input" v-model="draft" placeholder="目录名称，回车确认" maxlength="20" aria-label="新目录名称" @keydown.esc="adding=null" @blur="blur" @input="error=''">
     <p v-if="error" role="alert">{{error}}</p>
    </form>
    <div v-if="count(UNGROUPED)" class="dir-row" :class="{on:current===UNGROUPED}" style="--d:0"><span class="dir-caret"></span>
     <button class="dir-name text-slate-500" @click="current=UNGROUPED"><i aria-hidden="true" class="fa-regular fa-folder text-slate-300"></i><span class="truncate">未分组</span></button><small>{{count(UNGROUPED)}}</small></div>
   </nav>
  </template>
  <DataList class="lg:h-full" v-bind="resources.endpoints" :title="title" create-text="新建 API" :scope="scope" :on-open="row=>detail=row" :on-create="create" :on-action="onAction"/>
 </SideLayout>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null;hasKey=!!apiKey()"/>
 <ApiEditor v-if="editor" v-bind="editor" @close="editor=null" @saved="r=>detail=null"/>
 <ApiDebug v-if="debug" :row="debug" @close="debug=null;hasKey=!!apiKey()"/>
 <ApiKeyDialog v-if="keyOpen" @close="keyOpen=false;hasKey=!!apiKey()"/>
</main>
</template>
