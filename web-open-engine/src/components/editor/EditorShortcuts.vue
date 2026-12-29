<!--
[INPUT]: 代码编辑器共享按键及查询补全开关。
[OUTPUT]: 从编辑器状态栏打开居中的快捷键说明，关闭后返回原控件。
[POS]: 数据开发、数据查询和即席查询共用一份按键说明。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
const props = defineProps({ query: Boolean })
const dialog = ref()
const shortcuts = [
  ['按列框选', 'Shift + Alt + 左键拖动'],
  ['按列框选', '中键拖动 或 Shift + 右键拖动'],
  ['向上或向下添加光标', 'Shift + Alt + ↑ / ↓ 或 Ctrl + Alt + ↑ / ↓'],
  ['在指定位置添加光标', 'Ctrl + 左键单击'],
  ['选中当前词，再选下一处', 'Ctrl + D'],
  ['选中全部匹配项', 'Alt + F3'],
  ['多行选区拆为逐行选区', 'Ctrl + Shift + L'],
  ['退出多选', 'Esc'],
  ['查找与替换', 'Ctrl + F'],
  ['格式化', 'Shift + Alt + F'],
  ['切换文件头填写项', 'Tab / Shift + Tab'],
  ['保存', 'Ctrl + S'],
  ['运行', 'Ctrl + Enter']
]
if (props.query) shortcuts.push(['SQL 补全', 'Ctrl + Space'])
</script>
<template>
  <button
    class="ml-auto text-brand-600 hover:underline whitespace-nowrap"
    type="button"
    aria-label="编辑快捷键"
    @click.stop="dialog.showModal()"
  >
    <i aria-hidden="true" class="fa-regular fa-keyboard"></i> 快捷键
  </button>
  <Teleport to="body">
    <dialog ref="dialog" class="semi-modal w-[32rem] text-sm" aria-label="编辑快捷键" @click.stop>
      <form @submit.prevent="dialog.close()">
        <header class="semi-modal-h">
          <h2 class="flex-1">编辑快捷键</h2>
          <button type="button" class="op-icon" aria-label="关闭" @click="dialog.close()">
            <i class="fa-solid fa-xmark"></i>
          </button>
        </header>
        <div class="semi-modal-b">
          <div
            class="flex items-center justify-between gap-4 py-1.5"
            v-for="[action, key] in shortcuts"
            :key="key"
          >
            <span>{{ action }}</span
            ><kbd class="rounded bg-slate-100 px-2 py-1 text-xs">{{ key }}</kbd>
          </div>
        </div>
        <footer class="semi-modal-f"><button type="submit" class="primary">知道了</button></footer>
      </form>
    </dialog>
  </Teleport>
</template>
