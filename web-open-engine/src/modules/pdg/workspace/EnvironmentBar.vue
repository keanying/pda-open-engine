<!--
[INPUT]: 打包权限，平台顶栏挂载点、已启用的环境顺序、身份与当前工作区。
[OUTPUT]: 为当前环境提供打包入口。上线单统一在 PDS 查看。
[POS]: 四个 PDG 页面共用。全站环境选择由外壳提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, defineAsyncComponent } from 'vue'
import { nextStage } from '../../../store/pdgEnvironment.js'
import { can } from '../../../store/identity'

const ReleaseCenter = defineAsyncComponent(() => import('../release/ReleaseCenter.vue'))
const packing = ref(false)
</script>
<template>
  <Teleport to="#pdg-site">
    <div class="site-bar">
      <button v-if="can('pack') && nextStage" @click="packing = true" aria-label="打包上线" class="create">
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
button {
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
