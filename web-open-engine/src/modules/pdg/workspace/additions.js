/**
 * [INPUT]: 工作区基线、个人草稿、新建条目、目标画布及成员标识。design 负责避让，references 校验嵌套。
 * [OUTPUT]: buildAddition 只在最新快照上补齐新增目录、文件和画布节点。
 * [POS]: 从本次操作生成独立提交。重试时重新定位，不把未提交的代码或画布改动发给同事。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { appendNodes } from '../development/design.js'
import { checkReferences } from '../workflow/references.js'

// 只补新文件依赖的本地新目录。云端已删除的目录不能由旧窗口复建。
function addParents(current, base, local, folderId) {
  const pending = []
  while (folderId && !current.folders.some((f) => f.id === folderId)) {
    const folder = local.folders.find((f) => f.id === folderId)
    if (!folder || base.folders.some((f) => f.id === folderId) || pending.includes(folder))
      throw Error('目录已变化，请同步后重新选择目录')
    if (current.folders.some((f) => f.parentId === folder.parentId && f.name === folder.name))
      throw Error('已有同名目录，请同步后选择已有目录')
    pending.unshift(folder)
    folderId = folder.parentId
  }
  if (pending.length) current.folders = [...current.folders, ...pending]
}

export function buildAddition(cloud, base, local, entry, attachment) {
  const current = { ...cloud }
  if (entry) {
    const { list, value } = entry
    if (current.tasks.some((t) => t.id === value.id) || current.flows.some((f) => f.id === value.id))
      throw Error('文件标识已存在，请同步后重试')
    if (current[list].some((item) => item.name === value.name && item.folderId === value.folderId))
      throw Error('同一目录中已有同名内容')
    if (list === 'tasks' && current.tasks.some((t) => t.table === value.table)) throw Error('任务标识已存在')
    addParents(current, base, local, value.folderId)
    current[list] = [...current[list], value]
  }
  if (!attachment) return current
  const { flowId, ids, point, asFlow } = attachment
  const target = current.flows.find((f) => f.id === flowId)
  if (!target) throw Error('工作流尚未提交或已移除，请核对后再添加')
  const available = new Set((asFlow ? current.flows : current.tasks).map((item) => item.id))
  if (!ids.every((id) => available.has(id))) throw Error('所选文件尚未提交或已移除，请核对后再添加')
  const flow = structuredClone(target)
  appendNodes(flow, ids, point, asFlow)
  checkReferences(current, flow)
  current.flows = current.flows.map((f) => f.id === flowId ? flow : f)
  return current
}
