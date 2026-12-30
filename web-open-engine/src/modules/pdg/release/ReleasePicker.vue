<!--
[INPUT]: 工作区、上线锁、打包选择与服务端的相邻环境差异。
[OUTPUT]: 搜索工作流和任务，逐项对比代码或关联配置。逐项勾选、全选搜索结果、恢复变更项和定位缺失依赖。
[POS]: 区分手选、子工作流与上游关联。服务端按预检版本再次校验依赖。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import { doc } from '../workspace/session'
import { lockTip, releaseLocked } from '../workspace/leases'
import { memberSummary } from '../workflow/references'
import { configChanges, selectionScope, selectVisible, taskChoices } from './packaging.js'
import { matches } from '../../../components/release/difference.js'
import ChangeLabel from '../../../components/release/ChangeLabel.vue'
import VanishingInput from '../../../components/base/VanishingInput.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
const form = defineModel({ required: true })
const search = defineModel('search', { default: '' })
const props = defineProps({ summary: Object, busy: Boolean })
defineEmits(['compare'])
const status = computed(
  () => new Map((props.summary?.items || []).map((row) => [row.kind + ':' + row.id, row.status]))
)
const settings = computed(() => configChanges(props.summary))
function ruleChange(kind, id) {
  return status.value.get(kind + ':' + id) === 'same' && settings.value.get(id)
}
const included = computed(() => selectionScope(doc.value, form.value, props.summary))
const flows = computed(() => doc.value.flows.filter((t) => matches(t, search.value)))
const tasks = computed(() => doc.value.tasks.filter((t) => matches(t, search.value)))
const selectable = computed(() => tasks.value.filter((t) => !releaseLocked(t.id)))
const checked = computed(() => selectable.value.filter((t) => included.value.selected.has(t.id)).length)
const keeping = computed(() => included.value.keeping)
const missing = computed(() => included.value.missing)
const absent = computed(() => new Set(missing.value))
const firstMissing = computed(() => missing.value.length && doc.value.tasks.find((t) => t.id === missing.value[0]))
function toggle(rows, on) {
  form.value.tasks = selectVisible(form.value.tasks, rows, on)
}
defineExpose({ keeping, missing })
</script>
<template>
  <div class="pick" :inert="busy">
    <section>
      <header>
        工作流 <span class="dg-chip">{{ included.flows.size }}</span>
      </header>
      <div class="pick-row" v-for="f in flows" :key="f.id">
        <label class="inline">
          <input
            type="checkbox"
            v-if="included.flows.has(f.id) && !form.flows.includes(f.id)"
            disabled
            checked
            :aria-label="f.name"
          />
          <input v-else type="checkbox" :disabled="releaseLocked(f.id) && !form.flows.includes(f.id)" v-model="form.flows" :value="f.id" :aria-label="f.name" />
          <TaskIcon :task="f" /><span class="truncate" v-tip="f.name">{{ f.name }}</span>
          <small v-if="releaseLocked(f.id)" class="text-amber-700" v-tip="lockTip(f.id)">上线锁定中</small>
          <small v-else class="truncate" v-tip="memberSummary(f)">{{ memberSummary(f) }}</small>
        </label>
        <button
          type="button"
          v-if="status.has('flow:' + f.id)"
          class="change"
          :aria-label="'对比工作流 ' + f.name"
          @click="$emit('compare', ruleChange('flow', f.id) || 'flow:' + f.id)"
        >
          <span v-if="ruleChange('flow', f.id)" class="text-emerald-700">配置变更</span>
          <ChangeLabel v-else :status="status.get('flow:' + f.id)" /><i class="fa-solid fa-angle-right"></i>
        </button>
      </div>
      <p v-if="!flows.length" class="hint">无匹配工作流</p>
    </section>
    <section>
      <header>
        任务 <span class="dg-chip">{{ form.tasks.length }}/{{ doc.tasks.length }}</span>
        <label class="inline all">
          <input
            type="checkbox"
            :aria-label="search.trim() ? '全选搜索结果中的任务' : '全选任务'"
            :disabled="!selectable.length"
            :checked="selectable.length > 0 && checked === selectable.length"
            :indeterminate="checked > 0 && checked < selectable.length"
            @change="toggle(selectable, $event.target.checked)"
          />
          {{ search.trim() ? `全选结果（${selectable.length}）` : '全选' }}
        </label>
        <button
          type="button"
          class="dg-link"
          @click="form.tasks = taskChoices(summary, releaseLocked)"
          v-tip="'勾选未锁定的新增和变更任务，清除其他勾选'"
        >
          仅选变更
        </button>
        <VanishingInput
          live
          v-model="search"
          class="pick-search"
          label="搜索上线对象"
          :placeholders="['搜索工作流、任务或表标识']"
        />
      </header>
      <div class="pick-row" v-for="t in tasks" :key="t.id">
        <label class="inline">
          <input
            type="checkbox"
            :disabled="releaseLocked(t.id) && !included.selected.has(t.id)"
            :checked="included.selected.has(t.id)"
            @change="toggle([t], $event.target.checked)"
            :aria-label="t.name"
          />
          <TaskIcon :task="t" /><span class="truncate" v-tip="t.name + ' · 任务标识 ' + t.id">{{ t.name }}</span>
          <small class="truncate table-name" v-tip="t.table">{{ t.table }}</small>
        </label>
        <small v-if="releaseLocked(t.id)" class="text-amber-700" v-tip="lockTip(t.id)">上线锁定中</small>
        <small v-else-if="included.linked.has(t.id)" :class="{ missing: absent.has(t.id) }">
          {{ absent.has(t.id) ? '需一起上线' : included.selected.has(t.id) ? '关联任务' : '沿用目标版本' }}
        </small>
        <button
          type="button"
          v-if="status.has('task:' + t.id)"
          class="change"
          :aria-label="'对比任务 ' + t.name"
          @click="$emit('compare', ruleChange('task', t.id) || 'task:' + t.id)"
        >
          <span v-if="ruleChange('task', t.id)" class="text-emerald-700">配置变更</span>
          <ChangeLabel v-else :status="status.get('task:' + t.id)" /><i class="fa-solid fa-angle-right"></i>
        </button>
      </div>
      <p v-if="!tasks.length" class="hint">无匹配任务</p>
    </section>
  </div>
  <p v-if="firstMissing" class="missing" role="alert">
    <span>目标环境缺少「{{ firstMissing.name }}」<template v-if="missing.length > 1">等 {{ missing.length }} 个关联任务</template>，请勾选后一起上线。</span>
    <button type="button" class="dg-link shrink-0" :disabled="busy" @click="search = firstMissing.id">
      定位缺失任务
    </button>
  </p>
  <p v-else class="hint">所选工作流和任务一并发布参数、调度和数据基线。未勾选的关联任务沿用目标版本及配置。空工作流保留结构。</p>
