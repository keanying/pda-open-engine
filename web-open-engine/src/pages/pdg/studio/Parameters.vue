<!--
[INPUT]: 当前工作流或开发任务。parameters 生成环境变量并校验名称。
[OUTPUT]: 编辑有类型的参数列表。查询参数交给查询页，其他参数写入开发草稿。
[POS]: 开发工作区右侧浮层。固定后为中心编辑区保留空间。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { modify } from './session'
import { listOf, isFlow } from './design'
import { paramError, envOf, types, fieldType } from './parameters'
const props = defineProps({ target: { type: Object, required: true }, query: Boolean })
const emit = defineEmits(['replace'])
const key = props.query ? 'pda.pdg.queryParamsPinned' : 'pda.pdg.paramsPinned'
const rail = ref(),
  table = ref(),
  hover = ref(false),
  roomy = ref(false),
  drawer = ref(false)
const saved = ref(localStorage.getItem(key) === '1')
const pinned = computed({
  get: () => (roomy.value ? saved.value : drawer.value),
  set: (value) => {
    if (roomy.value) {
      saved.value = value
      localStorage.setItem(key, value ? '1' : '0')
    } else drawer.value = value
  }
})
let observer
function outside(e) {
  if (drawer.value && !rail.value?.contains(e.target)) close()
}
onMounted(() => {
  const box = rail.value.parentElement,
    nav = box.firstElementChild
  observer = new ResizeObserver(() => {
    // 两边同时固定时，至少给中间的编辑区留出约 480 像素。
    const space = box.clientWidth - nav.offsetWidth
    const wide = space >= Math.max(550, window.innerWidth * 0.39) + 500
    if (wide !== roomy.value) {
      roomy.value = wide
      drawer.value = false
      hover.value = false
    }
  })
  observer.observe(box)
  observer.observe(nav)
  document.addEventListener('pointerdown', outside, true)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  document.removeEventListener('pointerdown', outside, true)
})
const rows = computed(() => props.target.parameters || [])
const error = computed(() => paramError(rows.value))
watch(
  () => props.target.id,
  () => {
    drawer.value = false
  }
)
function edit(fn, merge) {
  if (props.query) {
    const data = structuredClone(rows.value)
    fn(data)
    emit('replace', data)
    return
  }
  modify(
    listOf(props.target),
    props.target.id,
    (t) => {
      fn((t.parameters ??= []))
      t.env = envOf(t.parameters)
    },
    merge
  )
}
function change(i, k, v) {
  edit(
    (rows) => {
      const p = rows[i]
      p[k] = v
      if (k === 'type') {
        if (v === 'boolean') p.value = 'true'
        else if (fieldType(v) !== 'text') p.value = ''
      }
    },
    'param:' + i + k
  )
}
async function add() {
  edit((rows) => rows.push({ name: '', type: 'string', value: '', desc: '' }))
  await nextTick()
  table.value?.querySelector('tbody tr:last-child input')?.focus()
}
function close() {
  pinned.value = false
  hover.value = false
}
defineExpose({
  open: () => {
    pinned.value = true
  }
})
</script>
<template>
  <aside
    ref="rail"
    class="param-rail"
    :class="{ pinned, hover, compact: !roomy }"
    @mouseenter="hover = true"
    @mouseleave="hover = false"
  >
    <button v-if="!pinned" class="rail" aria-label="展开参数设置" @click="pinned = true">
      <i class="fa-solid fa-sliders"></i><span>参数设置</span
      ><b class="dg-chip" :class="{ bad: error }">{{ rows.length }}</b>
      <i class="fa-solid fa-angles-left mt-auto"></i>
    </button>
    <section
      v-if="pinned || hover"
      class="param-body panel dg-stack"
      :class="{ overlay: !pinned }"
      @keydown.esc="close"
    >
      <header class="dg-bar">
        <h2>
          {{ query ? '查询' : isFlow(target) ? '工作流' : '任务' }}参数 <small>{{ rows.length }}</small>
        </h2>
        <button
          class="op-icon ml-auto"
          v-tip="pinned ? '收起参数设置' : '固定参数设置'"
          :aria-label="pinned ? '收起参数设置' : '固定参数设置'"
          @click="pinned ? close() : (pinned = true)"
        >
          <i class="fa-solid" :class="pinned ? 'fa-angles-right' : 'fa-thumbtack'"></i>
        </button>
      </header>
      <p class="hint mt-1 mb-3 truncate">{{ target.name }}</p>
      <div class="dg-table-wrap" ref="table">
        <table class="semi-table dg-table params">
          <thead>
            <tr>
              <th>参数名</th>
              <th>类型</th>
              <th>值</th>
              <th>描述</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(p, i) in rows" :key="i">
              <td>
                <input
                  class="dg-input"
                  :aria-label="'参数名 ' + (i + 1)"
                  :value="p.name"
                  @input="change(i, 'name', $event.target.value)"
                  placeholder="参数名"
                  v-tip="p.name"
                />
              </td>
              <td>
                <select
                  class="dg-input"
                  :aria-label="'参数类型 ' + (i + 1)"
                  :value="p.type"
                  @change="change(i, 'type', $event.target.value)"
                >
                  <option v-for="(label, id) in types" :value="id" :key="id">{{ label }}</option>
                </select>
              </td>
              <td>
                <select
                  v-if="p.type === 'boolean'"
                  class="dg-input"
                  :aria-label="'参数值 ' + (i + 1)"
                  :value="p.value"
                  @change="change(i, 'value', $event.target.value)"
                >
                  <option>true</option>
                  <option>false</option>
                </select>
                <input
                  v-else
                  class="dg-input"
                  :aria-label="'参数值 ' + (i + 1)"
                  :type="fieldType(p.type)"
                  :step="p.type === 'number' ? 'any' : 1"
                  :value="p.value"
                  @input="change(i, 'value', $event.target.value)"
                  :placeholder="p.type === 'expression' ? '$[yyyy-MM-dd-1]' : '值'"
                  v-tip="p.value"
                />
              </td>
              <td>
                <input
                  class="dg-input"
                  :aria-label="'参数描述 ' + (i + 1)"
                  :value="p.desc"
                  @input="change(i, 'desc', $event.target.value)"
                  placeholder="参数描述"
                  v-tip="p.desc"
                />
              </td>
              <td>
                <button
                  class="op-icon"
                  :aria-label="'删除参数 ' + (i + 1)"
                  @click="edit((r) => r.splice(i, 1))"
                  v-tip="'删除参数'"
                >
                  <i class="fa-solid fa-trash-can"></i>
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        <button class="minor w-full my-3" @click="add"><i class="fa-solid fa-plus"></i>添加参数</button>
      </div>
      <p v-if="error" role="alert" class="text-rose-600 py-2">{{ error }}</p>
      <p class="hint pt-2">
        时间表达式以调度时间为准，如 $[yyyyMMdd-1] 表示前一天。{{
          query ? '修改后随查询保存。' : '修改后随项目提交。'
        }}
      </p>
    </section>
  </aside>
