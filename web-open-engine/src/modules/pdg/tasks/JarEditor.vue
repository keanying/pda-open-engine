<!--
[INPUT]: 任务只读状态、Spark 或 Flink 任务，api/pdg 的分环境上传下载接口。
[OUTPUT]: 配置程序包、主类和启动参数，显示校验结果。
[POS]: 下载仅使用当前环境的任务引用。失锁或离开当前任务后不写回过期上传。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, onBeforeUnmount } from 'vue'
import { modify, project, notify, describe, download } from '../workspace/session'
import { downloadJar, uploadJar } from '../../../api/pdg'
import { modeLabel, taskLabel, validateJar } from './tasks'
const props = defineProps({ task: { type: Object, required: true }, readonly: Boolean })
const jar = computed(() => props.task.jar || {})
const error = computed(() => validateJar(jar.value))
const input = ref(),
  busy = ref(false)
let disposed = false
onBeforeUnmount(() => {
  disposed = true
})
function field(key, value) {
  if (props.readonly) return
  modify(
    'tasks',
    props.task.id,
    (t) => {
      t.jar = { ...t.jar, [key]: value }
      if (key === 'uri') delete t.jar.upload
    },
    'jar:' + key
  )
}
async function saveFile() {
  if (busy.value) return
  const file = jar.value.upload
  busy.value = true
  try {
    const blob = await downloadJar(project.value.id, file.id)
    if (!disposed) download(file.name, blob, 'application/java-archive')
  } catch (e) {
    if (!disposed) notify(e.status === 404 ? '当前环境未找到此程序包' : describe(e), true)
  } finally {
    busy.value = false
  }
}
async function upload() {
  if (props.readonly) return
  const file = input.value.files[0]
  if (!file) return
  input.value.value = ''
  const id = project.value.id
  busy.value = true
  try {
    const result = await uploadJar(id, file)
    if (disposed || props.readonly || project.value?.id !== id) return
    modify('tasks', props.task.id, (t) => {
      t.jar = { ...t.jar, upload: result, uri: 'project://' + id + '/' + result.id }
    })
    notify('程序包已上传，请提交任务配置')
  } catch (e) {
    if (!disposed) notify(describe(e), true)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <div class="overflow-auto flex-1">
    <fieldset :disabled="readonly" class="dg-fields min-w-0 max-w-4xl mt-5">
      <header class="dg-bar">
        <h2>{{ taskLabel(task) }}</h2>
        <span class="dg-chip gray">{{ modeLabel(task) }}</span
        ><span class="dg-chip" :class="error ? 'warn' : 'good'">{{ error || '配置完整' }}</span>
      </header>
      <label
        >程序包地址<input
          :value="jar.uri"
          @input="field('uri', $event.target.value)"
          placeholder="如 cos://bucket/jobs/demo.jar"
          :disabled="busy"
      /></label>
      <div class="dg-bar">
        <input ref="input" type="file" accept=".jar" hidden @change="upload" />
        <button class="minor" :disabled="busy" @click="input.click()">
          <i class="fa-solid fa-cloud-arrow-up"></i>{{ busy ? '上传中…' : '上传 JAR' }}
        </button>
        <span v-if="!jar.upload" class="hint">单个 JAR 不超过 50 MB，也可以填写已有地址。</span>
      </div>
      <label
        >入口类<input
          :value="jar.mainClass"
          @input="field('mainClass', $event.target.value)"
          placeholder="com.example.Main"
      /></label>
      <label
        >启动参数<textarea
          :value="jar.args"
          rows="5"
          @input="field('args', $event.target.value)"
          placeholder="如 --date ${bizdate}"
        ></textarea>
      </label>
      <p class="hint">模拟运行只检查程序包地址和入口类，不加载或执行程序包。</p>
    </fieldset>
    <button v-if="jar.upload" type="button" class="dg-link mt-3" :disabled="busy" @click="saveFile">
      <i class="fa-solid fa-download"></i>
      下载 {{ jar.upload.name }} · {{ (jar.upload.size / 1024).toFixed(1) }} KB
    </button>
  </div>
</template>
