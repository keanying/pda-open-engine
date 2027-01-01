<!--
[INPUT]: 已授权范围、申请来源、ModelRequestFields、模型字段与标签目录、全局当前环境。
[OUTPUT]: 区分空目录与已获权。只为本人申请指定字段和行、标签或受控环境的临时运维权限。
[POS]: PDS 统一受理跨模块申请。服务端裁定申请范围、期限与审批人。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { can, canModel, canTag, canModule, identity } from '../../store/identity.js'
import { site, stageName } from '../../store/environment.js'
import { ui, go } from '../../store/workspace.js'
import { sendRequest } from '../../api/pds.js'
import { tables, labels, fieldsOf } from '../../modules/pds/access.js'
import ModelRequestFields from '../../modules/pds/ModelRequestFields.vue'
import { requestInput, kinds, requestScope, dataPeriods } from '../../modules/pds/requests.js'

const target = ui.accessIntent
ui.accessIntent = null
const match = ([name, code]) => target ? target.asset === code : name === ui.asset || code === ui.asset
const ops = can('requestOps') && !can('operate') && canModule('PDG')
const dataAccess = ['PDA','PDT','PDQ'].some(m => canModule(m))
const choices = [...(dataAccess ? ['model','tag'] : []), ...(ops ? ['ops'] : [])]
const initial = choices.includes(target?.kind) ? target.kind : dataAccess && labels.some(match) ? 'tag' : choices[0]
const form = reactive({ kind:initial, asset:'', days:7, reason:'', fields:[], limit:false, field:'', values:'' })
const busy = ref(false), error = ref('')
const items = computed(() => {
  if (form.kind === 'model') return tables.filter(([,code]) => !canModel(code))
  if (form.kind === 'tag') return labels.filter(([,code]) => !canTag(code))
  if (site.stage === site.editor || identity.user.operationStages?.includes(site.stage)) return []
  return [[stageName[site.stage] + '环境', site.stage]]
})
const fields = computed(() => fieldsOf(form.asset))
const isOps = computed(() => form.kind === 'ops')
const resource = computed(() => form.kind === 'tag' ? '标签' : '模型')
const hasCatalog = computed(() => (form.kind === 'tag' ? labels : tables).length > 0)
const periods = computed(() => isOps.value ? [1,7] : dataPeriods)
function chooseType() {
  error.value = ''
  form.asset = ''
  form.days = periods.value[0]
  form.asset = (isOps.value ? items.value[0] : items.value.find(match))?.[1] || ''
}
watch(() => form.kind, chooseType, { immediate:true })
watch(() => form.asset, () => {
  form.fields = []
  form.limit = false
  form.field = fields.value[0]?.[0] || ''
  form.values = ''
}, { immediate:true })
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
      <fieldset :disabled="busy" class="space-y-5 min-w-0">
        <div class="flex items-center gap-3 flex-wrap">
          <button v-for="option in choices" type="button" class="chip-btn" :class="{'is-on':form.kind===option}"
            :key="option" :aria-pressed="form.kind===option" @click="form.kind=option">{{ kinds[option] }}</button>
          <span class="text-slate-500 ml-auto">{{ stageName[site.stage] }}环境 · 申请人 · {{ identity.user.name }}（{{ identity.user.id }}）</span>
        </div>
        <template v-if="items.length">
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
          <ModelRequestFields v-if="form.asset && form.kind==='model'" :form="form" :fields="fields"/>
          <p v-else-if="form.kind!=='model'" class="text-slate-500">{{ requestScope(form) }}</p>
          <label class="block">使用用途
            <textarea class="field w-full" aria-label="使用用途" v-model="form.reason" placeholder="请说明使用场景和需要的范围" rows="3" maxlength="500" />
          </label>
        </template>
        <EmptyState v-else-if="!error" :text="isOps ? '没有可申请的受控环境' : hasCatalog ? '已有全部' + resource + '权限' : '当前环境暂无可申请的' + resource"
          :hint="isOps ? '请从顶栏切换到需要临时运维权限的受控环境。' : hasCatalog ? '如需调整已有范围，请联系平台管理员。' : '请联系平台管理员配置当前环境的授权目录。'" />
      </fieldset>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      <footer class="flex flex-wrap items-center gap-3 border-t pt-4">
        <span class="text-slate-500 mr-auto">由{{ isOps ? '运维或超级管理员' : '管理员或超级管理员' }}审批，通过后生效，到期自动回收。</span>
        <button class="minor" type="button" :disabled="busy" @click="toList">取消</button>
        <button class="primary" type="submit" :disabled="busy || !form.asset">{{ busy ? '提交中…' : '提交申请' }}</button>
      </footer>
    </form>
  </main>
</template>
<style scoped>
textarea.field { height:auto; resize:vertical; }
label > :is(select,textarea) { display:block; margin-top:.45rem; }
</style>
