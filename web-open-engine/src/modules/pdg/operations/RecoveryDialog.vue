<!--
[INPUT]: 失败或停止的完整实例，或一个周期任务。运维与开发版本取自打开时的工作区。
[OUTPUT]: 展示服务端解析的时点与依赖规模。非只读任务需确认。确认后提交同一份请求，提交成功刷新运维实例。
[POS]: 基线告警与运维共用重跑入口。补数时区和 Cron 由调度器校验，浏览器不生成运行计划。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import Modal from '../../../components/base/FormDialog.vue'
import { previewRun, startRun } from '../../../api/pdg'
import { operator, site, stageName } from '../../../store/pdgEnvironment'
import { project, notify, describe } from '../workspace/session'
import { mode, executionLabel, refreshInstanceList, serverTime } from './run'

const props = defineProps({ record: Object, schedule: Object })
const emit = defineEmits(['close', 'submitted'])
const item = props.record || props.schedule
const rerun = !!props.record
const action = rerun ? '重跑' : '补数'
const { id, revision, opsRevision } = project.value
const engine = mode.value
const stale = computed(() => !operator.value || mode.value !== engine || project.value?.id !== id ||
  project.value.revision !== revision || project.value.opsRevision !== opsRevision)
const zone = props.schedule?.timezone || 'Asia/Shanghai'
const localMinute = (stamp) => new Intl.DateTimeFormat('sv-SE', {
  timeZone: zone, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
}).format(stamp).replace(' ', 'T')
const yesterday = rerun ? '' : localMinute(serverTime() - 86400000)
const from = ref(item.cycle === 'daily' && item.clock ? yesterday.slice(0, 11) + item.clock : yesterday)
const to = ref('')
const busy = ref(false)
const error = ref('')
const plan = shallowRef()
const acknowledged = ref(false)
const risk = computed(() => engine === 'dlc' && plan.value?.writes)
function invalidate() {
  plan.value = undefined
  acknowledged.value = false
  error.value = ''
}
watch([from, to], invalidate, { flush: 'sync' })

async function preview() {
  if (busy.value || stale.value) return
  error.value = ''
  busy.value = true
  const payload = {
    target: item.target, revision, opsRevision, mode: engine,
    scheduleId: rerun ? item.snapshot.schedule : item.id,
    ...(rerun ? { rerunOf: item.id } : { backfill: { from: from.value, to: to.value } })
  }
  try {
    const result = await previewRun(id, payload)
    plan.value = { ...result, payload }
  } catch (e) {
    error.value = describe(e)
  } finally {
    busy.value = false
  }
}
onMounted(() => { if (rerun) preview() })
async function submit() {
  if (busy.value || stale.value || !plan.value || (risk.value && !acknowledged.value)) return
  busy.value = true
  try {
    const result = await startRun(id, { ...plan.value.payload, confirmWrites: acknowledged.value })
    notify(action + '已提交，共 ' + result.ids.length + ' 个实例')
    refreshInstanceList()
    emit('submitted')
  } catch (e) {
    error.value = describe(e)
    plan.value = undefined
    acknowledged.value = false
    refreshInstanceList()
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal :title="rerun ? '重跑实例' : '按计划补数'" :busy="busy" :ok="'确认' + action"
    :disabled="stale || !plan || (risk && !acknowledged)" :error="stale ? '工作区或权限已变化，请关闭后重新打开' : error"
    @close="emit('close')" @submit="submit">
    <div>
      <b class="block break-all">{{ item.name }}</b>
      <span class="hint">{{ stageName[site.stage] }}环境 · {{ executionLabel }} · 已提交版本 v{{ revision }}</span>
    </div>
    <p v-if="rerun">沿用原实例 v{{ item.revision }} 的逻辑时间，按当前版本重新运行全部依赖，包含已成功的任务。</p>
    <template v-else>
      <p>按 <code>{{ item.cron }}</code> · {{ zone }} 补齐历史时点，包含起止分钟。结束留空只补开始时点。</p>
      <div class="dg-grid" @input.capture="invalidate">
        <label>开始时间<DatePicker type="datetime-local" v-model="from" label="开始时间" required :disabled="busy" /></label>
        <label>结束时间<DatePicker type="datetime-local" v-model="to" label="结束时间" :min="from" :disabled="busy" /></label>
      </div>
      <p class="hint">最多 16 个时点，依次运行。系统核对最近 60 条实例，请先确认更早的分区是否已写入。补数不改变调度开关、今日基线或上线依据。</p>
    </template>
    <button v-if="!plan" type="button" class="minor justify-self-start" :disabled="busy || stale || (!rerun && !from)"
      @click="preview">{{ rerun ? '核对实例' : '预览时点' }}</button>
    <div v-else class="grid gap-2">
      <b>{{ plan.planned.length }} 个时点 · 每次 {{ plan.nodes }} 个任务 · {{ plan.timezone }}</b>
      <div class="grid gap-1 max-h-40 overflow-auto rounded-lg bg-slate-50 p-3">
        <code v-for="at in plan.planned" :key="at">{{ at }}</code>
      </div>
      <label v-if="risk" class="inline"><input v-model="acknowledged" type="checkbox" />已核对非只读任务的写入范围，确认可以重复执行</label>
      <p class="hint">{{ engine === 'dlc' ? '确认后提交 DLC 执行，可能产生费用。' : '本地校验仅检查任务和依赖，不执行脚本。' }}</p>
    </div>
  </Modal>
</template>
