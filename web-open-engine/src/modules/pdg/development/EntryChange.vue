<!--
[INPUT]: 公共 FormDialog 提供弹窗。开发或查询目录、操作类型和待处理条目。design 校验重名和移动目标。v-choice 选择目标目录。
[OUTPUT]: 重命名只接收新名称，移动只接收目标目录。提交时返回更新后的条目。
[POS]: Studio 与 QueryNav 共用单项操作弹窗。调用方负责各自的草稿和撤销记录。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, onMounted } from 'vue'
import Modal from '../../../components/base/FormDialog.vue'
import { changeEntry, moveTargets, folderOptions } from './design'
const props = defineProps({
  files: { type: Object, required: true },
  spec: { type: Object, required: true },
  query: Boolean
})
const emit = defineEmits(['save', 'close'])
const { kind, item, list } = props.spec
const renaming = kind === 'rename'
const action = renaming ? '重命名' : '移动'
const type = { folders: '文件夹', flows: '工作流', tasks: props.query ? '查询' : '任务' }[list]
const input = ref()
const value = ref(renaming ? item.name : '')
const error = ref('')
const targets = computed(() => moveTargets(props.files.folders, list, item))
const noDestination = computed(() => !renaming && !targets.value.length)
const location = computed(
  () => folderOptions(props.files.folders).find((f) => f.id === (item.parentId || item.folderId))?.label
)
onMounted(() => input.value?.select())
function submit() {
  if (noDestination.value) return emit('close')
  try {
    const next = changeEntry(props.files, props.spec, value.value)
    emit('save', next)
  } catch (e) {
    error.value = e.message
  }
}
</script>
<template>
  <Modal
    :title="action + type"
    :ok="noDestination ? '关闭' : action"
    :dismiss="noDestination"
    :error="error"
    @close="emit('close')"
    @submit="submit"
  >
    <label v-if="renaming"
      >新名称
      <input
        ref="input"
        v-model="value"
        aria-label="新名称"
        placeholder="输入新名称"
        @input="error = ''"
        maxlength="100"
        autofocus
        required
      />
    </label>
    <template v-else>
      <div class="break-words">
        <strong>{{ item.name }}</strong>
        <p class="hint mt-1">当前位置 · {{ location }}</p>
      </div>
      <label v-if="!noDestination"
        >目标目录
        <select v-choice v-model="value" aria-label="目标目录" autofocus required @change="error = ''">
          <option disabled value="">选择目标目录</option>
          <option v-for="f in targets" :key="f.id" :value="f.id">{{ f.label }}</option>
        </select>
      </label>
      <p v-else class="hint">暂无可选目录，请先新建目标文件夹。</p>
    </template>
  </Modal>
</template>
