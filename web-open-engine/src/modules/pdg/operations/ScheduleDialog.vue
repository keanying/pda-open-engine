<!--
[INPUT]: 公共 FormDialog 提供弹窗。当前工作区、上线锁、排除实时依赖的工作流和任务、原调度记录和打开时的运维版本。v-choice 展开选项。DatePicker 选择运行时间与有效期。
[OUTPUT]: 检查新旧调度对象的上线锁。新建采用当前环境时区，编辑沿用计划时区。保存服务端执行模式、调度周期、重试策略、有效时间和并发策略。
[POS]: 开发和运维共用。先提交未保存的引用，再写入运维版本。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, reactive, watch } from 'vue'
import { releaseLocked, lockReason } from '../workspace/leases'
import { project, doc, uid, notify, state, commit, describe } from '../workspace/session'
import { targets, cycles, zones, cron, validCron, scheduleError } from './schedule'
import { isFlow } from '../development/design'
import { updateOps, scheduler, mode, executionLabel, timezone } from './run'
import { invalidParameters } from '../tasks/parameters'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ item: Object, initial: String })
const emit = defineEmits(['close'])
const busy = ref(false),
  error = ref('')
const openedVersion = project.value.opsRevision
const list = computed(() => targets(doc.value))
const current = computed(() => list.value.find((t) => t.id === form.target))
const form = reactive({
  target: props.initial || list.value.find((t) => !releaseLocked(t.id))?.id,
  name: '',
  cycle: 'daily',
  clock: '00:30',
  minute: 0,
  weekday: 1,
  monthday: 1,
  cron: '30 0 * * *',
  timezone: timezone.value,
  start: '',
  end: '',
  retries: 2,
  retryMinutes: 10,
  timeout: 240,
  concurrency: 'skip',
  enabled: true,
  sla: '',
  ...props.item
})
// 旧计划未写时区时，调度器沿用上海时间。新建时等候环境配置，避免误用浏览器时区。
if (props.item && !props.item.timezone) form.timezone = 'Asia/Shanghai'
watch(timezone, (zone) => {
  if (!form.timezone && zone) form.timezone = zone
})
const zoneOptions = computed(() => [...new Set([...zones, timezone.value, props.item?.timezone].filter(Boolean))])
if (!form.name) form.name = current.value?.name || ''
const expression = computed(() => cron(form))
function retarget() {
  if (!props.item) form.name = current.value?.name || ''
}
async function save() {
  if (openedVersion !== project.value.opsRevision) {
    error.value = '运维配置已变化，请关闭后重新打开周期任务'
    return
  }
  const locked = [props.item?.target, form.target].find(releaseLocked)
  error.value = locked ? lockReason(locked) : scheduleError(form)
  if (!mode.value || !form.timezone) error.value = '尚未获取执行模式和时区，请稍后重试'
  if (!current.value) error.value = '请选择有效的工作流或离线任务'
  if (error.value || busy.value) return
  busy.value = true
  try {
    if (state.dirty) {
      const invalid = invalidParameters(doc.value)
      if (invalid) throw Error(invalid.message)
      await commit()
      if (state.dirty) throw Error('开发内容尚未提交，请提交后再保存调度')
    }
    if (openedVersion !== project.value.opsRevision) throw Error('运维配置已变化，请重新核对调度')
    const data = project.value.ops
    const item = {
      ...form,
      execution: mode.value,
      id: form.id || uid(),
      name: form.name.trim(),
      cron: expression.value,
      time: expression.value + ' · ' + form.timezone,
      updatedAt: new Date().toISOString()
    }
    const schedules = props.item
      ? data.schedules.map((s) => (s.id === item.id ? item : s))
      : [item, ...data.schedules]
    await updateOps({ ...data, schedules })
    notify('调度配置已保存')
    emit('close')
  } catch (e) {
    error.value = describe(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal
    :title="item ? '编辑周期任务' : '新建周期任务'"
    :ok="state.dirty ? '提交开发内容并保存' : '保存调度'"
    wide
    :error="error"
    :busy="busy"
    @submit="save"
    @close="emit('close')"
  >
    <div class="dg-grid">
      <label>调度名称<input v-model.trim="form.name" required maxlength="120" autofocus /></label>
      <label
        >调度对象<select
          v-choice
          data-searchable="按工作流、任务或表名筛选"
          v-model="form.target"
          @change="retarget"
          required
        >
          <optgroup label="工作流">
            <option v-for="t in list.filter(isFlow)" :key="t.id" :value="t.id" :disabled="releaseLocked(t.id)">
              {{ t.name }}
            </option>
          </optgroup>
          <optgroup label="离线任务">
            <option v-for="t in list.filter((t) => !isFlow(t))" :key="t.id" :value="t.id" :disabled="releaseLocked(t.id)">
              {{ t.name }} · {{ t.table }}
            </option>
          </optgroup>
        </select></label
      >
      <label
        >调度周期<select v-choice v-model="form.cycle">
          <option v-for="(label, id) in cycles" :key="id" :value="id">{{ label }}</option>
        </select></label
      >
      <label v-if="form.cycle === 'hourly'"
        >每小时第几分钟<input type="number" min="0" max="59" v-model.number="form.minute" required
      /></label>
      <label v-else-if="form.cycle === 'cron'"
        >Cron 表达式<input v-model="form.cron" required placeholder="30 0 * * *"
      /></label>
      <div v-else class="flex gap-2">
        <label v-if="form.cycle === 'weekly'" class="flex-1"
          >星期<select v-choice v-model.number="form.weekday">
            <option v-for="(v, i) in '日一二三四五六'" :key="i" :value="i">星期{{ v }}</option>
          </select></label
        >
        <label v-if="form.cycle === 'monthly'" class="flex-1"
          >日期<input type="number" min="1" max="31" required v-model.number="form.monthday"
        /></label>
        <label class="flex-1"
          >运行时间<DatePicker type="time" v-model="form.clock" label="运行时间" required
        /></label>
      </div>
      <label
        >时区<select v-choice v-model="form.timezone" :disabled="!form.timezone">
          <option v-for="z in zoneOptions" :key="z">{{ z }}</option>
        </select></label
      >
      <label
        >并发策略<select v-choice v-model="form.concurrency">
          <option value="skip">跳过本次</option>
          <option value="queue">排队等候</option>
          <option value="parallel">并行运行</option>
        </select></label
      >
      <label
        >生效时间<DatePicker type="datetime-local" v-model="form.start" label="生效时间" :max="form.end"
      /></label>
      <label
        >失效时间<DatePicker type="datetime-local" v-model="form.end" label="失效时间" :min="form.start"
      /></label>
    </div>
    <div class="grid grid-cols-3 gap-3">
      <label>重试次数<input type="number" min="0" max="100" required v-model.number="form.retries" /></label>
      <label
        >间隔（分钟）<input type="number" min="1" max="1440" required v-model.number="form.retryMinutes"
      /></label>
      <label>超时（分钟）<input type="number" min="1" max="10080" required v-model.number="form.timeout" /></label>
    </div>
    <label>就绪目标（SLA）<input v-model.trim="form.sla" placeholder="如 ADS 07:30 前就绪" /></label>
    <div class="dg-bar">
      <label class="inline"><input type="checkbox" v-model="form.enabled" />启用调度</label>
      <span class="dg-chip" :class="{ bad: !validCron(expression) }"
        >Cron　{{ expression }} · {{ form.timezone }}</span
      >
    </div>
    <p class="hint">
      {{ executionLabel }} ·
      {{ scheduler ? '启用后按所选时区触发，使用最新提交版本。' : '本环境当前未启用定时触发。'
      }}{{
        mode === 'dlc' ? '仅自动重试已明确失败的只读查询，云执行可能产生费用。' : '只检查任务和依赖，不执行脚本。'
      }}
    </p>
    <p v-if="state.dirty" class="text-amber-700">保存调度会同时提交所有未提交的开发内容。</p>
  </Modal>
</template>
