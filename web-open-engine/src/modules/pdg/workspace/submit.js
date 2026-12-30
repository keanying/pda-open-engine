/**
 * [INPUT]: session 的基线与草稿快照、rebase 的文件差异、leases 的编辑锁、PDG 工作区接口。
 * [OUTPUT]: submitDraft 只补齐已改动文件的空闲锁。合并独立修改，返回本次写入的工作区和版本。
 * [POS]: 提交时冻结修改范围。删除草稿仍需确认。服务器拒绝旧版本时至多合并重试一次。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { loadProject, savePart } from '../../../api/pdg.js'
import { withDraftLocks, requireLocks, leaseTokens, remoteVersion } from './leases.js'
import { edits, rebase } from './rebase.js'

export async function submitDraft(project, base, draft, showRemoved) {
  const files = new Map()
  const updated = [], removed = []
  for (const { list, id, before, after } of edits(base, draft)) {
    if (list === 'folders') continue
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
  return withDraftLocks(updated, nameOf, async () => {
    async function write(revision, current) {
      checkRemoved()
      requireLocks(updated, nameOf)
      const result = await savePart(project.id, 'workspace', revision, current, leaseTokens())
      return { result, current, merged: revision !== project.revision }
    }
    if (remoteVersion.value <= project.revision) {
      try {
        return await write(project.revision, draft)
      } catch (e) {
        if (e.status !== 409) throw e
      }
    }
    const fresh = await loadProject()
    if (fresh.id !== project.id) throw Error('工作区已更换，请刷新')
    return write(fresh.revision, rebase(base, draft, fresh.workspace))
  })
}
