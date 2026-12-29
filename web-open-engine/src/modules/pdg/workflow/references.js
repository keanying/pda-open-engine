/**
 * [INPUT]: 画布节点、工作流引用、上游依赖和运行实例中的成员快照。
 * [OUTPUT]: 提供标识与成员摘要。过滤已加入的条目，校验引用并展开实例任务。
 * [POS]: 目录、画布、调度与发布共用引用关系。运行状态只读实例快照。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const nodeId = (node) => node.flowId || node.taskId

export function flowReferences(flow) {
  const refs = [...(flow.dependsOn || [])]
  for (const node of flow.nodes || []) if (node.flowId) refs.push(node.flowId)
  return refs
}

export function memberSummary(flow) {
  const children = flow.nodes.filter((n) => n.flowId).length
  const tasks = flow.nodes.length - children
  if (!children) return tasks + ' 个任务'
  return children + ' 个工作流' + (tasks ? ' · ' + tasks + ' 个任务' : '')
}

// 目录条目只引用一次。只按画布成员下钻，不把外部上游算作子工作流。
export function containedIds(flows, id) {
  const index = new Map(flows.map((f) => [f.id, f]))
  const result = new Set([id])
  for (const key of result) {
    for (const node of index.get(key)?.nodes || []) result.add(nodeId(node))
  }
  return result
}

// 从当前工作流反向查找。上游依赖和画布引用不能组成环。
export function referencingFlows(flows, id) {
  const parents = new Map()
  for (const flow of flows) {
    for (const ref of flowReferences(flow)) {
      if (!parents.has(ref)) parents.set(ref, [])
      parents.get(ref).push(flow.id)
    }
  }
  const result = new Set([id])
  for (const ref of result) for (const parent of parents.get(ref) || []) result.add(parent)
  return result
}

export function checkReferences(doc, draft) {
  const flows = new Map(doc.flows.map((f) => [f.id, f]))
  flows.set(draft.id, draft)
  const ancestors = referencingFlows(doc.flows, draft.id)
  const direct = new Set()
  for (const id of flowReferences(draft)) {
    if (!flows.has(id)) throw Error('引用的工作流已不存在，请刷新')
    if (ancestors.has(id)) throw Error('引用「' + flows.get(id).name + '」会导致工作流循环依赖')
    if (direct.has(id)) throw Error('工作流「' + flows.get(id).name + '」已被引用，不能同时设为上游和子工作流')
    direct.add(id)
  }

  // 同一子工作流能被不同总流程复用。每个总流程内只允许一个节点引用同一对象。
  for (const root of ancestors) {
    const queue = new Set([root])
    const members = new Set()
    for (const id of queue) {
      const flow = flows.get(id)
      if (!flow) throw Error('引用的工作流已不存在，请刷新')
      for (const n of flow.nodes) {
        const key = nodeId(n)
        if (members.has(key)) {
          const item = n.flowId ? flows.get(key) : doc.tasks.find((t) => t.id === key)
          throw Error('「' + flows.get(root).name + '」会重复运行「' + (item?.name || key) + '」，请先移除重复节点')
        }
        members.add(key)
      }
      for (const ref of flowReferences(flow)) queue.add(ref)
    }
  }
}

export function leafIds(ids, subflows) {
  if (!subflows) return ids
  const queue = new Set(ids)
  const tasks = []
  for (const id of queue) {
    if (Object.hasOwn(subflows, id)) {
      for (const child of subflows[id]) queue.add(child)
    } else tasks.push(id)
  }
  return tasks
}
