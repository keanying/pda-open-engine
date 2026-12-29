<!--
[INPUT]: 工作区、打包选择与服务端的相邻环境差异。
[OUTPUT]: 在任务标题栏搜索两列，识别新增与内容变更，逐项打开对比。
[POS]: 区分手选、子工作流与上游关联。服务端按预检版本再次校验依赖。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import { doc } from '../workspace/session'
import { memberSummary } from '../workflow/references'
import { collect } from './packaging.js'
import { matches } from '../../../components/release/difference.js'
import ChangeLabel from '../../../components/release/ChangeLabel.vue'
import VanishingInput from '../../../components/base/VanishingInput.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
const form = defineModel({ required: true })
const search = defineModel('search', { default: '' })
const props = defineProps({ summary: Object })
defineEmits(['compare'])
const status = computed(
  () => new Map((props.summary?.items || []).map((row) => [row.kind + ':' + row.id, row.status]))
)
const included = computed(() => collect(doc.value, form.value.flows, form.value.tasks, form.value.exclude))
const flows = computed(() => doc.value.flows.filter((t) => matches(t, search.value)))
const tasks = computed(() => doc.value.tasks.filter((t) => matches(t, search.value)))
function toggle(id, on) {
  const data = form.value
  const linked = included.value.linked.has(id)
  data.tasks = data.tasks.filter((k) => k !== id)
  data.exclude = data.exclude.filter((k) => k !== id)
  if (!linked && on) data.tasks.push(id)
  if (linked && !on) data.exclude.push(id)
}
const keeping = computed(() => form.value.exclude.filter((k) => included.value.linked.has(k)))

const missing = computed(() => keeping.value.filter((id) => status.value.get('task:' + id) === 'added'))
defineExpose({ keeping, missing })
</script>
<template>
  <div class="pick">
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
          <input v-else type="checkbox" v-model="form.flows" :value="f.id" :aria-label="f.name" />
          <TaskIcon :task="f" /><span class="truncate" v-tip="f.name">{{ f.name }}</span>
          <small class="truncate" v-tip="memberSummary(f)">{{ memberSummary(f) }}</small>
        </label>
        <button
          type="button"
          v-if="status.has('flow:' + f.id)"
          class="change"
          :aria-label="'对比工作流 ' + f.name"
          @click="$emit('compare', 'flow:' + f.id)"
        >
          <ChangeLabel :status="status.get('flow:' + f.id)" /><i class="fa-solid fa-angle-right"></i>
        </button>
      </div>
      <p v-if="!flows.length" class="hint">无匹配工作流</p>
    </section>
    <section>
      <header>
        任务 <span class="dg-chip">{{ included.tasks.size - keeping.length }}</span>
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
            :checked="included.tasks.has(t.id) && !keeping.includes(t.id)"
            @change="toggle(t.id, $event.target.checked)"
            :aria-label="t.name"
          />
          <TaskIcon :task="t" /><span class="truncate" v-tip="t.name">{{ t.name }}</span>
          <small class="truncate table-name" v-tip="t.table">{{ t.table }}</small>
        </label>
        <small v-if="included.linked.has(t.id)" :class="{ missing: missing.includes(t.id) }">
          {{ missing.includes(t.id) ? '需一起上线' : keeping.includes(t.id) ? '沿用目标版本' : '自动关联' }}
        </small>
        <button
          type="button"
          v-if="status.has('task:' + t.id)"
          class="change"
          :aria-label="'对比任务 ' + t.name"
          @click="$emit('compare', 'task:' + t.id)"
        >
          <ChangeLabel :status="status.get('task:' + t.id)" /><i class="fa-solid fa-angle-right"></i>
        </button>
      </div>
      <p v-if="!tasks.length" class="hint">无匹配任务</p>
    </section>
  </div>
  <p v-if="missing.length" class="missing" role="alert">
    目标环境缺少 {{ missing.length }} 个关联任务，请勾选标有“需一起上线”的任务。
  </p>
  <p v-else class="hint">勾选工作流会关联上游和全部成员。取消勾选关联任务可沿用目标环境的已有版本。</p>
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
  height: 46px;
  font-weight: 600;
}
.pick-search {
  width: min(24rem, 75%);
  min-width: 0;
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
