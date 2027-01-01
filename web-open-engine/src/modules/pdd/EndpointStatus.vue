<!--
[INPUT]: 账号所在环境的普通接口目录状态。
[OUTPUT]: 读取失败时显示重试入口。未配置分析库时标明本机模式。
[POS]: 目录、订阅、文档和应用认证页共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {directory,reloadEndpoints} from '../../store/endpoints.js'
</script>
<template>
 <div v-if="directory.error" role="alert" class="text-sm text-rose-700">{{directory.error}} <button type="button" class="op ml-1" @click="reloadEndpoints">重试</button></div>
 <p v-else-if="directory.loading&&!directory.loaded" role="status" class="text-sm text-slate-500">正在读取当前环境的接口…</p>
 <p v-else-if="directory.loaded&&!directory.engine" role="status" class="text-sm text-slate-600">当前环境未配置分析库。普通接口仅供本机预览。</p>
</template>
