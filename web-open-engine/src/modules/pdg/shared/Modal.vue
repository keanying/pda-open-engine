<!--
[INPUT]: 标题、确认文案、忙碌或禁用状态、表单插槽和上线单宽度。
[OUTPUT]: 通过原生 dialog 限制焦点。提交和取消由调用方处理。
[POS]: 复用 PDA 的半透明遮罩和居中表单样式。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, ref, onBeforeUnmount } from 'vue'
defineProps({
  title: String,
  ok: { type: String, default: '保存' },
  dismiss: Boolean,
  danger: Boolean,
  wide: Boolean,
  large: Boolean,
  disabled: Boolean,
  busy: Boolean,
  error: String
})
defineEmits(['close', 'submit'])
const dialog = ref()
onMounted(() => dialog.value.showModal())
onBeforeUnmount(() => dialog.value?.close())
</script>
<template>
  <dialog
    ref="dialog"
    :aria-label="title"
    class="semi-modal dg-modal"
    :class="{ wide, large }"
    @cancel.prevent="!busy && $emit('close')"
  >
    <form @submit.prevent="$emit('submit')">
      <header class="semi-modal-h">
        <h2 class="flex-1">{{ title }}</h2>
        <button type="button" class="op-icon" aria-label="关闭" :disabled="busy" @click="$emit('close')">
          <i class="fa-solid fa-xmark"></i>
        </button>
      </header>
      <div class="semi-modal-b dg-fields">
        <slot />
        <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      </div>
      <footer class="semi-modal-f">
        <slot name="footer" /><button
          v-if="!dismiss"
          type="button"
          class="minor"
          :disabled="busy"
          @click="$emit('close')"
        >
          取消</button
        ><button type="submit" class="primary" :class="{ danger }" :disabled="busy || disabled">
          {{ busy ? '处理中…' : ok }}
        </button>
      </footer>
    </form>
  </dialog>
</template>
