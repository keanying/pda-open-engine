<!--
[INPUT]: 已授权范围、申请来源、模型字段与标签目录、PDG 启用环境。
[OUTPUT]: 只为本人申请指定字段和行、标签或受控环境的临时运维权限。
[POS]: PDS 统一受理跨模块申请。服务端裁定申请范围、期限与审批人。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { can, canModel, canTag, canModule, identity } from '../../store/identity.js'
import { stageName } from '../../store/pdgEnvironment.js'
import { ui, go } from '../../store/workspace.js'
import { loadEnvironments } from '../../api/pdg.js'
import { sendRequest } from '../../api/pds.js'
import { tables, labels, fieldsOf } from '../../modules/pds/access.js'
import { requestInput, kinds, requestScope } from '../../modules/pds/requests.js'

const target = ui.accessIntent
ui.accessIntent = null
const match = ([name, code]) => target ? target.asset === code : name === ui.asset || code === ui.asset
const ops = can('requestOps') && !can('operate') && canModule('PDG')
const dataAccess = ['PDA','PDT','PDQ'].some(m => canModule(m))
const choices = [...(dataAccess ? ['model','tag'] : []), ...(ops ? ['ops'] : [])]
const initial = choices.includes(target?.kind) ? target.kind : dataAccess && labels.some(match) ? 'tag' : choices[0]
const form = reactive({ kind:initial, asset:'', days:7, reason:'', fields:[], limit:false, field:'', values:'' })
const stages = ref([]), loading = ref(false), busy = ref(false), error = ref('')
const items = computed(() => {
  if (form.kind === 'model') return tables.filter(([,code]) => !canModel(code))
  if (form.kind === 'tag') return labels.filter(([,code]) => !canTag(code))
  return stages.value.map(stage => [stageName[stage] + '环境',stage])
})
const fields = computed(() => fieldsOf(form.asset))
const isOps = computed(() => form.kind === 'ops')
const periods = computed(() => isOps.value ? [1,7] : [7,30,90])
const all = computed(() => form.fields.length === fields.value.length)
async function chooseType() {
  error.value = ''
  form.asset = ''
  form.days = periods.value[0]
  if (isOps.value) {
    loading.value = true
    try {
      const config = await loadEnvironments()
      stages.value = config.stages.slice(1).filter(stage => !identity.user.operationStages?.includes(stage))
    } catch(e) { error.value = e.message }
    finally { loading.value = false }
  }
  form.asset = items.value.find(match)?.[1] || ''
}
watch(() => form.kind, chooseType, { immediate:true })
watch(() => form.asset, () => {
  form.fields = []
  form.limit = false
  form.field = fields.value[0]?.[0] || ''
  form.values = ''
})
function toList() {
  ui.requestBox = 'mine'
  go('review')
}
async function submit() {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try {
    await sendRequest(requestInput(form))
    toList()
  } catch (e) { error.value = e.message }
  finally { busy.value = false }
}
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="权限申请"><button class="minor" @click="toList">我的申请</button></PageHeader>
    <form class="panel space-y-5" @submit.prevent="submit">
      <fieldset :disabled="busy || loading" class="space-y-5 min-w-0">
        <div class="flex items-center gap-3 flex-wrap">
          <button v-for="option in choices" type="button" class="chip-btn" :class="{'is-on':form.kind===option}"
            :key="option" :aria-pressed="form.kind===option" @click="form.kind=option">{{ kinds[option] }}</button>
          <span class="text-slate-500 ml-auto">申请人 · {{ identity.user.name }}（{{ identity.user.id }}）</span>
        </div>
        <p v-if="loading" role="status">正在读取环境…</p>
        <template v-else-if="items.length">
          <div class="flex flex-wrap gap-4">
            <label class="grow">申请对象
              <select v-choice v-model="form.asset" :key="form.kind" aria-label="申请对象" class="control w-full">
                <option value="" disabled>请选择{{ isOps ? '环境' : form.kind==='model' ? '模型' : '标签' }}</option>
                <option v-for="[name,code] of items" :value="code" :key="code">{{ name }} · {{ code }}</option>
              </select>
            </label>
            <label>有效期
              <select v-choice v-model.number="form.days" class="control min-w-32" aria-label="有效期">
                <option v-for="days in periods" :key="days" :value="days">{{ days }} 天</option>
              </select>
            </label>
          </div>
          <template v-if="form.asset && form.kind==='model'">
            <div>
              <label class="inline-flex items-center gap-2 font-semibold">
                <input type="checkbox" :checked="all" :indeterminate="!all && form.fields.length>0"
                  @change="form.fields=all ? [] : fields.map(([field])=>field)" />全部字段
                <small class="text-slate-500">已选 {{ form.fields.length }} / {{ fields.length }}</small>
              </label>
              <div class="fields mt-3">
                <label v-for="[field,name] in fields" :key="field" class="flex items-center gap-2 border rounded-lg p-3">
                  <input type="checkbox" v-model="form.fields" :value="field" /><span>{{ name }} <code>{{ field }}</code></span>
                </label>
              </div>
            </div>
            <div>
              <label class="inline-flex items-center gap-2 font-semibold"><input type="checkbox" v-model="form.limit" />限定行范围</label>
              <span class="ml-3 text-slate-500">{{ form.limit ? '按指定值精确匹配' : '将申请全部行' }}</span>
              <div v-if="form.limit" class="flex gap-4 flex-wrap mt-3">
                <select v-choice v-model="form.field" aria-label="过滤字段" class="control">
                  <option v-for="[field,name] of fields" :key="field" :value="field">{{ name }} · {{ field }}</option>
                </select>
                <textarea class="field grow" v-model="form.values" placeholder="每行填写一个允许值，最多 100 个" rows="3" aria-label="允许值" />
              </div>
            </div>
          </template>
          <p v-else-if="form.kind!=='model'" class="text-slate-500">{{ requestScope(form) }}</p>
          <label class="block">使用用途
            <textarea class="field w-full" aria-label="使用用途" v-model="form.reason" placeholder="请说明使用场景和需要的范围" rows="3" maxlength="500" />
          </label>
        </template>
        <EmptyState v-else-if="!error" :text="isOps ? '没有可申请的受控环境' : '已有全部' + (form.kind==='tag'?'标签':'模型') + '权限'"
          hint="如需调整已有范围，请联系平台管理员。" />
      </fieldset>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }} <button v-if="isOps && !items.length" type="button" class="op" @click="chooseType">重试</button></p>
      <footer class="flex flex-wrap items-center gap-3 border-t pt-4">
        <span class="text-slate-500 mr-auto">由{{ isOps ? '运维或超级管理员' : '管理员或超级管理员' }}审批，通过后生效，到期自动回收。</span>
        <button class="minor" type="button" :disabled="busy" @click="toList">取消</button>
        <button class="primary" type="submit" :disabled="busy || loading || !form.asset">{{ busy ? '提交中…' : '提交申请' }}</button>
      </footer>
    </form>
  </main>
</template>
<style scoped>
.fields { display:grid; gap:.7rem; grid-template-columns: repeat(auto-fill,minmax(min(100%,15rem),1fr)); }
.fields label:has(:checked) { background:#eef2ff; border-color:#c7d2fe; }
.fields code { display:block; font-size:.9em; color:#64748b; }
textarea.field { height:auto; resize:vertical; }
label > :is(select,textarea) { display:block; margin-top:.45rem; }
</style>
