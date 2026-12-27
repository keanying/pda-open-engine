/**
 * [INPUT]: Vue、本地字体、图标和样式。
 * [OUTPUT]: 注册统一页头、提示图标、侧面板布局、底部结果窗口、Semi 风格分页/状态/头像/空状态/抽屉组件、贴底指令和深色气泡提示指令（v-tip），挂载 App。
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
import Pager from './components/base/Pager.vue'
import StatusTag from './components/base/StatusTag.vue'
import UserCell from './components/base/UserCell.vue'
import EmptyState from './components/base/EmptyState.vue'
import Drawer from './components/base/Drawer.vue'
import {fill} from './directives/fill'
import {tip} from './directives/tip'
createApp(App)
 .component('PageHeader',PageHeader).component('ResultDock',ResultDock).component('SideLayout',SideLayout).component('InfoTip',InfoTip)
 .component('Pager',Pager).component('StatusTag',StatusTag).component('UserCell',UserCell).component('EmptyState',EmptyState).component('Drawer',Drawer)
 .directive('fill',fill).directive('tip',tip)
 .mount('#app')
