/**
 * [INPUT]: Vue、本地字体、图标和样式。
 * [OUTPUT]: 挂载 App。
 * [POS]: 浏览器入口，不依赖外部 CDN。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {createApp} from 'vue'
import '@fontsource-variable/inter/index.css'
import '@fontsource/jetbrains-mono/latin-400.css'
import '@fortawesome/fontawesome-free/css/all.min.css'
import './style.css'
import App from './App.vue'
createApp(App).mount('#app')
