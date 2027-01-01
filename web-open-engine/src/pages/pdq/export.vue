<!--
[INPUT]: 即席查询传入已完成的查询编号、预览列和行数。申请人指定列序号和用途。
[OUTPUT]: 对当前快照发起导出审批。本人仅在审批通过且原授权仍有效时下载所选列。
[POS]: PDQ 导出入口复用 PDS 申请列表。浏览器不提交查询结果或任意 SQL。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
import { canExport } from '../../store/identity.js'
import { ui } from '../../store/workspace.js'
import { submitExport } from '../../api/pds.js'
import RequestTable from '../../modules/pds/RequestTable.vue'

const draft = ref(canExport() ? ui.exportDraft : null)
ui.exportDraft = null
const columns = ref(draft.value?.columns.map((_, i) => i) || [])
const reason = ref(''), format = ref('CSV'), busy = ref(false), error = ref(''), submitted = ref(false)
const list = ref()
async function submit() {
  if (busy.value || !draft.value) return
  error.value = ''
  busy.value = true
  try {
    await submitExport(draft.value.id, {columns:[...columns.value].sort((a,b)=>a-b),format:format.value,reason:reason.value.trim()})
    draft.value = null
    submitted.value = true
    await list.value?.refresh()
  } catch(e) { error.value = e.message }
  finally { busy.value = false }
}
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="导出记录" desc="从即席查询选择结果列。审批通过后仅本人可下载。自提交起最多保留 7 天，临时授权到期或授权变更时提前失效。">
      <a v-if="canExport()" class="minor" href="#/query">前往即席查询</a>
      <span v-else class="text-xs text-slate-500">申请导出请联系平台管理员开通导出权限</span>
    </PageHeader>
    <form v-if="draft" class="panel space-y-4" @submit.prevent="submit">
      <div class="flex items-center flex-wrap gap-3">
        <h2 class="font-semibold">新建导出申请</h2>
        <span class="text-slate-500">{{ draft.name }} · {{ draft.rows }} 行 · 已选 {{ columns.length }} / {{ draft.columns.length }} 列</span>
        <span v-if="draft.truncated" class="text-amber-700">仅导出预览范围</span>
        <select v-choice v-model="format" aria-label="文件格式" class="control ml-auto" :disabled="busy">
          <option value="CSV">CSV</option><option value="Excel">Excel XML</option>
        </select>
      </div>
      <fieldset class="flex flex-wrap gap-3" :disabled="busy">
        <legend class="mb-2">输出字段</legend>
        <label v-for="(field,i) in draft.columns" :key="i" class="inline-flex gap-2 p-2 rounded-lg bg-slate-50">
          <input type="checkbox" v-model="columns" :value="i"><code>{{ field }}</code>
        </label>
      </fieldset>
      <label class="block">导出用途
        <textarea class="field w-full mt-2 !h-auto" rows="3" required maxlength="500" v-model="reason" aria-label="导出用途" :disabled="busy" />
      </label>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      <footer class="flex flex-wrap gap-3 justify-end">
        <button type="button" class="minor" :disabled="busy" @click="draft=null">取消</button>
        <button type="submit" class="primary" :disabled="busy || !columns.length || !reason.trim()">{{ busy ? '提交中…' : '提交审批' }}</button>
      </footer>
    </form>
    <p v-if="submitted" class="text-emerald-700" role="status">导出申请已提交，可在下方查看审批进度。</p>
    <RequestTable ref="list" box="mine" kind="export" />
  </main>
</template>
