<!--
[INPUT]: PDQ 传入已执行语句或模型选列。普通 API 环境目录、独立的指标工作区和按 ID 绑定的个人三级目录。
[OUTPUT]: 打开编辑、调试与详情。发布、下线及删除核对修订号。无分析库时标注离线预览。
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
import ApiKeyButton from "../../modules/pdd/ApiKeyButton.vue"
import EndpointStatus from "../../modules/pdd/EndpointStatus.vue"
import FormDialog from "../../components/base/FormDialog.vue"
import {changeEndpoint,endpointRows as rows,useEndpointDirectory,reloadEndpoints} from '../../store/endpoints.js'
import {directoryKey} from '../../store/endpointIndex.js'
import {resources} from "../../mock/resources"
import {apiDirs,dirTree,dirName,ui,go} from "../../store/workspace"
const detail=ref(null)
const directory=useEndpointDirectory()
const UNGROUPED='__none',MAX_DEPTH=3
const current=ref('')
const folded=ref([])
const tree=computed(()=>dirTree(folded.value))
const dirOf=row=>{
 const dir=apiDirs.map[directoryKey(row)]
 return apiDirs.list.includes(dir)?dir:UNGROUPED
}
const within=(dir,target)=>target===dir||target.startsWith(dir+'/')
const count=dir=>rows.value.filter(r=>!dir||(dir===UNGROUPED?dirOf(r)===UNGROUPED:within(dir,dirOf(r)))).length
const scope=computed(()=>{const dir=current.value;if(!dir)return null;return dir===UNGROUPED?(_,row)=>dirOf(row)===UNGROUPED:(_,row)=>within(dir,dirOf(row))})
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
const editor=ref(null),debug=ref(null)
const create=()=>editor.value={preset:{kind:directory.engine?'model':'tag',dir:current.value===UNGROUPED?'':current.value}}
const byName=n=>rows.value.find(r=>r.values[0]===n)
const pending=ref(null),busy=ref(false),failure=ref('')
const transitions={'发布':'publish','下线':'disable','删除':'delete'}
function actionsFor(values,r){
 const e=r.endpoint
 if(!e)return null
 if(!e.editable)return ['调用','文档']
 return ['配置','调试',...(e.draft||!e.online?['发布']:[]),...(e.online?['文档','下线']:['删除'])]
}
function onAction(a,r){
 if(a==='配置'){editor.value={row:r};return true}
 if(a==='调试'||a==='调用'){debug.value=r;return true}
 if(!r.endpoint)return false
 if(a==='文档'){
  ui.endpoint=r.values
  ui.endpointId=r.id
  go('documentation')
 }else if(transitions[a]){
  failure.value=''
  pending.value={action:a,row:r}
 }
 return true
}
async function apply(){
 if(busy.value)return
 const {action,row}=pending.value
 busy.value=true
 try{
  await changeEndpoint(transitions[action],row)
  if(action==='删除')delete apiDirs.map[directoryKey(row)]
  pending.value=null
 }catch(error){
  failure.value=error.message
  if(error.status===409)await reloadEndpoints()
 }finally{busy.value=false}
}
watch([()=>ui.apiIntent,()=>directory.loaded],([it,loaded])=>{
 if(!it||!loaded)return
 ui.apiIntent=null
 if(!directory.editable)return
 const row=it.apiId?rows.value.find(r=>r.id===it.apiId):byName(it.name)
 if(it.mode==='edit'){
  if(row&&(!row.endpoint||row.endpoint.editable))editor.value={row}
 }
 else editor.value={preset:{kind:it.kind,asset:it.asset,dir:it.dir,sql:it.sql,model:it.model,fields:it.fields,queryId:it.queryId}}
},{immediate:true})
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="API 目录" desc="修改草稿不影响线上版本。发布新版本后需重新订阅。">
  <MetricWorkbench module="pdd"/>
  <ApiKeyButton/>
 </PageHeader>
 <EndpointStatus/>
 <SideLayout v-if="directory.loaded" title="服务目录" icon="fa-folder-tree" width="188px">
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
  <DataList class="lg:h-full" v-bind="resources.endpoints" :title="title" create-text="新建 API" :scope="scope"
   :items="directory.engine?rows:undefined" :actions-for="actionsFor" :creatable="directory.editable"
   :on-open="(values,row)=>detail=row" :on-create="create" :on-action="onAction">
   <template #toolbar>
    <button v-if="directory.engine" class="minor" :disabled="directory.loading" @click="reloadEndpoints">
     <i aria-hidden="true" class="fa-solid fa-rotate" :class="{'fa-spin':directory.loading}"></i>{{directory.engine}}
    </button>
   </template>
  </DataList>
 </SideLayout>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null"/>
 <ApiEditor v-if="editor" v-bind="editor" @close="editor=null" @saved="r=>{if(directory.engine)detail=r}"/>
 <ApiDebug v-if="debug" :row="debug" @close="debug=null"/>
 <FormDialog v-if="pending" :title="pending.action+' API'" :ok="'确认'+pending.action" :danger="pending.action!=='发布'"
  :busy="busy" :error="failure" @close="pending=null" @submit="apply">
  <p class="break-all text-sm"><strong>{{pending.row.values[0]}}</strong> · {{pending.row.values[1]}}</p>
  <p v-if="pending.action==='发布'">将上线 v{{pending.row.endpoint.version+1}}。{{pending.row.endpoint.version?'旧版本订阅将失效，调用方需重新订阅。':'上线后需订阅并携带 API Key 调用。'}}</p>
  <p v-else-if="pending.action==='下线'">下线后，现有调用将立即停止。</p>
  <p v-else>删除后，该接口将从目录移除。</p>
 </FormDialog>
</main>
</template>
