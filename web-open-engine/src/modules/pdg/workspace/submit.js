/**
 * [INPUT]: session 的基线与草稿快照、rebase 的文件差异、leases 的编辑锁、PDG 工作区接口。
 * [OUTPUT]: submitDraft 只提交云端尚未更改的本地文件。返回提交结果和用于同步的云端快照。
 * [POS]: 取得锁后复核版本。遇到并发保存时，按新基线重算一次提交范围。没有剩余差异就不写入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { loadProject, savePart } from '../../../api/pdg.js'
import { withDraftLocks, requireLocks, leaseTokens, remoteVersion } from './leases.js'
import { edits, rebase } from './rebase.js'

async function writeChanges(project, changes, current, showRemoved) {
  const files = new Map()
  const updated = [], removed = []
  for (const { list, id, before, after } of changes) {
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
  return withDraftLocks(updated, nameOf, () => {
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
