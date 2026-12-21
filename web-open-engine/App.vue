<!--
[INPUT]: 同源运行时配置和各模块健康检查。
[OUTPUT]: 展示服务可用性和刷新时间。
[POS]: 统一入口与独立前端共享状态页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, ref } from 'vue'

const rows = ref([])
const busy = ref(false)
const message = ref('')
const names = { pdd: '数据服务', pdt: '标签中心', pdq: '即席分析', pdk: '知识服务' }

async function read(path) {
  const response = await fetch(path, { signal: AbortSignal.timeout(5000) })
  if (!response.ok) throw Error(response.statusText)
  return response.json()
}

async function refresh() {
  busy.value = true
  try {
    const { api, services } = await read('/runtime-config.json')
    rows.value = await Promise.all(services.map(async ({ id }) => {
      const path = api + '/' + id + '/health'
      const result = await read(path).catch(() => null)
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
  <main>
    <header><b>◈　PDA</b>　 /　 数据平台引擎</header>
    <section>
      <div><h1>服务状态</h1><small aria-live="polite">{{ message }}</small></div>
      <button :disabled="busy" @click="refresh">{{ busy ? '检查中…' : '↻　刷新状态' }}</button>
    </section>
    <article v-for="row in rows" :key="row.id">
      <strong>{{ row.name }}</strong>
      <a :href="row.path">{{ row.path }}</a>
      <span :class="{ ok: row.ok }">●　{{ row.ok ? '正常' : '不可用' }}</span>
    </article>
  </main>
</template>

<style>
body { margin: 0; background: #f4f7fa; color: #142c43; font: 16px system-ui, sans-serif }
main { width: min(880px, 90%); margin: auto }
header { padding: 26px 0; border-bottom: 1px solid #dae3ea }
b { color: #00675e; letter-spacing: 2px }
section { display: flex; align-items: center; justify-content: space-between; margin: 56px 0 26px }
h1 { margin: 0 0 8px }
small, a { color: #516778 }
button { background: #00675e; color: white; padding: 12px 18px; border: none; border-radius: 8px; cursor: pointer }
article { background: white; padding: 24px; border: 1px solid #dee6ec; border-radius: 12px; display: grid; grid-template-columns: 1fr 2fr auto; gap: 12px; margin-bottom: 12px; align-items: center }
a { font: 14px monospace; text-underline-offset: 4px; overflow-wrap: anywhere }
span { color: #b23628; font-size: 14px }
.ok { color: #00755e }
@media (max-width: 560px) { article { grid-template-columns: 1fr auto } a { grid-row: 2; grid-column: span 2 } }
</style>
