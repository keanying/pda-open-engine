<!--
[INPUT]: PDS 权限页或 SQL 缺权弹窗传入申请草稿、可申请字段和补列标记。
[OUTPUT]: 多列时允许全选。首次申请模型时可限定行，追加字段时保留原有行限制。
[POS]: 复用模型申请范围控件。父组件使用 requestInput 校验并提交。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
const props = defineProps({ form:Object, fields:Array, fieldOnly:Boolean })
const all = computed(() => props.fields.length > 0 && props.form.fields.length === props.fields.length)
</script>

<template>
  <div>
    <label v-if="fields.length>1" class="inline-flex items-center gap-2 font-semibold">
      <input type="checkbox" :checked="all" :indeterminate="!all && form.fields.length>0"
        @change="form.fields=all ? [] : fields.map(([field])=>field)" />{{ fieldOnly ? '全选未授权字段' : '全部字段' }}
      <small class="text-slate-500">已选 {{ form.fields.length }} / {{ fields.length }}</small>
    </label>
    <div class="fields mt-2">
      <label v-for="[field,name] in fields" :key="field" class="flex items-center gap-2 border rounded-lg p-2.5">
        <input type="checkbox" v-model="form.fields" :value="field" :aria-label="field"/>
        <span>{{ name || field }}<code v-if="name && name!==field">{{ field }}</code></span>
      </label>
    </div>
  </div>
  <p v-if="fieldOnly" class="text-slate-500">仅申请新增字段，保持原行范围。</p>
  <div v-else>
    <label class="inline-flex items-center gap-2 font-semibold"><input type="checkbox" v-model="form.limit" />限定行范围</label>
    <span class="ml-3 text-slate-500">{{ form.limit ? '按指定值精确匹配' : '将申请全部行' }}</span>
    <div v-if="form.limit" class="flex gap-3 flex-wrap mt-2">
      <select v-choice v-model="form.field" aria-label="过滤字段" class="control">
        <option v-for="[field,name] of fields" :key="field" :value="field">{{ name && name!==field ? name+' · ' : '' }}{{ field }}</option>
      </select>
      <textarea class="field grow" v-model="form.values" placeholder="每行填写一个允许值，最多 100 个" rows="3" aria-label="允许值" />
    </div>
  </div>
</template>

<style scoped>
.fields{display:grid;gap:.5rem;grid-template-columns:repeat(auto-fit,minmax(min(100%,13rem),1fr));max-height:30dvh;overflow:auto;overscroll-behavior:contain}
.fields label{cursor:pointer;min-width:0;overflow-wrap:anywhere}
.fields label:has(:checked){background:#eef2ff;border-color:#c7d2fe}
.fields code{display:block;font-size:.9em;color:#64748b}
textarea.field{height:auto;resize:vertical}
</style>
