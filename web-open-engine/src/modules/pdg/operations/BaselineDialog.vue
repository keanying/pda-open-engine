<!--
[INPUT]: 上线锁、公共 FormDialog 提供弹窗。当前环境和创建来源、服务时区、已提交的保障对象与打开时的运维版本。v-choice 筛选保障对象，DatePicker 选择保障时间。
[OUTPUT]: 保存基线名称、保障对象、每日截止时间、负责人和页面告警规则。
[POS]: 只写运维版本。草稿中的新对象需先在数据开发提交。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { reactive, ref } from 'vue'
import { site, stageName } from '../../../store/pdgEnvironment.js'
import { releaseLocked, lockReason } from '../workspace/leases'
import { committed as doc, project, uid, describe, notify } from '../workspace/session'
import { updateOps, timezone } from './run'
import { events, checkBaseline } from './baseline'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ item: Object })
const emit = defineEmits(['close'])
const openedVersion = project.value.opsRevision
const busy = ref(false)
const error = ref('')
const form = reactive({
  id: uid(),
  originStage: props.item ? props.item.originStage : site.stage,
  name: '',
  owner: '',
  target: '',
  enabled: true,
  time: '08:00',
  lead: 30,
  ...props.item,
  events: [...(props.item?.events || ['late', 'failed'])]
})
async function save() {
  if (busy.value) return
  if (openedVersion !== project.value.opsRevision) {
    error.value = '运维配置已变化，请关闭后重新打开基线'
    return
  }
  const ops = project.value.ops
  const locked = [props.item?.target, form.target].find(releaseLocked)
  error.value = locked ? lockReason(locked) : checkBaseline(form, ops.baselines)
  if (error.value) return
  const item = {
    ...form,
    name: form.name.trim(),
    events: [...form.events],
    lead: form.events.includes('warning') ? form.lead : 0
  }
  const same = ['target', 'time', 'lead', 'enabled'].every((key) => props.item?.[key] === item[key])
  if (!same || item.events.length !== props.item.events?.length || item.events.some((event) => !props.item.events.includes(event)))
    delete item.ack
  const baselines = props.item ? ops.baselines.map((b) => (b.id === item.id ? item : b)) : [item, ...ops.baselines]
  busy.value = true
  try {
    await updateOps({ ...ops, baselines })
    notify(stageName[site.stage] + '环境的基线与告警设置已保存')
    emit('close', true)
  } catch (e) {
    error.value = describe(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal :title="item ? '编辑基线' : '新建基线'" :busy="busy" :error="error" @submit="save" @close="emit('close')">
    <p class="hint">当前环境 · {{ stageName[site.stage] }}　仅监控本环境实例，随保障对象发布到下一环境。</p>
    <div class="dg-grid">
      <label
        >基线名称<input v-model.trim="form.name" maxlength="100" required autofocus placeholder="填写基线名称"
      /></label>
      <label>负责人<input v-model.trim="form.owner" maxlength="60" placeholder="填写值班人或团队" /></label>
    </div>
    <div class="grid gap-2">
      <label for="dg-target">保障对象</label>
      <select
        v-choice
        data-searchable="按工作流、任务或表名筛选"
        id="dg-target"
        v-model="form.target"
        required
        aria-label="保障对象"
      >
        <option disabled value="">选择一个工作流或任务</option>
        <optgroup v-if="doc.flows.length" label="工作流">
          <option v-for="f in doc.flows" :key="f.id" :value="f.id" :disabled="releaseLocked(f.id)">{{ f.name }}</option>
        </optgroup>
        <optgroup v-if="doc.tasks.length" label="任务">
          <option v-for="t in doc.tasks" :key="t.id" :value="t.id" :disabled="releaseLocked(t.id)">{{ t.name }} {{ t.table }}</option>
        </optgroup>
      </select>
    </div>
    <div class="dg-grid">
      <label>每日保障时间<DatePicker type="time" v-model="form.time" label="每日保障时间" required /></label>
      <label class="inline self-end pb-2"><input type="checkbox" v-model="form.enabled" />启用基线</label>
    </div>
    <fieldset class="grid gap-3 border-t pt-3">
      <legend class="font-semibold pr-2">告警设置</legend>
      <label v-for="(name, event) in events" :key="event" class="inline">
        <input
          type="checkbox"
          :value="event"
          v-model="form.events"
          :aria-label="name"
          @change="event === 'warning' && !form.lead && (form.lead = 30)"
        />{{ name }}
      </label>
      <label v-if="form.events.includes('warning')" class="inline">
        提前<input
          aria-label="提前分钟数"
          class="w-24"
          type="number"
          min="1"
          max="1440"
          required
          v-model.number="form.lead"
        />分钟预警
      </label>
      <p class="hint">
        按
        {{
          timezone || '服务时区'
        }}
        判断。告警展示在数据基线和基线监控中，不向负责人发送外部消息。取消所有勾选可仅跟踪状态。
      </p>
    </fieldset>
  </Modal>
</template>
