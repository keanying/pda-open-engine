/**
 * [INPUT]: PDS 申请单、PDG 本人上线单及其来源时区、模型与标签目录、PDQ 缺权提示和批准下载的查询预览。
 * [OUTPUT]: 仅合并当前账号在当前环境提交的申请。区分授权已通过和上线待发布。核对可申请字段和已有单据。补列单沿用原行权限。清理申请输入，生成 CSV 或电子表格。
 * [POS]: 本人申请、运维审批、授权回收与导出记录共享展示逻辑。服务端决定操作资格。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { tables, labels, fieldsOf } from './access.js'
import { canField, mayApply } from '../../store/identity.js'
import { stageName } from '../../store/pdgEnvironment.js'

export const dataPeriods = [7,30,90]

// 只消费当前执行返回的结构化提示。列名从本次会话的目录取，不解析 SQL 或错误文案。
export function queryGrant(hint) {
  if (!mayApply() || !['model','field'].includes(hint?.kind)) return null
  const asset = hint.asset
  const columns = fieldsOf(asset).filter(([key]) => !canField(asset,key))
  if (!columns.length) return null
  const requested = new Set(hint.fields || [])
  const selected = columns.map(([key]) => key).filter(key => requested.has(key))
  if (requested.size && !selected.length) return null
  return { asset, fieldOnly:hint.kind==='field', columns, selected }
}

// 同一模型只允许一张待审单或有效临时授权。避免弹出无法提交的表单。
export function queryGrantNotice(orders, asset) {
  const active = orders.find(row => row.kind==='model' && row.asset===asset && ['pending','approved'].includes(row.state))
  if (!active) return ''
  return active.state==='pending' ? '该模型已有申请审批中，通过后请重新运行。'
    : '该模型已有临时授权。如需更多字段，请联系管理员调整范围。'
}

export const kinds = { model:'模型查询', tag:'标签查看', ops:'临时运维', export:'查询导出', release:'上线申请' }
export const states = { pending:'审批中', approved:'已通过', rejected:'已驳回', withdrawn:'已撤回', revoked:'已回收', expired:'已到期', invalid:'授权已变更' }
const releaseStates = { pending:states.pending, ready:'待发布', deployed:'已发布', rejected:states.rejected, withdrawn:states.withdrawn }
export function requestStates(includeReleases, kind) {
  if (!includeReleases || (kind && kind !== 'release')) return states
  return kind === 'release' ? releaseStates : { ...states, ...releaseStates }
}

// 只有个人列表使用这份投影。详情和操作仍走原上线单接口。
export function personalRequests(requests, tickets, account, stage) {
  const rows = tickets.filter(t => account && stage && t.applicant === account && t.source === stage).map(t => ({
    id:t.id, kind:'release', asset:stageName[t.source] + ' → ' + stageName[t.target],
    name:t.name, owner:t.applicant, reason:t.reason, created:t.created, timezone:t.timezone, source:t.source, changed:t.changed,
    state:t.status === 'approved' ? 'ready' : t.status,
    handlers:(t.handlers || []).map(u => u.name || u.id), actions:[]
  }))
  return [...requests, ...rows].sort((a,b) => b.created - a.created)
}
export const actions = { submit:'提交申请', approve:'通过', reject:'驳回', revoke:'回收', withdraw:'撤回', download:'下载' }
export { timeOf as dateTime } from '../../components/release/time.js'
export const assetName = row => {
  if (row.kind === 'release') return row.asset
  if (row.kind === 'ops') return (stageName[row.asset] || row.asset) + '环境'
  if (row.kind === 'export') return row.format + ' · ' + row.total + ' 行'
  const items = row.kind === 'model' ? tables : labels
  return items.find(([,code])=>code === row.asset)?.[0] || row.asset
}
export function requestScope(row) {
  if (row.kind === 'ops') return '运行、停止已提交任务，管理调度和基线。不含代码编辑和上线发布。'
  if (row.kind === 'tag') return '查看此标签，底层模型需单独授权。'
  const fields = row.fields?.join('、') || '—'
  if (row.kind === 'export') return fields
  if (row.fieldOnly) return '追加字段 ' + fields + ' · 保持原行范围'
  return fields + ' · ' + (row.row ? row.row.field + ' 仅限 ' + row.row.values.join('、') : '全部行')
}
export function filterRequests(list, term, state, kind) {
  const keyword = term.trim().toLowerCase()
  return list.filter(r => (!state || r.state === state) && (!kind || r.kind === kind) &&
    [r.id, r.name, r.owner, r.reason, r.asset, kinds[r.kind], assetName(r), r.handlers?.join(' ')]
      .join(' ').toLowerCase().includes(keyword))
}
export function requestInput(form) {
  const {kind,asset,days} = form
  const reason = form.reason.trim()
  if (!asset) throw new Error('请选择申请对象')
  if (!reason) throw new Error('请填写用途')
  const input = {kind,asset,days,reason}
  if (kind === 'model') {
    if (!form.fields.length) throw new Error('请至少选择一个字段')
    input.fields = [...form.fields]
    if (form.limit) {
      const values = [...new Set(form.values.split('\n').map(v=>v.trim()).filter(Boolean))]
      if (!form.field || !values.length || values.length > 100) throw new Error('请指定行过滤字段和 1 至 100 个允许值')
      input.row = {field:form.field,values}
    }
  }
  return input
}

// 保留原始数值。文本以公式符号开头时，阻止表格软件把它解释成公式。
const cell = v => v == null ? '' : typeof v === 'object' ? JSON.stringify(v) : String(v)
function csv(v) {
  const s = cell(v)
  const prefix = typeof v === 'string' && (/^\s*[=+@-]/.test(s) || /^[\t\r\n]/.test(s)) ? "'" : ''
  return '"' + prefix + s.replaceAll('"','""') + '"'
}
const escapeXML = v => cell(v).replace(/[\x00-\x08\x0B\x0C\x0E-\x1F]/g,'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
export function exportFile(row, table) {
  const data = [table.columns, ...table.rows]
  const name = '查询结果-' + row.id.slice(0,10)
  if (row.format === 'Excel') {
    const xml = data.map(r => '<Row>' + r.map(v => '<Cell><Data ss:Type="String">' + escapeXML(v) + '</Data></Cell>').join('') + '</Row>').join('')
    return [name + '.xml', '<?xml version="1.0" encoding="UTF-8"?><Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"><Worksheet ss:Name="查询结果"><Table>'+xml+'</Table></Worksheet></Workbook>', 'application/xml']
  }
  return [name + '.csv', '\ufeff' + data.map(r=>r.map(csv).join(',')).join('\r\n'), 'text/csv']
}
