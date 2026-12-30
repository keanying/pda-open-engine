/**
 * [INPUT]: session 的基线与草稿快照、additions 的新增范围、rebase 的文件差异、leases 的任务锁和上线锁、PDG 工作区接口。
 * [OUTPUT]: submitDraft 同步草稿。submitAddition 独立保存新文件和成员，不夹带其他修改。
 * [POS]: 只为任务补锁。版本冲突后重新计算写入范围，避免旧画布覆盖其他开发者的节点。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { loadProject, savePart } from '../../../api/pdg.js'
import { withDraftLocks, requireLocks, requireFlowAccess, leaseTokens, remoteVersion } from './leases.js'
import { buildAddition } from './additions.js'
import { edits, rebase } from './rebase.js'

async function writeChanges(project, changes, current, showRemoved) {
  requireFlowAccess(changes)
  const files = new Map()
  const updated = [], removed = []
  for (const { list, id, before, after } of changes) {
    if (list !== 'tasks') continue
    files.set(id, after || before)
    if (after) updated.push(id)
    else removed.push(id)
  }
  const nameOf = (id) => files.get(id).name
  const checkRemoved = () => requireLocks(removed, (id) => {
    showRemoved(files.get(id))
    return nameOf(id)
  })
  // 已删除文件没有页签。先核对它们，避免弹出恢复提示时占用其他文件。
  checkRemoved()
  return withDraftLocks(updated, nameOf, () => {
    requireFlowAccess(changes)
    checkRemoved()
    if (remoteVersion.value > project.revision) {
      throw Object.assign(Error('云端版本已变化，请同步后重试'), { status: 409 })
    }
    return savePart(project.id, 'workspace', project.revision, current, leaseTokens())
  })
}

export async function submitDraft(project, base, draft, showRemoved) {
  async function attempt(version, baseline, current) {
    const changes = edits(baseline, current)
    const result = changes.length
      ? await writeChanges(version, changes, current, showRemoved)
      : { revision: version.revision, updatedAt: version.updatedAt }
    return { result, current, written: changes.length > 0, cloud: version.workspace }
  }

  if (remoteVersion.value <= project.revision) {
    try {
      return await attempt(project, base, draft)
    } catch (e) {
      // 领锁也会返回版本。对方已保存且仍持锁时，先排除已过期的草稿。
      if (e.status !== 409 && !(e.status === 423 && remoteVersion.value > project.revision)) throw e
    }
  }
  const fresh = await loadProject()
  if (fresh.id !== project.id || fresh.revision < project.revision) throw Error('工作区已更换，请刷新')
  return attempt(fresh, fresh.workspace, rebase(base, draft, fresh.workspace))
}

// 多人同时添加时，只重放新增意图。权限、上线锁和业务校验失败均直接返回。
export async function submitAddition(project, base, local, entry, attachment) {
  if (local !== base) buildAddition(local, base, local, entry, attachment)
  let source = { ...project, workspace: base }
  for (let attempt = 0; attempt < 5; attempt++) {
    if (attempt || remoteVersion.value > source.revision) {
      const fresh = await loadProject()
      if (fresh.id !== project.id || fresh.revision < source.revision) throw Error('工作区已更换，请刷新')
      source = fresh
    }
    const current = buildAddition(source.workspace, base, local, entry, attachment)
    try {
      const result = await writeChanges(source, edits(source.workspace, current), current)
      return { ...result, workspace: current }
    } catch (e) {
      if (e.status !== 409) throw e
    }
  }
  throw Error('工作区持续更新，本次新增未写入，请再试一次')
}
