<!--
[INPUT]: 登录方式、管理员可分配的角色、账号与姓名。平台登录需要初始密码。
[OUTPUT]: 按角色说明初始数据范围。建号成功返回账号。失败保留表单并提示错误。
[POS]: PDS 组织管理的建号弹窗。新增账号默认普通。选择角色后展示模块范围。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
import { identity, roleLabels, profiles } from '../../store/identity.js'
import { assignable, permissions } from './governance.js'
import { createAccount } from '../../api/pds.js'
import FormDialog from '../../components/base/FormDialog.vue'

const emit = defineEmits(['close', 'created'])
const role = ref('ordinary'), options = assignable()
const id = ref(''), name = ref(''), password = ref(''), error = ref(''), busy = ref(false)
async function submit() {
  if (busy.value) return
  error.value = ''
  if (!/^[a-zA-Z0-9._@-]{1,96}$/.test(id.value) || ['.', '..'].includes(id.value)) {
    error.value = '账号只支持英文、数字和 . _ @ -'
    return
  }
  const form = { id: id.value, name: name.value, role: role.value }
  if (identity.mode === 'platform') form.password = password.value
  busy.value = true
  try {
    const account = await createAccount(form)
    password.value = ''
    emit('created', account)
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <FormDialog title="新增账号" ok="创建账号" :error="error" :busy="busy" :disabled="!id || !name"
    @submit="submit" @close="emit('close')">
    <label>账号<input v-model.trim="id" autofocus required autocomplete="off" maxlength="96" placeholder="英文、数字或 . _ @ -" /></label>
    <label>姓名<input v-model.trim="name" required autocomplete="off" maxlength="64" placeholder="请输入姓名" /></label>
    <label>平台角色
      <select v-choice v-model="role" aria-label="平台角色" :disabled="busy">
        <option v-for="key of options" :key="key" :value="key">{{ roleLabels[key] }}</option>
      </select>
    </label>
    <label v-if="identity.mode === 'platform'">初始密码
      <input v-model="password" required type="password" autocomplete="new-password" minlength="8" placeholder="至少 8 个字符，最多 72 个字节" />
    </label>
    <span v-else class="hint">{{ identity.mode === 'gateway' ? '账号须与企业网关提供的用户标识一致。' : '本机演示账号可直接在登录页选择，无需密码。' }}</span>
    <div class="bg-brand-50 text-brand-700 p-3 rounded-lg leading-6">
      <b>{{ roleLabels[role] }}</b> · {{ permissions[role].scope }}
      <p>{{ permissions[role].rights }}</p>
      <small v-if="profiles[role].fullData">超级管理员在所有环境拥有全部功能和数据权限，导出仍需审批。</small>
      <small v-else>账号和角色全局通用。新账号没有业务数据权限，请在各环境分别授权。</small>
    </div>
  </FormDialog>
</template>