</template>
<style scoped>
.pick {
  display: grid;
  grid-template-columns: minmax(250px, 2fr) minmax(0, 3fr);
  gap: 12px;
}
section {
  border: 1px solid var(--dg-line);
  border-radius: 9px;
  overflow: auto;
  max-height: 48dvh;
  min-height: min(220px, 38dvh);
}
.pick-row,
section header,
p {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 13px;
  border-bottom: 1px solid #f1f3f7;
}
section header {
  background: #f7f9fd;
  position: sticky;
  top: 0;
  z-index: 2;
  min-height: 46px;
  padding-block: 6px;
  flex-wrap: wrap;
  font-weight: 600;
}
.all {
  display: inline-flex;
  flex-direction: row;
  white-space: nowrap;
  align-items: center;
  gap: 5px;
  cursor: pointer;
}
.pick-search {
  width: min(24rem, 75%);
  flex: 1 1 10rem;
  min-width: min(100%, 10rem);
  margin-left: auto;
  font-weight: 400;
}
p {
  padding: 10px;
  border-bottom: 0;
}
.pick-row:hover,
.pick-row:focus-within {
  background: #f7f8ff;
}
.pick-row label {
  flex: 1;
  min-width: 0;
  cursor: pointer;
  min-height: 40px;
}
.pick-row label span {
  min-width: 0;
}
.pick-row label input {
  flex: none;
}
small,
.change {
  color: #64748b;
  font-weight: 400;
  white-space: nowrap;
}
.table-name {
  flex: 1;
  min-width: 0;
}
.change {
  display: inline-flex;
  align-items: center;
  justify-content: end;
  gap: 7px;
  min-width: 6em;
  padding: 7px 0;
}
.change i {
  font-size: 10px;
  color: #94a3b8;
}
.change:hover i {
  color: #5355df;
}
.missing {
  overflow-wrap: anywhere;
  color: #bd2942;
}
@media (max-width: 960px) {
  .pick {
    grid-template-columns: minmax(215px, 0.8fr) minmax(0, 1.4fr);
    gap: 8px;
  }
  .pick-row,
  section header {
    padding-inline: 8px;
    gap: 5px;
  }
  .pick-row label {
    flex-wrap: wrap;
    padding-block: 6px;
  }
  .table-name {
    flex-basis: 100%;
    padding-left: 2rem;
  }
  .change {
    min-width: 0;
  }
}
@media (max-width: 690px) {
  .pick {
    grid-template-columns: minmax(0, 1fr);
  }
  section {
    min-height: 0;
    max-height: 34dvh;
  }
}
</style>
