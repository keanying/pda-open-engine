<!--
[INPUT]: 授权版本分页接口、角色与功能名称。
[OUTPUT]: 搜索操作者或被授权账号，展开查看该版本的权限和变化项。
[POS]: PDS 访问审计的授权页。只展示行范围数量。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { loadAccessAudit } from '../../api/pds.js'
import { roleLabels, featureLabels } from '../../store/identity.js'
import { timeOf } from './tickets.js'

const filter = reactive({ actor:'', account:'' })
const rows = ref([]), page = ref(1), next = ref(false), busy = ref(false), error = ref('')
const reset = () => {
  filter.actor = filter.account = ''
  load()
}
let applied = {}
async function load(index=1) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  if (filter.actor !== applied.actor || filter.account !== applied.account) index = 1
  try {
    const result = await loadAccessAudit({ ...filter, page:index })
    rows.value = result.entries
    page.value = index
    next.value = result.next
    applied = { ...filter }
  } catch(e) {
    rows.value = []
    error.value = e.message
  } finally {
    busy.value = false
  }
}
onMounted(() => load())
</script>
<template>
  <section class="panel ledger" :aria-busy="busy">
    <form class="flex flex-wrap items-center gap-2 mb-3" @submit.prevent="load()">
      <h2 class="text-base font-semibold mr-auto">账号授权记录</h2>
      <label class="search-box" v-for="[key,title] of [['actor','操作账号'],['account','被授权账号']]" :key="key">
        <i class="fa-solid fa-magnifying-glass"></i>
        <input type="search" :aria-label="title" :placeholder="'输入完整' + title" maxlength="96" v-model="filter[key]" :disabled="busy"/>
      </label>
      <button class="minor" :disabled="busy" type="submit">查询</button>
      <button class="minor" :disabled="busy" type="button" @click="reset">重置</button>
    </form>
    <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
    <div class="overflow-x-auto">
      <table class="semi-table">
        <thead><tr><th>操作时间</th><th>操作账号</th><th>被授权账号</th><th>版本</th><th>角色</th><th>变更项</th><th>授权结果</th></tr></thead>
        <tbody>
          <tr v-for="item in rows" :key="item.account+'#'+item.revision">
            <td class="whitespace-nowrap">{{ timeOf(item.at) }}</td>
            <td><code>{{ item.actor }}</code></td>
            <td><code>{{ item.account }}</code></td>
            <td>v{{ item.revision }}</td>
            <td>{{ item.roles.map(r=>roleLabels[r] || r).join('、') }}</td>
            <td>{{ item.changes.join('、') || '范围未变' }}</td>
            <td>
              <details>
                <summary class="op cursor-pointer">查看范围</summary>
                <dl class="mt-2 text-left space-y-1">
                  <dt>模块</dt><dd>{{ item.modules?.join('、') || '仅工作台' }}</dd>
                  <dt>功能</dt><dd>{{ item.features?.map(f=>featureLabels[f] || f).join('、') || '无' }}</dd>
                  <dt>业务数据</dt><dd>{{ item.scope.join('，') || '未授权' }}</dd>
                </dl>
              </details>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="busy" role="status" class="p-4 text-center">正在读取授权记录…</p>
      <EmptyState v-else-if="!error && !rows.length" :text="filter.actor||filter.account?'没有匹配的授权记录':'暂无授权变更'"/>
    </div>
    <nav v-if="rows.length" class="pager" aria-label="授权记录分页">
      <span class="mr-auto">第 {{ page }} 页 · 本页 {{ rows.length }} 条</span>
      <button class="minor" :disabled="busy || page===1" @click="load(page-1)">上一页</button>
      <button class="minor" :disabled="busy || !next" @click="load(page+1)">下一页</button>
    </nav>
  </section>
</template>
<style scoped>
.semi-table td { max-width: 23rem; overflow-wrap: anywhere; white-space: normal; }
dt { color: #64748b; }
dl { min-width: 13rem; padding: .5rem; background: #f8fafc; border-radius: .5rem; }
</style>
