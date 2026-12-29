<!--
[INPUT]: 公共 FormDialog 提供弹窗。已提交任务、运行环境授权、Oceanus 状态和服务端回执。
[OUTPUT]: 提供离线检查、启动、暂停、恢复、停止及云上状态核对。
[POS]: 明确区分下发、运行与待核对。仅确认后发送一次变更请求。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import { site, stageName, operator } from '../../../store/pdgEnvironment.js'
import { streamRequest } from '../../../api/pdg'
import { project, state } from '../workspace/session'
import { owns } from '../workspace/leases'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ task: Object })
const emit = defineEmits(['close'])
const actions = { start: '创建配置并启动', pause: '暂停', resume: '恢复', stop: '停止' }
const labels = {
  new: '未初始化',
  draft: '未发布',
  changing: '操作中',
  starting: '启动已受理',
  stopping: '停止已受理',
  pausing: '暂停已受理',
  running: '运行中',
  stopped: '已停止',
  paused: '已暂停',
  failed: '故障',
  mismatch: '版本不符',
  dispatching: '正在下发',
  uncertain: '待核对'
}
const info = ref(),
  busy = ref(false),
  error = ref(''),
  action = ref('')
const last = computed(() => info.value?.last || {})
const allow = computed(() => operator.value && (site.stage !== site.editor || owns(props.task.id)))
const bound = computed(() => info.value?.active && info.value?.enabled && info.value?.bound)
const issue = computed(() => {
  if (!info.value) return ''
  if (!info.value.enabled) return 'Oceanus 未开启，仅支持本地校验。'
  if (!info.value.active) return '云作业只在' + stageName[site.runtime] + '环境运行。'
  if (!info.value.bound) return '当前任务尚未绑定云作业。'
  return ''
})
const allowed = computed(() => {
  if (!bound.value || !allow.value) return []
  switch (last.value.state) {
    case 'paused':
      return ['resume', 'stop']
    case 'running':
      return ['pause', 'stop']
    case 'new':
    case 'draft':
    case 'stopped':
    case 'failed':
      return ['start']
    default:
      return []
  }
})
let timer,
  closed = false,
  attempt = 0
async function request(command) {
  if (busy.value) return
  clearTimeout(timer)
  busy.value = true
  error.value = ''
  try {
    info.value = await streamRequest(
      project.value.id,
      props.task.id,
      command ? { action: command, revision: project.value.revision } : undefined
    )
    action.value = ''
    if (
      command &&
      ['starting', 'changing', 'stopping', 'pausing'].includes(last.value.state) &&
      !closed &&
      attempt++ < 12
    )
      timer = setTimeout(() => request('status'), 3000)
  } catch (e) {
    error.value = e.message
    action.value = ''
    if (command && command !== 'check') {
      try {
        info.value = await streamRequest(project.value.id, props.task.id)
      } catch {
        info.value = undefined
      }
    }
  } finally {
    busy.value = false
  }
}
function submit() {
  if (action.value) {
    attempt = 0
    request(action.value)
  } else emit('close')
}
onMounted(() => request())
onBeforeUnmount(() => {
  clearTimeout(timer)
  closed = true
})
</script>
<template>
  <Modal
    :title="'Oceanus · ' + task.name"
    :ok="action ? '确认' + actions[action] : '关闭'"
    dismiss
    :busy="busy"
    :error="error"
    @close="emit('close')"
    @submit="submit"
  >
    <p>{{ stageName[site.stage] }}环境 · 已提交版本 v{{ project.revision }}</p>
    <p class="hint break-all">任务 ID　{{ task.id }}</p>
    <p v-if="issue" class="hint">{{ issue }}</p>
    <p v-if="state.dirty" class="text-amber-700">请先提交开发草稿再校验或启动。</p>
    <p v-if="info?.checked" class="text-emerald-700" role="status">本地校验通过，未调用云端。</p>
    <template v-if="info && bound">
      <strong>{{ labels[last.state] || '请先查询云端状态' }}</strong>
      <p v-if="last.job" class="hint break-all">
        作业 {{ last.job }} · 启动版本 {{ last.version || '—' }} · 云端版本 {{ last.published || '—' }}<br />
        请求 {{ last.request || '—' }} · 实例 {{ last.order || '—' }}<br />最近核对
        {{ new Date(last.updated).toLocaleString() }}
      </p>
      <p v-if="action" class="text-amber-700">
        将在{{ stageName[site.stage] }}环境执行「{{ actions[action] }}」，操作将影响真实的云作业。
      </p>
    </template>
    <div class="dg-bar flex-wrap" v-if="info && allow">
      <button type="button" class="minor" :disabled="busy || state.dirty" @click="request('check')">
        离线校验
      </button>
      <button type="button" v-if="bound" class="minor" :disabled="busy" @click="request('status')">
        查询云端状态
      </button>
      <button
        type="button"
        class="minor"
        v-for="kind in allowed"
        :key="kind"
        :disabled="busy || (kind === 'start' && state.dirty)"
        @click="action = kind"
      >
        {{ actions[kind] }}
      </button>
    </div>
    <template #footer
      ><button type="button" v-if="action" class="minor" :disabled="busy" @click="action = ''">
        取消操作
      </button></template
    >
  </Modal>
</template>
