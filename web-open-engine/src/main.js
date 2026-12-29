/**
 * [INPUT]: Vue、图标、本地 JetBrains Mono 字体和全局样式。
 * [OUTPUT]: 注册统一页头、提示图标、侧面板布局、底部结果窗口、Semi 风格分页/状态/头像/空状态/抽屉组件、日期时间选择器、贴底指令、深色气泡提示（v-tip）和下拉选择（v-choice），挂载统一登录入口。
 * [POS]: 浏览器入口，不依赖外部 CDN。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {createApp} from 'vue'
import '@fortawesome/fontawesome-free/css/all.min.css'
import './fonts/jetbrains-mono.css'
import './styles/style.css'
import Platform from './components/shell/Platform.vue'
import PageHeader from './components/layout/PageHeader.vue'
import ResultDock from './components/layout/ResultDock.vue'
import SideLayout from './components/layout/SideLayout.vue'
import InfoTip from './components/layout/InfoTip.vue'
import DatePicker from './components/base/DatePicker.vue'
import Pager from './components/base/Pager.vue'
import StatusTag from './components/base/StatusTag.vue'
import UserCell from './components/base/UserCell.vue'
import EmptyState from './components/base/EmptyState.vue'
import Drawer from './components/base/Drawer.vue'
import {fill} from './directives/fill'
import {tip} from './directives/tip'
import {choice} from './directives/choice'
createApp(Platform)
 .component('PageHeader',PageHeader).component('ResultDock',ResultDock).component('SideLayout',SideLayout).component('InfoTip',InfoTip)
 .component('DatePicker',DatePicker).component('Pager',Pager).component('StatusTag',StatusTag).component('UserCell',UserCell).component('EmptyState',EmptyState).component('Drawer',Drawer)
 .directive('fill',fill).directive('tip',tip).directive('choice',choice)
 .mount('#app')
