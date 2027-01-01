<!--
[INPUT]: 数据领域页传入当前节点、计数和联机目录。离线直接读取账号文件夹。
[OUTPUT]: 选择、折叠和维护五级目录。含授权模型的节点禁止更名、移动和删除。
[POS]: 只写账号文件夹。服务端数据域按业务域区分，同名文件夹不共享展开或选中状态。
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
const props=defineProps({modelValue:String,editable:Boolean,count:Function,directory:Object})
const emit=defineEmits(['update:modelValue'])
const pick=k=>emit('update:modelValue',k)
const folded=ref([])
const toggle=k=>folded.value=folded.value.includes(k)?folded.value.filter(x=>x!==k):[...folded.value,k]
// 先序展开成行：{key,name,depth,kids,node}；折叠的节点不展开下级
const rows=computed(()=>{
 const out=[]
 const walk=n=>{
  const key=n.key||((n.depth===1?'b:':'d:')+n.name)
  out.push({key,name:n.name,depth:n.depth,kids:n.children.length>0,node:n})
  if(!folded.value.includes(key))n.children.forEach(walk)
 }
 const roots=props.directory?.roots??domainTree()
 roots.forEach(walk)
 return out
})
function pathKeys(k){
 if(!k)return []
 if(props.directory)return props.directory.nodes.get(k)?.path||[]
 if(k.startsWith('b:'))return [k]
 const p=domainPath(k.slice(2))
 return ['b:'+p[0],...p.slice(1).map(x=>'d:'+x)]
}
// 联机点上级时改选整个分支。再次点击收起。离线沿用原来的路径折叠。
function pickRow(r){
 if(!r.kids)return pick(r.key)
 if(folded.value.includes(r.key)){toggle(r.key);return pick(r.key)}
 if(props.modelValue===r.key||(!props.directory&&pathKeys(props.modelValue).includes(r.key)))return toggle(r.key)
 pick(r.key)
}
// 行内输入：新建（parent 为上级 key，'' 表示新建业务域）或更名（rename 为被改名的 key）
const editing=ref(null),draft=ref(''),error=ref(''),input=ref()
const canChange=key=>props.editable&&(!props.directory||props.directory.nodes.get(key)?.codes.length===0)
const canAdd=r=>props.editable&&r.depth<MAX_DEPTH&&r.node.local!==false
function nameTaken(name,e){
 if(domainTree().some(b=>b.name===name)||list('domains',resources.domains.seed).some(d=>d.values[0]===name))return true
 if(!props.directory)return false
 const folder=e.parent||(e.rename?.startsWith('d:')&&e.rename)
 const business=props.directory.nodes.get(folder)?.business
 return props.directory.nodes.has(business?'g:'+JSON.stringify([business,name]):'b:'+name)
}
async function add(parent=''){
 if(!props.editable||parent&&props.directory&&!props.directory.nodes.get(parent)?.local)return
 editing.value={parent};draft.value='';error.value=''
 if(parent)folded.value=folded.value.filter(x=>x!==parent)
 await nextTick();[].concat(input.value)[0]?.focus()
}
async function rename(key){
 if(!canChange(key))return
 editing.value={rename:key};draft.value=key.slice(2);error.value=''
 await nextTick();[].concat(input.value)[0]?.select()
}
function confirm(){
 const name=draft.value.trim(),e=editing.value
 if(!e)return
 if(!name)return error.value='请输入名称'
 if(e.rename&&(!canChange(e.rename)||name===e.rename.slice(2))){editing.value=null;return}
 if(nameTaken(name,e))return error.value='名称已存在'
 if(e.rename){
  renameFolder(e.rename,name);editing.value=null
  if(props.modelValue===e.rename)pick(e.rename.slice(0,2)+name)
  return
 }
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
// 右键菜单
const menu=ref(),target=ref(null)
function context(e,r){if(!canChange(r.key))return;e.preventDefault();target.value=r;menu.value.open(e.clientX,e.clientY)}
function more(e,r){target.value=r;const b=e.currentTarget.getBoundingClientRect();menu.value.open(b.right-8,b.bottom+4)}
const content=k=>{const c=folderContent(k);return [c.folders&&c.folders+' 个文件夹',c.models&&c.models+' 个模型',c.tags&&c.tags+' 个标签'].filter(Boolean).join('、')}
function remove(r){
 if(!r||!canChange(r.key)||!folderEmpty(r.key))return
 if(!window.confirm(`删除「${r.name}」？`))return
 const up=pathKeys(r.key)
 if(r.key.startsWith('b:'))commit('business',list('business',resources.business.seed).find(x=>x.values[0]===r.name),true)
 else commit('domains',list('domains',resources.domains.seed).find(x=>x.values[0]===r.name),true)
 if(props.modelValue===r.key)pick(up[up.length-2]||'')
}
// 移动文件夹：选择目标位置
const dialog=ref(),moving=ref(null),dest=ref('')
const targets=computed(()=>moving.value?moveTargets(moving.value.name):[])
async function move(r){if(!canChange(r.key))return;moving.value=r;dest.value='';await nextTick();dialog.value.showModal()}
function doMove(){
 if(!canChange(moving.value.key))return dialog.value.close()
 moveFolder(moving.value.name,dest.value)
 folded.value=folded.value.filter(x=>x!==dest.value)
 dialog.value.close()
 pick(moving.value.key)
}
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
   <small :class="{'group-hover:hidden group-focus-within:hidden':canAdd(r)||canChange(r.key)}">{{count?count(r.key.slice(0,1),r.node):''}}</small>
   <span v-if="canAdd(r)||canChange(r.key)" class="dir-ops">
    <button v-if="canAdd(r)" class="op-icon" :title="'在「'+r.name+'」下新建文件夹'" :aria-label="'新建文件夹 '+r.name" @click="add(r.key)"><i aria-hidden="true" class="fa-solid fa-plus"></i></button>
    <button v-if="canChange(r.key)" class="op-icon" :title="'更多操作'" :aria-label="'更多操作 '+r.name" @click="more($event,r)"><i aria-hidden="true" class="fa-solid fa-ellipsis"></i></button>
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
