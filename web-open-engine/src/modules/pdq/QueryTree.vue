<!--
[INPUT]: v-tip 操作提示。store/queries 读写文件。editorSave 识别保存快捷键。
[OUTPUT]: 仅对带分享标记的文件显示「已分享」。根目录可新建查询和文件夹。文件夹最多 3 层（可折叠，点文字也可展开 / 收起），查询任务为叶子；悬停文件夹出现「+」（新建查询 / 新建子文件夹，第 3 层不能再建子文件夹）；右键文件夹：新建查询 / 新建子文件夹 / 更名 / 删除（有内容时置灰）；右键查询：更名 / 删除。更名、新建都在行内输入，回车确认、Esc 取消。
[POS]: PDQ 即席查询左侧面板；和 PDT 数据领域的 DomainTree 同一套交互。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import {queryTree,dirEmpty,addDir,renameDir,removeDir,addTask,renameTask,removeTask,MAX_QUERY_DEPTH} from '../../store/queries'
import {handleSaveShortcut} from '../../store/editorSave'
import ContextMenu from '../../components/base/ContextMenu.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import DropdownDivider from '../../components/base/dropdown/DropdownDivider.vue'
const props=defineProps({modelValue:Number})
const emit=defineEmits(['update:modelValue'])
const folded=ref([])
// 行：先序展开，编辑中的新行插在父文件夹下第一行
const editing=ref(null),draft=ref(''),err=ref(''),input=ref()
const rows=computed(()=>{
 const out=[]
 const walk=n=>{
  for(const d of n.dirs){
   out.push({type:'dir',key:'d:'+d.path,node:d,depth:d.depth})
   if(editing.value?.parent===d.path)out.push({type:'new',key:'new',depth:d.depth+1,kind:editing.value.kind})
   if(!folded.value.includes(d.path))walk(d)
  }
  for(const t of n.tasks)out.push({type:'task',key:'t:'+t.id,task:t,depth:n.depth+1})
 }
 const root=queryTree()
 if(editing.value?.parent==='')out.push({type:'new',key:'new',depth:1,kind:editing.value.kind})
 walk(root)
 return out
})
const fold=p=>folded.value=folded.value.includes(p)?folded.value.filter(x=>x!==p):[...folded.value,p]
async function start(e){editing.value=e;draft.value=e.value||'';err.value='';await nextTick();input.value?.[0]?.focus?.()||input.value?.focus?.();input.value?.[0]?.select?.()}
const add=(parent,kind)=>{if(parent)folded.value=folded.value.filter(x=>x!==parent);start({parent,kind})}
function confirm(){
 const e=editing.value;if(!e)return
 const v=draft.value.trim()
 if(!v){editing.value=null;return}
 if(e.rename==='dir'){err.value=renameDir(e.path,v)}
 else if(e.rename==='task'){renameTask(e.id,v)}
 else if(e.kind==='dir'){err.value=addDir(e.parent,v)}
 else{const r=addTask(e.parent,v);emit('update:modelValue',r.id)}
 if(!err.value)editing.value=null
}
const cancel=()=>{editing.value=null;err.value=''}
// 右键菜单
const menu=ref(),target=ref(null)
function open(e,row){target.value=row;menu.value.open(e.clientX,e.clientY)}
function more(e,row){const r=e.currentTarget.getBoundingClientRect();target.value=row;menu.value.open(r.left,r.bottom+4)}
const isRename=row=>editing.value&&((editing.value.rename==='dir'&&row.type==='dir'&&editing.value.path===row.node.path)||(editing.value.rename==='task'&&row.type==='task'&&editing.value.id===row.task.id))
defineExpose({add})
</script>
<template>
<nav class="dir-tree" aria-label="查询文件夹" @click.stop @keydown="editing&&handleSaveShortcut($event,confirm)">
 <template v-for="row in rows" :key="row.key">
  <!-- 新建（行内输入） -->
  <form v-if="row.type==='new'" class="dir-row is-edit" :style="{paddingLeft:row.depth*14-6+'px'}" @submit.prevent="confirm">
   <i aria-hidden="true" class="fa-solid w-3.5 text-center" :class="row.kind==='dir'?'fa-folder text-amber-300':'fa-file-code text-brand-400'"></i>
   <input ref="input" v-model="draft" class="dir-input" :placeholder="row.kind==='dir'?'文件夹名称':'查询名称'" :aria-label="row.kind==='dir'?'新文件夹名称':'新查询名称'" @keydown.esc.prevent="cancel" @blur="confirm">
  </form>
  <div v-else-if="row.type==='dir'" class="dir-row group" :style="{paddingLeft:row.depth*14-10+'px'}" @contextmenu.prevent="open($event,row)">
   <button class="dir-caret" :aria-label="(folded.includes(row.node.path)?'展开 ':'折叠 ')+row.node.name" :aria-expanded="!folded.includes(row.node.path)" @click="fold(row.node.path)"><i aria-hidden="true" class="fa-solid fa-caret-right" :class="{'rotate-90':!folded.includes(row.node.path)}"></i></button>
   <form v-if="isRename(row)" class="flex-1 min-w-0" @submit.prevent="confirm"><input ref="input" v-model="draft" class="dir-input" aria-label="文件夹名称" @keydown.esc.prevent="cancel" @blur="confirm"></form>
   <button v-else class="dir-name" @click="fold(row.node.path)"><i aria-hidden="true" class="fa-solid" :class="folded.includes(row.node.path)?'fa-folder text-amber-300':'fa-folder-open text-amber-400'"></i><span class="truncate">{{row.node.name}}</span></button>
   <span class="dir-ops">
    <button class="op-icon !w-6 !h-6" :aria-label="'在「'+row.node.name+'」新建'" v-tip="'新建查询'" @click="add(row.node.path,'task')"><i aria-hidden="true" class="fa-solid fa-plus text-10"></i></button>
    <button class="op-icon !w-6 !h-6" v-tip="'更多操作'" :aria-label="'更多操作 '+row.node.name" @click="more($event,row)"><i aria-hidden="true" class="fa-solid fa-ellipsis text-10"></i></button>
   </span>
  </div>
  <div v-else class="dir-row" :class="{on:modelValue===row.task.id}" :style="{paddingLeft:row.depth*14+4+'px'}" @contextmenu.prevent="open($event,row)">
   <form v-if="isRename(row)" class="flex-1 min-w-0" @submit.prevent="confirm"><input ref="input" v-model="draft" class="dir-input" aria-label="查询名称" @keydown.esc.prevent="cancel" @blur="confirm"></form>
   <button v-else class="dir-name" v-tip="row.task.values[0]+' · 更新于 '+row.task.values[3]" @click="emit('update:modelValue',row.task.id)"><i aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i><span class="truncate">{{row.task.values[0]}}</span><small v-if="row.task.shared===true" class="pill shrink-0">已分享</small></button>
  </div>
 </template>
 <p v-if="err" class="px-3 py-1 text-11 text-rose-600" role="alert">{{err}}</p>
 <ContextMenu ref="menu">
  <template v-if="target?.type==='dir'">
   <DropdownItem @click="add(target.node.path,'task')"><i aria-hidden="true" class="fa-solid fa-file-circle-plus dd-ico"></i>新建查询</DropdownItem>
   <DropdownItem :disabled="target.node.depth>=MAX_QUERY_DEPTH" :hint="'文件夹最多 '+MAX_QUERY_DEPTH+' 层'" @click="add(target.node.path,'dir')"><i aria-hidden="true" class="fa-solid fa-folder-plus dd-ico"></i>新建子文件夹</DropdownItem>
   <DropdownItem @click="start({rename:'dir',path:target.node.path,value:target.node.name})"><i aria-hidden="true" class="fa-solid fa-pen dd-ico"></i>更名</DropdownItem>
   <DropdownDivider/>
   <DropdownItem :disabled="!dirEmpty(target.node.path)" hint="文件夹里还有查询或子文件夹，请先移走或删除" :class="{'is-danger':dirEmpty(target.node.path)}" @click="removeDir(target.node.path)"><i aria-hidden="true" class="fa-regular fa-trash-can dd-ico"></i>删除</DropdownItem>
  </template>
  <template v-else-if="target?.type==='task'">
   <DropdownItem @click="start({rename:'task',id:target.task.id,value:target.task.values[0]})"><i aria-hidden="true" class="fa-solid fa-pen dd-ico"></i>更名</DropdownItem>
   <DropdownDivider/>
   <DropdownItem class="is-danger" @click="removeTask(target.task.id);modelValue===target.task.id&&emit('update:modelValue',0)"><i aria-hidden="true" class="fa-regular fa-trash-can dd-ico"></i>删除</DropdownItem>
  </template>
 </ContextMenu>
</nav>
</template>
