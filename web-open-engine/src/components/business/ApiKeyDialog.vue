<!--
[INPUT]: mock/apiService 的全局 API Key。
[OUTPUT]: API Key 弹窗（Semi Modal 小号）：未创建时创建；已创建时脱敏显示、可显示 / 复制、重新生成（旧 Key 立即失效）。一个 Key 对全部 API 生效，调用时放在请求头 X-API-Key。
[POS]: PDD API 目录页头的「API Key」。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,onMounted} from 'vue'
import {apiKey,createApiKey} from '../../mock/apiService'
const emit=defineEmits(['close'])
const dialog=ref(),key=ref(apiKey()),shown=ref(false),copied=ref(false),confirming=ref(false)
const mask=k=>k.slice(0,6)+'•'.repeat(20)+k.slice(-4)
function make(){key.value=createApiKey();shown.value=true;confirming.value=false}
function copy(){navigator.clipboard?.writeText(key.value);copied.value=true;setTimeout(()=>copied.value=false,1500)}
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal w-[448px]" aria-label="API Key" @close="emit('close')" @click.stop>
 <header class="semi-modal-h"><h2>API Key</h2><button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button></header>
 <div class="semi-modal-b space-y-3 text-sm">
  <p class="text-slate-500">一个 API Key 对全部 API 生效。调用时放在请求头 <code>X-API-Key</code>，再在参数里带上 API ID。</p>
  <template v-if="key">
   <div class="flex items-center gap-2"><code id="api-key" class="flex-1 min-w-0 truncate h-9 leading-9 px-3 rounded-md bg-slate-50">{{shown?key:mask(key)}}</code><button class="op-icon" :aria-label="shown?'隐藏':'显示'" @click="shown=!shown"><i aria-hidden="true" class="fa-regular" :class="shown?'fa-eye-slash':'fa-eye'"></i></button><button class="minor !h-9" @click="copy">{{copied?'已复制':'复制'}}</button></div>
   <p v-if="confirming" class="rounded-md bg-rose-50 text-rose-700 px-3 py-2 text-xs">重新生成后旧 Key 立即失效，所有调用方都要换成新 Key。<button class="op !text-rose-600 ml-1" @click="make">确认重新生成</button><button class="op ml-2" @click="confirming=false">取消</button></p>
  </template>
  <p v-else class="rounded-md bg-amber-50 text-amber-800 px-3 py-2 text-xs">还没有 API Key，创建后即可调用已订阅的 API。</p>
 </div>
 <footer class="semi-modal-f">
  <button v-if="key&&!confirming" class="minor" @click="confirming=true">重新生成</button>
  <button v-if="!key" class="primary" @click="make">创建 API Key</button>
  <button v-else class="primary" @click="dialog.close()">完成</button>
 </footer>
</dialog>
</template>
