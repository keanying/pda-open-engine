<!--
[INPUT]: v-model 选中值、字符串列表、占位文字和头像开关。
[OUTPUT]: 在搜索下拉框选择或清除一个值，支持人员头像。
[POS]: v-choice 共用表单下拉菜单。人员入口在收起时也展示头像。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({
  modelValue: String,
  options: Array,
  placeholder: { type: String, default: '请选择' },
  people: Boolean
})
defineEmits(['update:modelValue'])
</script>

<template>
  <div class="relative">
    <select
      v-choice
      data-searchable
      :data-people="people ? '' : null"
      class="field !mt-0"
      :class="{ 'text-slate-400': !modelValue, 'text-transparent': people && modelValue }"
      :aria-label="placeholder"
      :value="modelValue || ''"
      @change="$emit('update:modelValue', $event.target.value)"
    >
      <option value="" hidden>{{ placeholder }}</option>
      <option v-for="o in options" :key="o" :value="o">{{ o }}</option>
    </select>
    <span
      v-if="people && modelValue"
      class="pointer-events-none absolute inset-y-0 left-3 right-7 flex items-center overflow-hidden"
    >
      <UserCell :name="modelValue" />
    </span>
    <button
      v-if="modelValue"
      type="button"
      class="absolute inset-y-0 right-0 w-7 text-slate-400 hover:text-slate-600"
      aria-label="清除"
      @click.stop="$emit('update:modelValue', '')"
    >
      <i class="fa-solid fa-circle-xmark" aria-hidden="true"></i>
    </button>
  </div>
</template>

<style scoped>
select[data-choice]:has(option:checked:not([hidden])) {
  background-image: none !important;
}
</style>
