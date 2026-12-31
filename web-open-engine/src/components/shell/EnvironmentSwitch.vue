<!--
[INPUT]: 统一会话提供的环境顺序、编辑器保存状态与离开事件。
[OUTPUT]: 顶栏切换各模块的环境。未保存或验证失败时保持原环境。
[POS]: 在搜索框旁显示。与模块权限、PDG 画布和工作区的加载状态无关。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
import { site, stageName, switchStage } from '../../store/environment.js'
import { flushEditors } from '../../store/editorSave.js'

const busy = ref(false)
const issue = ref('')
async function change(event) {
  const next = event.target.value
  event.target.value = site.stage
  if (busy.value || next === site.stage) return
  issue.value = ''
  busy.value = true
  try {
    if (!flushEditors()) throw new Error('请先保存当前编辑内容')
    await switchStage(next)
  } catch (error) {
    issue.value = error.message || '切换环境失败，请重试'
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <div class="environment shrink-0 relative" :class="{ production: site.stage === 'prod' }">
    <select v-choice class="control" :value="site.stage" :disabled="busy || site.stages.length < 2"
      :aria-busy="busy" aria-label="切换环境" @change="change">
      <option v-for="stage in site.stages" :key="stage" :value="stage">
        {{ stageName[stage] }}环境{{ stage === 'pre' && site.editor === 'pre' ? ' · 开发' : '' }}
      </option>
    </select>
    <div v-if="issue" role="alert" class="issue">
      <span>{{ issue }}</span>
      <button type="button" aria-label="关闭环境提示" @click="issue = ''">×</button>
    </div>
  </div>
</template>
<style scoped>
.environment { max-width: 100%; }
.environment select {
  max-width: 100%;
  height: 2.2rem;
  padding-inline-start: .75rem;
  font-size: 12px;
  font-weight: 500;
  border-radius: .7rem;
  background-color: white;
  color: #3e4bc9;
  box-shadow: 0 1px 2px #33415510;
}
.production select { color: #a3361d; }
.issue {
  position: absolute;
  inset: calc(100% + .5rem) auto auto 0;
  z-index: 30;
  display: flex;
  align-items: center;
  gap: .75rem;
  width: max-content;
  max-width: min(19rem,75vw);
  padding: .55rem .75rem;
  border-radius: .6rem;
  background: white;
  box-shadow: 0 3px 16px #22335522;
  color: #b42318;
}
@media(max-width: 640px) {
  .environment select { max-width: min(100%, 9.5rem); }
  .issue { position: fixed; inset: 100% .5rem auto auto; }
}
</style>
