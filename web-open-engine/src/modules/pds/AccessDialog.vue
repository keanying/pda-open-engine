<!--
[INPUT]: 当前环境的授权目录。平台角色与当前环境授权、初始页签和管理员编辑资格。
[OUTPUT]: 超级管理员的权限只读。按角色上限编辑模块、功能、模型、字段、行、标签及查询能力。按行保留过滤值。按版本保存。
[POS]: 组织管理和各权限入口共用同一份草稿。取消不影响已生效的权限。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, reactive, ref, watch } from 'vue'
import FormDialog from '../../components/base/FormDialog.vue'
import { applyRole, assignable } from './governance.js'
import { roleLabels, featureLabels, profiles, identity } from '../../store/identity.js'
import { site, stageName } from '../../store/environment.js'
import { saveAccess } from '../../api/pds.js'
import { editPolicy, toPolicy, sections, products, tables, labels, fieldsOf } from './access.js'

const props = defineProps({ account: Object, section: String, editable: Boolean })
const emit = defineEmits(['close', 'saved', 'refresh'])
const draft = reactive(editPolicy(props.account))
const data = draft.data
const role = computed(() => draft.roles[0])
const profile = computed(() => profiles[role.value])
const fixed = computed(() => !!profile.value.fullData)
const canChange = props.editable && props.account.managed && props.account.id !== identity.user.id
const roles = canChange ? assignable() : props.account.roles
function choose(next) {
  if (role.value !== next) {
    applyRole(draft, next)
    error.value = ''
  }
}
watch(() => draft.modules.includes('PDQ'), enabled => {
  if (!enabled) { data.export=false; data.dlc=false }
})
const page = ref(props.section)
const error = ref(''), busy = ref(false), conflict = ref(false)
const available = computed(() => tables.filter(([, key]) => data.allModels || data.models.includes(key)))
const model = ref('')
watch(available, rows => {
  if (!rows.some(([, key]) => key === model.value)) model.value = rows[0]?.[1] || ''
}, { immediate: true })
const fields = computed(() => fieldsOf(model.value))
function limitFields(enabled) {
  if (enabled) data.fields[model.value] = fields.value.map(([field]) => field)
  else delete data.fields[model.value]
}
function limitRows(enabled) {
  if (enabled) data.rows[model.value] = { field: fields.value[0][0], values: '' }
  else delete data.rows[model.value]
}
async function submit() {
  if (!props.editable) return emit('close')
  if (busy.value || conflict.value) return
  busy.value = true
  error.value = ''
  try {
    const saved = await saveAccess(props.account.id, toPolicy(draft))
    emit('saved', saved)
  } catch (e) {
    error.value = e.message
    conflict.value = e.status === 409
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <FormDialog wide :title="(editable ? '配置权限' : '查看权限') + ' · ' + account.name + '（' + account.id + '）'"
    :ok="editable ? '保存权限' : '关闭'" :dismiss="!editable" :disabled="conflict" :busy="busy" :error="error"
    @submit="submit" @close="emit('close')">
    <p v-if="fixed" class="text-slate-500">超级管理员在所有环境拥有全部模块、功能和数据权限。导出仍需审批。</p>
    <p v-else class="text-slate-500">平台角色在所有环境生效。模块、功能和数据授权仅在{{ stageName[site.stage] }}环境生效。</p>
    <nav class="flex flex-wrap gap-1 border-b border-slate-100" aria-label="权限类别">
      <button v-for="(title, key) of sections" :key="key" type="button" :aria-pressed="page === key"
        class="scope-tab" @click="page = key">{{ title }}</button>
    </nav>
    <div class="scope-body">
      <fieldset v-if="page === 'modules' || page === 'features'" :disabled="!editable || busy">
        <legend>平台角色</legend>
        <div class="flex flex-wrap items-center gap-3">
          <select v-choice aria-label="平台角色" :value="role" :disabled="!canChange" class="min-w-36" @change="choose($event.target.value)">
            <option v-for="key of roles" :key="key" :value="key">{{ roleLabels[key] }}</option>
          </select>
          <button v-if="editable && !fixed" type="button" class="op" @click="applyRole(draft,role)">恢复角色默认权限</button>
        </div>
        <p v-if="!account.managed">预置账号的角色由统一身份配置维护。</p>
        <p v-else-if="canChange">切换角色会重置其他环境的授权。退出超级管理员或改为普通时清空原数据权限。</p>
        <template v-if="page === 'modules'">
          <h3>模块访问</h3>
          <p>工作台始终开放。PDA 包含其他平台页面。PDS 入口按功能授权。</p>
          <div class="options">
            <label v-for="(label, key) of products" :key="key" class="inline choice">
              <input v-model="draft.modules" type="checkbox" :value="key" :disabled="fixed || !profile.modules.includes(key)" />
              <b>{{ key }}</b>{{ label }}
            </label>
          </div>
        </template>
        <template v-else>
          <h3>允许执行的操作</h3>
          <p v-if="!fixed">仅可收回或恢复当前角色范围内的功能。业务操作还需要对应的模块权限。</p>
          <div v-if="profile.features.length" class="options">
            <label v-for="key of profile.features" :key="key" class="inline choice">
              <input v-model="draft.features" type="checkbox" :value="key" :disabled="fixed" />{{ featureLabels[key] }}
            </label>
          </div>
          <p v-else>普通角色只可访问工作台和查看本人申请。</p>
        </template>
        <template v-if="draft.modules.includes('PDQ')">
          <h3>查询能力</h3>
          <div class="flex flex-wrap gap-5">
            <label class="inline"><input v-model="data.export" type="checkbox" :disabled="fixed" />允许申请导出</label>
            <label class="inline"><input v-model="data.dlc" type="checkbox" :disabled="fixed" />允许查询 DLC</label>
          </div>
          <p>DLC 数据范围由云端执行身份控制。本地模型、字段和行限制不会传到云端。</p>
        </template>
      </fieldset>
      <div v-else-if="fixed" class="py-6">
        <h3>{{ {models:'全部模型',tags:'全部标签',fields:'全部字段',rows:'全部数据行'}[page] }}</h3>
        <p>包含当前环境后续新增的数据，不需要逐项授权。</p>
      </div>
      <EmptyState v-else-if="role === 'ordinary'" text="普通角色没有业务数据权限" hint="先选择可访问业务模块的角色。">
        <button v-if="canChange" class="minor" type="button" @click="page='modules'">选择角色</button>
      </EmptyState>
      <fieldset v-else-if="page === 'models'" :disabled="!editable || busy">
        <legend>可授权模型</legend>
        <p>未授权模型时可执行 SELECT 1。取消模型授权并保存会清除该模型的字段和行设置。</p>
        <label class="inline"><input type="checkbox" v-model="data.allModels" />全部模型（含后续新增）</label>
        <div class="options">
          <p v-if="!tables.length">当前环境没有可授权模型</p>
          <label v-for="[name, code] of tables" :key="code" class="inline choice">
            <input v-if="data.allModels" type="checkbox" checked disabled />
            <input v-else v-model="data.models" type="checkbox" :value="code" />
            <span>{{ name }}<code>{{ code }}</code></span>
          </label>
        </div>
      </fieldset>
      <fieldset v-else-if="page === 'tags'" :disabled="!editable || busy">
        <legend>可见标签</legend>
        <p>标签可见范围与底层模型查询权限分开配置。查询标签引用的字段仍需获得授权。</p>
        <label class="inline"><input v-model="data.allTags" type="checkbox" />全部标签（含后续新增）</label>
        <div class="options">
          <p v-if="!labels.length">当前环境没有可授权标签</p>
          <label v-for="[name, code] of labels" :key="code" class="inline choice">
            <input v-if="data.allTags" type="checkbox" checked disabled />
            <input v-else v-model="data.tags" type="checkbox" :value="code" />
            <span>{{ name }}<code>{{ code }}</code></span>
          </label>
        </div>
      </fieldset>
      <EmptyState v-else-if="!model" text="尚未授权模型" hint="添加模型后可以继续设置字段和行范围。">
        <button v-if="editable" type="button" class="minor" @click="page = 'models'">选择模型</button>
      </EmptyState>
      <template v-else>
        <label class="inline mb-4">已授权模型
          <select v-choice v-model="model" class="control flex-1" aria-label="已授权模型">
            <option v-for="[name, code] of available" :key="code" :value="code">
              {{ name }} · {{ code }}{{ data[page][code] ? ' · 已限定' : '' }}
            </option>
          </select>
        </label>
        <fieldset v-if="page === 'fields'" :disabled="!editable || busy">
          <legend>可读字段</legend>
          <p>默认允许读取全部字段。限制后只允许查询勾选的字段，脱敏规则仍然生效。</p>
          <label class="inline"><input type="checkbox" :checked="!!data.fields[model]" @change="limitFields($event.target.checked)" />限定可读字段</label>
          <div v-if="data.fields[model]" class="options">
            <label v-for="[field, name] of fields" :key="field" class="inline choice">
              <input v-model="data.fields[model]" type="checkbox" :value="field" />
              <span>{{ name }}<code>{{ field }}</code></span>
            </label>
          </div>
        </fieldset>
        <fieldset v-else :disabled="!editable || busy">
          <legend>允许访问的行</legend>
          <p>按一个字段的原始值精确匹配。在关联与汇总前生效，过滤字段可以不对账号展示。</p>
          <label class="inline"><input type="checkbox" :checked="!!data.rows[model]" @change="limitRows($event.target.checked)" />限定行范围</label>
          <template v-if="data.rows[model]">
            <label>过滤字段
              <select v-choice v-model="data.rows[model].field" class="control" aria-label="过滤字段" :key="model">
                <option v-for="[field, name] of fields" :key="field" :value="field">{{ name }} · {{ field }}</option>
              </select>
            </label>
            <label>允许值（每行一个，最多 100 个）
              <textarea v-model="data.rows[model].values" rows="4" placeholder="输入过滤字段的原始值，每行一个" />
            </label>
          </template>
        </fieldset>
      </template>
    </div>
    <template #footer>
      <button v-if="conflict" type="button" class="minor mr-auto" @click="emit('refresh')">刷新账号列表</button>
      <small v-else-if="editable" class="text-slate-500 mr-auto">权限变更后，原临时授权、待审申请和查询结果将失效。</small>
    </template>
  </FormDialog>
</template>
<style scoped>
.scope-tab { padding: .55rem .85rem; color: #64748b; border-bottom: 2px solid transparent; }
.scope-tab:hover, .scope-tab[aria-pressed=true] { color: var(--dg-accent); }
.scope-tab[aria-pressed=true] { border-color: currentColor; font-weight: 600; }
.scope-body { min-height: min(26rem, 43dvh); flex: none; }
fieldset { display: grid; gap: .8rem; min-width: 0; }
legend, h3 { font-weight: 600; color: #1e293b; }
legend { margin-bottom: .5rem; }
h3 { margin-top: .6rem; }
p, code { font-size: .88rem; line-height: 1.6; color: #64748b; }
code { display: block; overflow-wrap: anywhere; }
.options { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr)); gap: .55rem; }
.choice { padding: .65rem; border: 1px solid var(--dg-line); border-radius: .5rem; }
.choice:has(:checked) { border-color: #cfd0fa; background: #f6f6ff; }
label:has(input:enabled) { cursor: pointer; }
label.inline { gap: .65rem; }
</style>
