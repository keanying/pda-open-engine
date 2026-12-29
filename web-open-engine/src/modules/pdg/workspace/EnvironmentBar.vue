<!--
[INPUT]: 平台顶栏挂载点、已启用的环境顺序、身份与当前工作区。
[OUTPUT]: 仅显示当前环境和打包入口。上线单统一在 PDS 查看。切换前保存草稿并交还锁。
[POS]: 四个 PDG 页面共用。环境选择保存在当前账号的浏览器标签页中。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, defineAsyncComponent } from 'vue'
import { site, nextStage, stageName, switchStage } from '../../../store/pdgEnvironment.js'
import { can } from '../../../store/identity'
import { notify } from './session'

const ReleaseCenter = defineAsyncComponent(() => import('../release/ReleaseCenter.vue'))
const packing = ref(false),
  switching = ref(false)
async function change(e) {
  const next = e.target.value
  e.target.value = site.stage
  switching.value = true
  try {
    await switchStage(next)
  } catch (e) {
    notify(e.message, true)
  } finally {
    switching.value = false
  }
}
</script>
<template>
  <Teleport to="#pdg-site">
    <div class="site-bar">
      <select
        v-choice
        :value="site.stage"
        aria-label="切换环境"
        :disabled="switching"
        @change="change"
        :class="{ production: site.stage === 'prod' }"
      >
        <option v-for="k in site.stages" :key="k" :value="k">
          {{ stageName[k] }}环境{{ k === 'pre' && site.editor === k ? ' · 开发' : '' }}
        </option>
      </select>
      <button v-if="can('developer') && nextStage" @click="packing = true" aria-label="打包上线" class="create">
        <i class="fa-solid fa-arrow-up-from-bracket"></i><span>打包上线</span>
      </button>
    </div>
  </Teleport>
  <ReleaseCenter v-if="packing" @close="packing = false" />
</template>
<style scoped>
.site-bar {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 12px;
}
button,
select {
  display: flex;
  align-items: center;
  gap: 6px;
  background: white;
  padding: 0 0.65rem;
  height: 2.2rem;
  border-radius: 0.7rem;
  box-shadow: 0 1px 2px #33415510;
  color: #495877;
  font-weight: 500;
  white-space: nowrap;
}
select {
  color: #3e4bc9;
}
select.production {
  color: #a3361d;
}
button:hover,
.create {
  color: #5154db;
}
@media (max-width: 1220px) {
  span {
    display: none;
  }
}
</style>
