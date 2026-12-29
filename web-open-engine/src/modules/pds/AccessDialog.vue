<!--
[INPUT]: 账号当前授权、初始页签和管理员编辑资格。
[OUTPUT]: 编辑模块、业务角色、模型、字段、行、标签及查询能力。按版本保存。
[POS]: 组织管理和五个权限入口共用同一份草稿。取消不影响已生效的权限。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, reactive, ref, watch } from 'vue'
import FormDialog from '../../components/base/FormDialog.vue'
import { roleLabels } from '../../store/identity.js'
import { saveAccess } from '../../api/pds.js'
import { editPolicy, toPolicy, sections, products, tables, labels, fieldsOf } from './access.js'

const props = defineProps({ account: Object, section: String, editable: Boolean })
const emit = defineEmits(['close', 'saved', 'refresh'])
const draft = reactive(editPolicy(props.account))
const data = draft.data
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
    <nav class="flex flex-wrap gap-1 border-b border-slate-100" aria-label="权限类别">
      <button v-for="(title, key) of sections" :key="key" type="button" :aria-pressed="page === key"
        class="scope-tab" @click="page = key">{{ title }}</button>
    </nav>
    <div class="scope-body">
      <fieldset v-if="page === 'modules'" :disabled="!editable || busy">
        <legend>模块访问</legend>
        <p>首页始终开放。PDA 包含数据资产、消息和任务中心等其他平台页面。</p>
        <div class="options">
          <label v-for="(label, key) of products" :key="key" class="inline choice">
            <input v-model="draft.modules" type="checkbox" :value="key" />
            <b>{{ key }}</b>{{ label }}
          </label>
        </div>
        <h3>业务角色</h3>
        <p>{{ account.managed ? '选择可执行的操作。开发需要 PDG，审批与发布需要 PDS。' : '预置账号的角色由统一身份配置维护。' }}</p>
        <div class="flex flex-wrap gap-4">
          <label v-for="key of account.managed ? ['viewer','developer','reviewer','publisher'] : account.roles"
            :key="key" class="inline">
            <input v-model="draft.roles" type="checkbox" :disabled="!account.managed" :value="key" />{{ roleLabels[key] }}
          </label>
        </div>
        <h3>查询能力</h3>
        <div class="flex flex-wrap gap-5">
          <label class="inline"><input v-model="data.export" type="checkbox" />允许申请导出</label>
          <label class="inline"><input v-model="data.dlc" type="checkbox" />允许查询 DLC</label>
        </div>
        <p>DLC 按云端执行身份授权。本地模型、字段和行范围仅对本地查询生效。</p>
      </fieldset>
      <fieldset v-else-if="page === 'models'" :disabled="!editable || busy">
        <legend>本地查询模型</legend>
        <p>未授权模型时可执行 SELECT 1。取消模型授权并保存会清除该模型的字段和行设置。</p>
        <label class="inline"><input type="checkbox" v-model="data.allModels" />全部模型（含后续新增）</label>
        <div class="options">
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
              <textarea v-model="data.rows[model].values" rows="4" placeholder="输入允许值，例如 SH001" />
            </label>
          </template>
        </fieldset>
      </template>
    </div>
    <template #footer>
      <button v-if="conflict" type="button" class="minor mr-auto" @click="emit('refresh')">刷新账号列表</button>
      <small v-else-if="editable" class="text-slate-500 mr-auto">保存后，下次访问按新权限校验。</small>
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
