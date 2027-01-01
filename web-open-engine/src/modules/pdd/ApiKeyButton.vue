<!--
[INPUT]: 普通 API 目录的环境与凭据状态。
[OUTPUT]: 显示服务端或离线凭据入口。关闭弹窗仅同步状态。
[POS]: 服务目录与订阅列表共用。不保存服务端密钥明文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import {directory} from '../../store/endpoints.js'
import ApiKeyDialog from './ApiKeyDialog.vue'
const open=ref(false)
</script>
<template>
 <button class="minor" :disabled="!directory.loaded" @click.stop="open=true">
  <i aria-hidden="true" class="fa-solid fa-key text-xs" :class="directory.hasKey?'text-emerald-500':'text-amber-500'"></i>
  {{directory.engine?'API Key':'本机调试 Key'}}
  <span class="text-xs font-normal text-slate-500">{{directory.hasKey?'已创建':'未创建'}}</span>
 </button>
 <ApiKeyDialog v-if="open" @close="open=false"/>
</template>
