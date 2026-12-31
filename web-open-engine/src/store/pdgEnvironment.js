/**
 * [INPUT]: 平台当前环境、账号功能与所在环境的临时运维权限。
 * [OUTPUT]: 判断开发、运维和下一级发布目标。保存当前开发文件。
 * [POS]: PDG 工作区复用全站环境，保留工作区导入入口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, computed } from 'vue'
import { can, identity } from './identity.js'
import { site } from './environment.js'
export { site, stageName, applySite, switchStage } from './environment.js'
export const developer = computed(() => site.stage === site.editor && can('develop'))
export const operator = computed(() => site.stage === site.editor ? can('develop') :
  can('operate') || can('requestOps') && !!identity.user?.operationStages?.includes(site.stage))
export const nextStage = computed(() => site.stages[site.stages.indexOf(site.stage) + 1])
export const activeFile = reactive({ id: '' })
