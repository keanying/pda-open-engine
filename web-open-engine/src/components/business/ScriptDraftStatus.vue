<!--
[INPUT]: useScriptDraft 返回的状态、立即保存和清除操作。
[OUTPUT]: 提示本地保存结果。确认放弃后通知宿主关闭编辑器。
[POS]: API 和标签编辑器的 SQL 草稿操作区。正式提交由各自表单完成。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
const props=defineProps({draft:{type:Object,required:true}})
const emit=defineEmits(['discard'])
const {state,save,clear}=props.draft
const labels={pending:'待保存',auto:'草稿已自动保存',manual:'草稿已保存',restored:'已恢复本地草稿',failed:'保存失败，点击重试'}
const confirm=ref(false)
function discard(){
 if(!confirm.value){confirm.value=true;return}
 if(clear())emit('discard')
 confirm.value=false
}
</script>
<template>
 <div class="flex flex-wrap items-center gap-2 min-w-0 text-xs">
  <button type="button" class="op" :class="{'!text-rose-600':state==='failed'}" @click="save"
   aria-keyshortcuts="Control+s Meta+s" v-tip="'Ctrl + S 保存到当前浏览器，正式提交需使用底部按钮'">
   <i aria-hidden="true" class="fa-regular fa-floppy-disk mr-1"></i>
   <span role="status">{{labels[state]||'保存本地草稿'}}</span>
  </button>
  <button v-if="state" type="button" class="text-slate-500 hover:text-rose-600" @click="discard" @blur="confirm=false" @keydown.esc.prevent.stop="confirm=false">
   {{confirm?'确认放弃并关闭':'放弃草稿'}}
  </button>
 </div>
</template>
