/**
 * [INPUT]: Vue、本地字体、图标和样式。
 * [OUTPUT]: 注册统一页头、提示图标、可收起侧面板布局和底部结果窗口，挂载 App。
 * [POS]: 浏览器入口，不依赖外部 CDN。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {createApp} from 'vue'
import '@fontsource-variable/inter/index.css'
import '@fontsource/jetbrains-mono/latin-400.css'
import '@fortawesome/fontawesome-free/css/all.min.css'
import './styles/style.css'
import App from './App.vue'
import PageHeader from './components/layout/PageHeader.vue'
import ResultDock from './components/layout/ResultDock.vue'
import SideLayout from './components/layout/SideLayout.vue'
import InfoTip from './components/layout/InfoTip.vue'
createApp(App).component('PageHeader',PageHeader).component('ResultDock',ResultDock).component('SideLayout',SideLayout).component('InfoTip',InfoTip).mount('#app')
