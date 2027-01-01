<!--
[INPUT]: 当前环境的密钥状态、首次签发和轮换接口，离线时读取本机调试密钥。
[OUTPUT]: 标题旁的叹号收起使用说明。仅当次弹窗保留服务端签发的明文。重新生成须确认。
[POS]: PDD 的 API 目录与订阅管理共用这个弹窗。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,onMounted,computed} from 'vue'
import CopyButton from '../../components/data/CopyButton.vue'
import {directory,endpointKey,reloadEndpoints} from '../../store/endpoints.js'
import {API_KEY_HINT,apiKey} from '../../mock/apiService'
const emit=defineEmits(['close'])
const dialog=ref(),key=ref(directory.engine?'':apiKey()),shown=ref(false),confirming=ref(false)
const exists=computed(()=>directory.engine?directory.hasKey:!!key.value)
const busy=ref(false),error=ref('')
const mask=k=>k.slice(0,6)+'•'.repeat(20)+k.slice(-4)
async function make(){
 if(busy.value)return
 busy.value=true
 error.value=''
 try{
  key.value=await endpointKey(exists.value?'rotate':'create')
  shown.value=!directory.engine
  confirming.value=false
 }catch(e){
  error.value=e.message
  if(e.status===409)await reloadEndpoints()
 }finally{busy.value=false}
}
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal w-[448px]" aria-label="API Key" @cancel="busy&&$event.preventDefault()" @close="emit('close')" @click.stop>
 <header class="semi-modal-h">
  <h2 tabindex="-1" autofocus>API Key</h2>
  <InfoTip label="API Key 使用说明" :text="API_KEY_HINT"/>
  <button type="button" class="op-icon ml-auto" aria-label="关闭" :disabled="busy" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
 </header>
 <div class="semi-modal-b space-y-3 text-sm">
  <template v-if="exists">
   <p v-if="directory.engine" class="text-slate-500">{{key?'只在本次弹窗内提供密钥，请立即复制并妥善保存。':'已签发密钥。普通和指标 API 共用，服务端不保留明文。'}}</p>
   <div v-if="key" class="flex items-center gap-2"><code id="api-key" class="flex-1 min-w-0 truncate h-9 leading-9 px-3 rounded-md bg-slate-50">{{shown?key:mask(key)}}</code><button class="op-icon" v-tip.top="shown?'隐藏 API Key':'显示 API Key'" :aria-label="shown?'隐藏':'显示'" @click="shown=!shown"><i aria-hidden="true" class="fa-regular" :class="shown?'fa-eye-slash':'fa-eye'"></i></button><CopyButton class="minor !h-9" hint="复制 API Key" label="复制" :text="key"/></div>
   <p v-if="confirming" class="rounded-md bg-rose-50 text-rose-700 px-3 py-2 text-xs">重新生成后，当前环境的旧 Key 立即失效。请同步更新本环境的调用方。<button class="op !text-rose-600 ml-1" @click="make" :disabled="busy">确认重新生成</button><button class="op ml-2" @click="confirming=false">取消</button></p>
  </template>
  <p v-else class="rounded-md bg-amber-50 text-amber-800 px-3 py-2 text-xs">当前环境还没有 API Key，创建后即可调用本环境已订阅的 API。</p>
  <p v-if="error" role="alert" class="text-rose-700">{{error}}</p>
 </div>
 <footer class="semi-modal-f">
  <button v-if="exists&&!confirming" class="minor" @click="confirming=true">重新生成</button>
  <button v-if="!exists" class="primary" :disabled="busy" @click="make">创建 API Key</button>
  <button v-else class="primary" :disabled="busy" @click="dialog.close()">完成</button>
 </footer>
</dialog>
</template>