</template>
<style scoped>
.param-rail {
  position: relative;
  flex: none;
  width: 2.65rem;
  min-height: 0;
}
.param-rail.pinned:not(.compact) {
  width: clamp(550px, 39vw, 46rem);
}
.rail {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 0.8rem;
  width: 100%;
  height: 100%;
  background: #fff;
  border: 1px solid #e1e4ed;
  border-radius: 11px;
  padding: 1rem 0;
  color: #53637c;
}
.rail span {
  writing-mode: vertical-lr;
  letter-spacing: 0.18em;
}
.param-body {
  height: 100%;
  padding: 1rem !important;
}
.param-body.overlay {
  position: absolute;
  inset: 0 calc(100% - 2px) 0 auto;
  width: min(48rem, 78vw);
  box-shadow: 0 8px 28px #1e293b22;
  z-index: 14;
}
.params {
  min-width: 39rem;
  table-layout: fixed;
}
.params :is(th, td) {
  padding: 0.5rem 0.25rem;
}
.params :is(th, td):nth-child(2) {
  width: 8.5rem;
}
.params :is(th, td):nth-child(3) {
  width: 12rem;
}
.params :is(th, td):last-child {
  width: 2.25rem;
}
.params .dg-input {
  width: 100%;
  height: 2.3rem;
  text-overflow: ellipsis;
  padding: 0.3rem 0.45rem;
}
.param-rail.compact.pinned .param-body {
  position: absolute;
  inset: 0 0 0 auto;
  width: min(48rem, 78vw);
  box-shadow: 0 8px 28px #1e293b22;
  z-index: 14;
}
</style>
