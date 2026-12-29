/**
 * [INPUT]: 开发工作区和可选的运行目标。复用画布标识、分组修复和任务正文判断。
 * [OUTPUT]: 分开列出失效引用、重复节点、受影响的连线与分组、运行时跳过的空内容。
 * [POS]: 仅生成候选草稿。自检弹窗在确认并领取编辑锁后写入，可整批撤销。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { nodeId, flowReferences, checkMembers } from './references.js'
import { fixParents } from './graph.js'
import { emptyTask } from '../tasks/tasks.js'

// 运行只检查当前目标的引用链。提交和手动自检检查整个工作区。
function reachable(index, target) {
  if (!target) return index.keys()
  const ids = new Set([target])
  for (const id of ids) {
    const item = index.get(id)
    for (const dep of item?.dependsOn || []) ids.add(dep)
    for (const node of item?.nodes || []) ids.add(nodeId(node))
  }
  return ids
}

function inspectFlow(flow, index) {
  const notes = []
  const seen = new Map()
  const nodes = []
  for (const [i, node] of flow.nodes.entries()) {
    const id = nodeId(node)
    const entry = index.get(id)
    const pos = '第 ' + (i + 1) + ' 个节点'
    if (node?.taskId && node.flowId) {
      notes.push(pos + '同时指向任务和工作流，请手动移除后重新添加')
      return { flow, notes }
    }
    if (!entry || !id) {
      notes.push(pos + (id ? '引用的' + (node.flowId ? '工作流' : '任务') + '「' + id + '」不存在' : '缺少标识') + '，将移除')
      continue
    }
    if (seen.has(id)) {
      notes.push(pos + '重复引用「' + entry.name + '」，保留第 ' + seen.get(id) + ' 个节点')
      continue
    }
    seen.set(id, i + 1)
    const child = Array.isArray(entry.nodes)
    if (!!node.flowId !== child) {
      const corrected = { ...node }
      delete corrected[child ? 'taskId' : 'flowId']
      corrected[child ? 'flowId' : 'taskId'] = id
      notes.push(pos + '「' + entry.name + '」引用类型有误，将改为' + (child ? '工作流' : '任务'))
      nodes.push(corrected)
    } else nodes.push(node)
  }
  const links = new Set()
  const edges = flow.edges.filter((edge) => {
    const [from, to] = edge
    const key = JSON.stringify(edge)
    const link = [from, to].map((id) => index.get(id)?.name || id || '缺失').join(' → ')
    if (edge.length !== 2 || !seen.has(from) || !seen.has(to)) notes.push('移除失效连线「' + link + '」')
    else if (links.has(key)) notes.push('移除重复连线「' + link + '」')
    else {
      links.add(key)
      return true
    }
    return false
  })
  const groups = []
  for (const g of flow.groups) {
    const ids = [...new Set(g.ids.filter((id) => seen.has(id)))]
    if (!ids.length) notes.push('移除空分组「' + g.name + '」')
    else {
      if (ids.length !== g.ids.length) notes.push('清理分组「' + g.name + '」中失效或重复的成员')
      groups.push({ ...g, ids })
    }
  }
  if (!notes.length) return
  const fixed = { ...flow, nodes, edges, groups }
  fixParents(fixed)
  return { flow, notes, fixed }
}

export function inspectWorkspace(doc, target) {
  const index = new Map([...doc.tasks, ...doc.flows].map((entry) => [entry.id, entry]))
  const issues = []
  const empty = []
  const flows = new Map()
  for (const id of reachable(index, target)) {
    const entry = index.get(id)
    if (!entry) continue
    if (!Array.isArray(entry.nodes)) {
      if (emptyTask(entry)) empty.push(entry)
      continue
    }
    flows.set(id, entry)
    const finding = inspectFlow(entry, index)
    if (finding) issues.push(finding)
    else if (!entry.nodes.length) empty.push(entry)
  }
  // 先处理单张画布上的异常，再核对跨层引用。跨层冲突由用户选择保留在哪一层。
  if (!issues.length) {
    const nested = new Set([...flows.values()].flatMap(flowReferences))
    const roots = [...flows.keys()].filter((id) => !nested.has(id))
    const checked = new Set()
    // 纯环没有总流程，最后从尚未访问的工作流再检查。
    for (const root of [...roots, ...flows.keys()]) {
      if (checked.has(root)) continue
      try {
        for (const id of checkMembers(flows, doc.tasks, root)) checked.add(id)
      } catch (e) {
        issues.push({ flow: flows.get(root), notes: [e.message] })
        checked.add(root)
      }
    }
  }
  return { issues, empty }
}
