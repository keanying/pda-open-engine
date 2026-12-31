/**
 * [INPUT]: 开发项目标识、工作流或实例标识和投影边界。
 * [OUTPUT]: 为通用画布视口提供开发记忆键，启用全景横向适配。
 * [POS]: 仅 PDG 开发视口按项目记忆。实例与其他模块不写开发视口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { useCanvasViewport } from '../../../components/base/canvasViewport.js'
import { project } from '../workspace/session'

export { bounds } from '../../../components/base/canvasViewport.js'

export function useViewport(id, items, remember = true) {
  return useCanvasViewport(items, remember ? project.value.id + '|' + id : null, true)
}
