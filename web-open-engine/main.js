/**
 * [INPUT]: Vue 和 App.vue。
 * [OUTPUT]: 挂载服务状态页。
 * [POS]: 连接 HTML 节点与根组件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { createApp } from 'vue'
import App from './App.vue'

createApp(App).mount('#app')
