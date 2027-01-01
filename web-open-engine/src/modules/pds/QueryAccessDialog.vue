<!--
[INPUT]: PDQ 本次 SQL 执行的缺权对象与目录列。ModelRequestFields 选择字段和行范围。
[OUTPUT]: 调用 PDS 本人申请接口。失败保留输入，成功回传已提交状态，不修改现有权限。
[POS]: 即席查询页内弹窗。与权限申请页共用期限、校验和提交协议，不传 SQL、结果或文件名。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { sendRequest } from '../../api/pds.js'
import { site, stageName } from '../../store/environment.js'
import { assetName, dataPeriods, requestInput } from './requests.js'
import ModelRequestFields from './ModelRequestFields.vue'

const props = defineProps({ target:{type:Object,required:true} })
const emit = defineEmits(['close'])
const modal = ref(), busy = ref(false), error = ref('')
const form = reactive({
  kind:'model', asset:props.target.asset, days:dataPeriods[0], reason:'',
  fields:[...props.target.selected], limit:false, field:props.target.columns[0][0], values:''
})
const name = assetName(form)
onMounted(() => modal.value.showModal())

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await sendRequest(requestInput(form))
    modal.value?.close('sent')
  } catch (e) { error.value = e.message }
  finally { busy.value = false }
}
</script>

<template>
  <dialog ref="modal" class="semi-modal" aria-labelledby="query-grant-title" @click.stop
    @cancel="busy && $event.preventDefault()" @close="emit('close',$event.target.returnValue==='sent')">
    <form @submit.prevent="submit">
      <header class="semi-modal-h">
        <h2 id="query-grant-title">申请数据权限</h2>
        <span class="text-xs text-slate-500">{{ stageName[site.stage] }}环境</span>
        <button class="op-icon ml-auto" type="button" aria-label="关闭" :disabled="busy" @click="modal.close()">
          <i aria-hidden="true" class="fa-solid fa-xmark"></i>
        </button>
      </header>
      <fieldset class="semi-modal-b space-y-4 min-w-0" :disabled="busy">
        <div class="flex items-center flex-wrap gap-3">
          <div class="flex-1 min-w-0">
            <p class="text-xs text-slate-500 mb-1">{{ target.fieldOnly ? '缺少字段权限' : '缺少模型权限' }}</p>
            <strong>{{ name }}</strong> <code v-if="name!==form.asset" class="text-slate-500 text-xs">{{ form.asset }}</code>
          </div>
          <label class="flex gap-2 items-center">有效期
            <select v-choice v-model.number="form.days" aria-label="有效期" class="control">
              <option v-for="n in dataPeriods" :key="n" :value="n">{{ n }} 天</option>
            </select>
          </label>
        </div>
        <ModelRequestFields :form="form" :fields="target.columns" :field-only="target.fieldOnly"/>
        <label class="block">使用用途
          <textarea autofocus v-model="form.reason" class="field w-full mt-2" rows="3" maxlength="500"
            aria-label="使用用途" placeholder="请说明需要这些数据的原因" />
        </label>
      </fieldset>
      <footer class="semi-modal-f">
        <p v-if="error" role="alert" class="text-rose-600 mr-auto">{{ error }}</p>
        <button type="button" class="minor" :disabled="busy" @click="modal.close()">取消</button>
        <button class="primary" type="submit" :disabled="busy">{{ busy ? '提交中…' : '提交申请' }}</button>
      </footer>
    </form>
  </dialog>
</template>

<style scoped>
dialog{width:560px}
textarea.field{height:auto;resize:vertical}
</style>
