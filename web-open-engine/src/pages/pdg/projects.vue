<!--
[INPUT]: PDG 项目接口、当前登录账号和页签会话。
[OUTPUT]: 搜索、分页、新建、编辑、删除和进入开发项目。
[POS]: 数据开发首页。项目仓库与浏览器开发草稿分开保存。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { mock } from '../../mock/mock'
import { projects, saveProject, deleteProject } from './studio/client'
import { enter, notify, project, forget, selectedId, describe, renamed } from './studio/session'
import Modal from './studio/Modal.vue'
import Notice from './studio/Notice.vue'
const rows = ref([]),
  pending = ref(true),
  error = ref(''),
  keyword = ref(''),
  page = ref(1),
  size = ref(10)
const mode = ref(''),
  form = ref({}),
  busy = ref(false),
  formError = ref('')
const current = ref(selectedId())
const filtered = computed(() =>
  rows.value.filter((r) =>
    [r.name, r.description, r.owner].join(' ').toLowerCase().includes(keyword.value.toLowerCase().trim())
  )
)
const visible = computed(() => filtered.value.slice((page.value - 1) * size.value, page.value * size.value))
watch([keyword, size], () => (page.value = 1))
async function refresh() {
  pending.value = true
  error.value = ''
  try {
    rows.value = await projects()
    page.value = Math.max(1, Math.min(page.value, Math.ceil(filtered.value.length / size.value)))
  } catch (e) {
    error.value = describe(e)
  } finally {
    pending.value = false
  }
}
onMounted(refresh)
function open(action, row) {
  form.value = row ? { ...row } : { name: '', description: '', owner: mock.currentUser.name }
  mode.value = action
  formError.value = ''
}
async function submit() {
  if (busy.value) return
  busy.value = true
  formError.value = ''
  try {
    const r = form.value
    if (mode.value === '删除') {
      await deleteProject(r)
      await forget(r.id)
      current.value = selectedId()
      notify('项目已删除')
    } else {
      if (!r.name.trim()) throw Error('请输入项目名称')
      const saved = await saveProject(r)
      if (r.id) await renamed(saved, r.revision)
      keyword.value = ''
      notify(r.id ? '项目已更新' : '项目已创建')
      if (!r.id) {
        mode.value = ''
        await enter(saved.id)
        return
      }
    }
    mode.value = ''
    await refresh()
  } catch (e) {
    formError.value = describe(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <main id="main" class="pdg px-4 sm:px-6 space-y-3">
    <Notice />
    <PageHeader
      title="开发项目"
      desc="在项目内维护开发任务、工作流、查询和周期调度。任务运行使用本地模拟，不会执行脚本。"
    >
      <button class="primary" @click="open('新建')"><i class="fa-solid fa-plus"></i>新建项目</button>
    </PageHeader>
    <section class="panel dg-list flex-1">
      <div class="dg-bar">
        <h2>
          项目列表 <small>{{ filtered.length }}</small>
        </h2>
        <label class="dg-search ml-auto"
          ><i class="fa-solid fa-magnifying-glass"></i
          ><input v-model="keyword" type="search" aria-label="搜索项目" placeholder="搜索项目名称、描述或负责人"
        /></label>
        <button class="op-icon" aria-label="刷新项目" v-tip="'刷新项目'" @click="refresh">
          <i class="fa-solid fa-rotate-right"></i>
        </button>
      </div>
      <div v-if="error" class="m-auto text-center">
        <p role="alert" class="text-rose-600 mb-3">{{ error }}</p>
        <button class="minor" @click="refresh">重试</button>
      </div>
      <p v-else-if="pending" class="m-auto" role="status">正在读取项目…</p>
      <EmptyState
        v-else-if="!filtered.length"
        :text="keyword ? '未找到匹配项目' : '暂无项目'"
        hint="新建项目后可添加工作流与任务"
      />
      <div v-else class="dg-table-wrap">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>项目名称</th>
              <th>工作流</th>
              <th>开发任务</th>
              <th>负责人</th>
              <th>更新时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in visible" :key="row.id">
              <td>
                <div class="flex items-center gap-3">
                  <span class="dg-project-icon"><i class="fa-solid fa-layer-group"></i></span>
                  <div class="min-w-0">
                    <button class="font-semibold hover:text-brand-600" @click="enter(row.id)">{{ row.name }}</button>
                    <span class="dg-chip ml-2" v-if="current === row.id">当前项目</span>
                    <p class="dg-desc">{{ row.description || '暂无描述' }}</p>
                  </div>
                </div>
              </td>
              <td>{{ row.flowCount }}</td>
              <td>{{ row.taskCount }}</td>
              <td><UserCell :name="row.owner" /></td>
              <td>{{ row.updatedAt.replace('T', ' ').slice(0, 16) }}</td>
              <td>
                <div class="dg-actions">
                  <button class="dg-link" @click="enter(row.id)">进入项目</button>
                  <button class="dg-link" @click="enter(row.id, 'operations')">数据运维</button>
                  <button class="op-icon" aria-label="编辑项目" v-tip="'编辑项目'" @click="open('编辑', row)">
                    <i class="fa-solid fa-pen"></i>
                  </button>
                  <button class="op-icon" aria-label="删除项目" v-tip="'删除项目'" @click="open('删除', row)">
                    <i class="fa-regular fa-trash-can"></i>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="filtered.length" />
    </section>
    <Modal
      v-if="mode"
      :title="mode + '项目'"
      :ok="mode === '新建' ? '创建并进入' : mode === '删除' ? '删除项目' : '保存'"
      :danger="mode === '删除'"
      :error="formError"
      :busy="busy"
      @submit="submit"
      @close="mode = ''"
    >
      <p v-if="mode === '删除'">
        删除「{{ form.name }}」将移除项目下的 {{ form.taskCount }} 个任务、{{
          form.flowCount
        }}
        条工作流和调度记录。此操作无法撤销。
      </p>
      <template v-else>
        <label
          >项目名称<input required v-model.trim="form.name" autofocus maxlength="64" placeholder="如 交易数仓"
        /></label>
        <label>负责人<input required v-model.trim="form.owner" maxlength="40" /></label>
        <label
          >项目描述<textarea
            v-model="form.description"
            maxlength="500"
            rows="4"
            placeholder="项目用途或数据范围"
          ></textarea>
        </label>
      </template>
    </Modal>
  </main>
</template>
