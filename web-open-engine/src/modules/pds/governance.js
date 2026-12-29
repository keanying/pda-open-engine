/**
 * [INPUT]: 平台角色、登录账号目录以及 PDG 操作代码。
 * [OUTPUT]: 按名称、账号和角色过滤成员。集中列出角色职责和审计动作。
 * [POS]: 用于 PDS 列表展示。请求的读写权限由服务端复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { roleLabels } from '../../store/identity.js'

export const permissions = {
  developer: { scope: '开发环境', rights: '编辑任务和工作流、提交版本、运行、配置调度、发起上线' },
  reviewer: { scope: '上线目标环境', rights: '审批或驳回其他人提交的上线单' },
  publisher: { scope: '受控环境', rights: '发布其他人提交和审批的上线单、运行已上线版本、配置调度' },
  viewer: { scope: '数据开发', rights: '只读查看工作区、运行记录和上线单' },
  admin: { scope: '平台全局', rights: '新增账号、配置模块与数据权限、查看全部开发审计、配置新建任务类型和 SQL 引擎' }
}

export function filterAccounts(accounts, keyword, role) {
  const term = keyword.trim().toLowerCase()
  return accounts.filter(({ id, name, roles }) =>
    (!role || roles.includes(role)) &&
    [id, name, ...roles, ...roles.map((r) => roleLabels[r])].join(' ').toLowerCase().includes(term)
  )
}

export const auditActions = {
  'taskPolicy.update': '修改新建任务配置',
  acquire: '编辑占锁', take: '抢占编辑锁',
  submit: '提交上线单', approve: '审批通过', reject: '审批驳回', withdraw: '撤回上线单', deploy: '发布上线单',
  'oceanus.start': '启动实时作业', 'oceanus.resume': '恢复实时作业', 'oceanus.pause': '暂停实时作业',
  'oceanus.stop': '停止实时作业', 'oceanus.status': '查询作业状态'
}
