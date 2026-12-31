<!--
[INPUT]: v-model 当前节点（"b:业务域" 或 "d:数据域"）、是否可编辑、节点计数函数；当前登录身份和业务域、数据域文件夹。
[OUTPUT]: 文件夹树：业务域为第 1 层，数据域可逐层嵌套，最多 MAX_DEPTH（5）层；点三角或点有下级的文字展开 / 收起。可编辑时：悬停「+」新建下级文件夹（到第 5 层不再显示），右键（或悬停「⋯」）菜单「更名 / 删除 / 移动」——文件夹内还有下级文件夹、模型或标签时删除置灰，需先把内容移走；移动只列出不会超过 5 层、且不是自身或下级的位置。
[POS]: 数据领域页管理目录（标签目录的浏览树见 CatalogTree）；数据领域页右侧可调 add / rename / move。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import {identity} from '../../store/identity.js'
import {commit,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {domainTree,folderContent,folderEmpty,moveTargets,moveFolder,renameFolder,domainPath,findDomain,MAX_DEPTH} from '../../mock/catalog'
import ContextMenu from '../../components/base/ContextMenu.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import DropdownDivider from '../../components/base/dropdown/DropdownDivider.vue'
const props=defineProps({modelValue:String,editable:Boolean,count:Function})
const emit=defineEmits(['update:modelValue'])
const pick=k=>emit('update:modelValue',k)
const folded=ref([])
const toggle=k=>folded.value=folded.value.includes(k)?folded.value.filter(x=>x!==k):[...folded.value,k]
// 先序展开成行：{key,name,depth,kids,node}；折叠的节点不展开下级
const rows=computed(()=>{
 const out=[]
 const walk=(n,key)=>{out.push({key,name:n.name,depth:n.depth,kids:n.children.length>0,node:n});if(!folded.value.includes(key))n.children.forEach(c=>walk(c,'d:'+c.name))}
 domainTree().forEach(b=>walk(b,'b:'+b.name))
 return out
})
const pathKeys=k=>{const n=k?.slice(2);if(!n)return [];if(k.startsWith('b:'))return [k];const p=domainPath(n);return ['b:'+p[0],...p.slice(1).map(x=>'d:'+x)]}
// 点有下级的文字：折叠时展开并选中；已展开且当前选中在这一支里时收起；否则只选中
function pickRow(r){
 if(!r.kids)return pick(r.key)
 if(folded.value.includes(r.key)){toggle(r.key);return pick(r.key)}
 if(pathKeys(props.modelValue).includes(r.key))return toggle(r.key)
 pick(r.key)
}
// 行内输入：新建（parent 为上级 key，'' 表示新建业务域）或更名（rename 为被改名的 key）
const editing=ref(null),draft=ref(''),error=ref(''),input=ref()
const names=()=>[...domainTree().map(b=>b.name),...list('domains',resources.domains.seed).map(d=>d.values[0])]
async function add(parent=''){
 editing.value={parent};draft.value='';error.value=''
 if(parent)folded.value=folded.value.filter(x=>x!==parent)
 await nextTick();[].concat(input.value)[0]?.focus()
}
async function rename(key){editing.value={rename:key};draft.value=key.slice(2);error.value='';await nextTick();[].concat(input.value)[0]?.select()}
function confirm(){
 const name=draft.value.trim(),e=editing.value
 if(!e)return
 if(!name)return error.value='请输入名称'
 if(e.rename){
  if(name===e.rename.slice(2)){editing.value=null;return}
  if(names().includes(name))return error.value='名称已存在'
  renameFolder(e.rename,name);editing.value=null
  if(props.modelValue===e.rename)pick(e.rename.slice(0,2)+name)
  return
 }
 if(names().includes(name))return error.value='名称已存在'
 const id=Date.now(),code=id.toString(36).toUpperCase().slice(-5)
 if(!e.parent)commit('business',{id,values:[name,'B_'+code,identity.user?.name||'','']})
 else{
  const [k,p]=[e.parent.slice(0,1),e.parent.slice(2)]
  const business=k==='b'?p:findDomain(p).business
  commit('domains',{id,values:[name,'D_'+code,business,identity.user?.name||'','','',k==='b'?'':p]})
 }
 editing.value=null;pick((e.parent?'d:':'b:')+name)
}
function blur(){if(!draft.value.trim())editing.value=null}
const depthOf=k=>rows.value.find(r=>r.key===k)?.depth||domainPath(k.slice(2)).length
const canAdd=r=>r.depth<MAX_DEPTH
// 右键菜单
const menu=ref(),target=ref(null)
function context(e,r){if(!props.editable)return;e.preventDefault();target.value=r;menu.value.open(e.clientX,e.clientY)}
function more(e,r){target.value=r;const b=e.currentTarget.getBoundingClientRect();menu.value.open(b.right-8,b.bottom+4)}
const content=k=>{const c=folderContent(k);return [c.folders&&c.folders+' 个文件夹',c.models&&c.models+' 个模型',c.tags&&c.tags+' 个标签'].filter(Boolean).join('、')}
function remove(r){
 if(!folderEmpty(r.key))return
 if(!window.confirm(`删除「${r.name}」？`))return
 if(r.key.startsWith('b:'))commit('business',list('business',resources.business.seed).find(x=>x.values[0]===r.name),true)
 else commit('domains',list('domains',resources.domains.seed).find(x=>x.values[0]===r.name),true)
 if(props.modelValue===r.key){const up=pathKeys(r.key);pick(up[up.length-2]||'')}
}
// 移动文件夹：选择目标位置
const dialog=ref(),moving=ref(null),dest=ref('')
const targets=computed(()=>moving.value?moveTargets(moving.value.name):[])
async function move(r){moving.value=r;dest.value='';await nextTick();dialog.value.showModal()}
function doMove(){moveFolder(moving.value.name,dest.value);folded.value=folded.value.filter(x=>x!==dest.value);dialog.value.close();pick(moving.value.key)}
defineExpose({add,rename,move:key=>move(rows.value.find(r=>r.key===key)||{key,name:key.slice(2)}),remove:key=>remove(rows.value.find(r=>r.key===key))})
</script>
<template>
<nav class="-mx-2 space-y-0.5" aria-label="业务域与数据域" @click.stop>
 <template v-for="r in rows" :key="r.key">
  <form v-if="editing?.rename===r.key" class="dir-add" :style="{'--d':r.depth-1}" @submit.prevent="confirm">
   <input ref="input" v-model="draft" maxlength="20" :aria-label="'重命名 '+r.name" @keydown.esc="editing=null" @blur="confirm" @input="error=''">
   <p v-if="error" role="alert">{{error}}</p>
  </form>
  <div v-else class="dir-row group" :class="{on:modelValue===r.key,'is-path':modelValue!==r.key&&pathKeys(modelValue).includes(r.key)}" :style="{'--d':r.depth-1}" @contextmenu="context($event,r)">
   <button v-if="r.kids" class="dir-caret" :aria-label="(folded.includes(r.key)?'展开':'折叠')+' '+r.name" :aria-expanded="!folded.includes(r.key)" @click="toggle(r.key)"><i aria-hidden="true" class="fa-solid fa-caret-right transition-transform" :class="{'rotate-90':!folded.includes(r.key)}"></i></button>
   <span v-else class="dir-caret"></span>
   <button class="dir-name" :class="{'font-medium':r.depth===1}" @click="pickRow(r)">
    <i aria-hidden="true" :class="r.depth===1?'fa-solid fa-briefcase text-brand-500':modelValue===r.key||(r.kids&&!folded.includes(r.key))?'fa-solid fa-folder-open text-amber-400':'fa-solid fa-folder text-amber-300'"></i><span class="truncate">{{r.name}}</span>
   </button>
   <small :class="{'group-hover:hidden group-focus-within:hidden':editable}">{{count?count(r.key.slice(0,1),r.node):''}}</small>
   <span v-if="editable" class="dir-ops">
    <button v-if="canAdd(r)" class="op-icon" :title="'在「'+r.name+'」下新建文件夹'" :aria-label="'新建文件夹 '+r.name" @click="add(r.key)"><i aria-hidden="true" class="fa-solid fa-plus"></i></button>
    <button class="op-icon" :title="'更多操作'" :aria-label="'更多操作 '+r.name" @click="more($event,r)"><i aria-hidden="true" class="fa-solid fa-ellipsis"></i></button>
   </span>
  </div>
  <form v-if="editing?.parent===r.key" class="dir-add" :style="{'--d':r.depth}" @submit.prevent="confirm">
   <input ref="input" v-model="draft" placeholder="文件夹名称，回车确认" maxlength="20" aria-label="新文件夹名称" @keydown.esc="editing=null" @blur="blur" @input="error=''">
   <p v-if="error" role="alert">{{error}}</p>
  </form>
 </template>
 <form v-if="editing&&editing.parent===''" class="dir-add" style="--d:0" @submit.prevent="confirm">
  <input ref="input" v-model="draft" placeholder="业务域名称，回车确认" maxlength="20" aria-label="新业务域名称" @keydown.esc="editing=null" @blur="blur" @input="error=''">
  <p v-if="error" role="alert">{{error}}</p>
 </form>
 <slot/>
 <ContextMenu ref="menu">
  <template v-if="target">
   <DropdownItem @click="rename(target.key)"><i aria-hidden="true" class="fa-solid fa-pen dd-ico"></i>更名</DropdownItem>
   <DropdownItem :disabled="target.depth===1" hint="业务域是第一层，不能移动" @click="move(target)"><i aria-hidden="true" class="fa-solid fa-arrow-right-arrow-left dd-ico"></i>移动到…</DropdownItem>
   <DropdownItem v-if="canAdd(target)" @click="add(target.key)"><i aria-hidden="true" class="fa-solid fa-folder-plus dd-ico"></i>新建下级文件夹</DropdownItem>
   <DropdownDivider/>
   <DropdownItem :disabled="!folderEmpty(target.key)" :hint="'里面还有 '+content(target.key)+'，请先移走'" :class="{'is-danger':folderEmpty(target.key)}" @click="remove(target)"><i aria-hidden="true" class="fa-regular fa-trash-can dd-ico"></i>删除<small v-if="!folderEmpty(target.key)" class="ml-2 text-11">需先移走内容</small></DropdownItem>
  </template>
 </ContextMenu>
 <dialog ref="dialog" class="semi-modal w-[448px]" aria-label="移动文件夹" @click.stop>
  <form v-if="moving" @submit.prevent="doMove">
   <header class="semi-modal-h"><h2>移动「{{moving.name}}」</h2></header>
   <div class="semi-modal-b space-y-2">
    <p class="text-xs text-slate-500">文件夹连同其中的下级文件夹、模型和标签一起移动；最多 {{MAX_DEPTH}} 层，放不下的位置不列出。</p>
    <div class="max-h-72 overflow-y-auto rounded-lg border border-slate-100 py-1">
     <label v-for="t in targets" :key="t.key" class="flex items-center gap-2 px-3 py-1.5 text-sm hover:bg-slate-50 cursor-pointer" :style="{paddingLeft:(t.depth*12)+'px'}"><input type="radio" v-model="dest" :value="t.key"><i aria-hidden="true" :class="t.depth===1?'fa-solid fa-briefcase text-brand-500':'fa-solid fa-folder text-amber-300'"></i><span class="truncate">{{t.label.split(' › ').pop()}}</span><small class="ml-auto text-11 text-slate-400">第 {{t.depth}} 层</small></label>
     <p v-if="!targets.length" class="px-3 py-2 text-xs text-slate-400">没有可移动到的位置</p>
    </div>
   </div>
   <footer class="semi-modal-f"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!dest">移动</button></footer>
  </form>
 </dialog>
</nav>
</template>
