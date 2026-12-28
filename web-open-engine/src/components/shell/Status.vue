<!--
[INPUT]: api.js 的 readJSON、运行时模块列表、各模块健康检查和 PDG 离线名称。
[OUTPUT]: 展示服务可用性和刷新时间。
[POS]: 在工作区弹窗中展示真实服务状态。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, ref } from 'vue'
import { readJSON } from '../../api.js'

const rows = ref([])
const busy = ref(false)
const message = ref('')
const names = { pdd: '数据服务', pdt: '标签中心', pdq: '即席分析', pdg: '数据开发', pdk: '知识服务' }

async function refresh() {
  busy.value = true
  try {
    const { api, services } = await readJSON('/runtime-config.json')
    rows.value = await Promise.all(services.map(async ({ id }) => {
      const path = api + '/' + id + '/health'
      const result = await readJSON(path).catch(() => null)
      return { id, path, name: result?.name || names[id] || id, ok: result?.id === id && result.status === 'ok' }
    }))
    message.value = '上次检查 ' + new Date().toLocaleTimeString('zh-CN')
  } catch {
    rows.value = []
    message.value = '无法读取运行时配置，请检查服务后重试'
  } finally {
    busy.value = false
  }
}
onMounted(refresh)
</script>

<template>
  <div class="space-y-4">

    <section>
      <div><h1>服务状态</h1><small aria-live="polite">{{ message }}</small></div>
      <button class="minor" :disabled="busy" @click="refresh">{{ busy ? '检查中…' : '↻　刷新状态' }}</button>
    </section>
    <article class="flex justify-between border-t pt-3" v-for="row in rows" :key="row.id">
      <strong>{{ row.name }}</strong>
      <a :href="row.path">{{ row.path }}</a>
      <span :class="{ ok: row.ok }">●　{{ row.ok ? '正常' : '不可用' }}</span>
    </article>
  </div>
</template>
