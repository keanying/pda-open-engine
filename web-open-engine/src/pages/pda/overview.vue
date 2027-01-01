<!--
[INPUT]: 本人当前环境的资产目录和查询历史。复用 assetIndex 读取可见资产。
[OUTPUT]: 按类型统计可见资产。按状态汇总已记录的查询。空数据展示空态。
[POS]: PDA 平台运营仅汇总当前账号可见记录。模块访问和导出遵守 PDS 授权。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import { useAssets } from '../../modules/pda/assetIndex.js'
import { canExport, canModule } from '../../store/identity.js'
import { list } from '../../store/ledger.js'
import { ui } from '../../store/workspace.js'

const catalog = useAssets(ui)
function counts(values) {
  const byName = new Map()
  for (const value of values) {
    const key = value || '未记录'
    byName.set(key, 1 + (byName.get(key) || 0))
  }
  return [...byName].sort((a, b) => b[1] - a[1])
}
const sections = computed(() => {
  const assets = catalog.items
  const items = [{ name: '可见资产', route: 'catalog', data: assets.map(a => a.type) }]
  if (canModule('PDQ')) {
    items.push({ name: '我的查询', route: 'history', data: list('history').map(r => r.values[4]) })
  }
  return items.map(({name, route, data}) => ({name, route, total:data.length, rows:counts(data)}))
})
</script>
<template>
  <main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
    <PageHeader title="平台运营" desc="仅统计当前环境中你能查看的资产和本人的查询记录。">
      <a v-if="canExport()" class="minor" href="#/export">导出记录</a>
    </PageHeader>
    <section class="grid grid-cols-1 gap-4" :class="{'lg:grid-cols-2':sections.length > 1}">
      <article v-for="item in sections" :key="item.route" class="panel min-w-0">
        <header class="flex items-center justify-between">
          <h2 class="font-semibold">{{item.name}} <span class="pill">{{item.total}}</span></h2>
          <a class="cell-link text-xs" :href="'#/'+item.route">查看明细</a>
        </header>
        <p v-if="item.route==='catalog' && catalog.error" class="text-rose-600 text-sm">模型和标签读取失败 <button class="op" @click="catalog.refresh">重试</button></p>
        <p v-else-if="item.route==='catalog' && catalog.loading" class="text-sm text-slate-500">正在读取资产…</p>
        <EmptyState v-else-if="!item.total" :text="'暂无'+(item.route==='catalog'?'可见资产':'查询记录')"/>
        <dl v-else class="mt-4 space-y-3 text-sm">
          <div v-for="[name, count] in item.rows" :key="name" class="flex items-center gap-4">
            <dt class="min-w-20">{{name}}</dt>
            <dd class="flex flex-1 items-center gap-3">
              <span class="h-1.5 flex-1 bg-slate-100 rounded-full">
                <span class="block h-full rounded-full bg-brand-500" :style="{width: 100 * count / item.total + '%'}"></span>
              </span>
              <span class="tabular-nums">{{count}}</span>
            </dd>
          </div>
        </dl>
      </article>
    </section>
  </main>
</template>
