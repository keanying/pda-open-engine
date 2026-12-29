/**
 * [INPUT]: Node 测试框架、日期选择器日历和 PDG 参数格式化逻辑。
 * [OUTPUT]: 覆盖闰日、月末、跨年、输入精度和本地钟面时间预览。
 * [POS]: 确保选择器写入的固定值可直接用于查询与调度，不改变相对时间规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { monthGrid, moveDay, normalizeTemporal, nowParts } from '../src/components/base/calendar.js'
import { resolveParameter, timeError } from '../src/modules/pdg/tasks/timeParams.js'

test('日历以周一开头，包含前后月份和闰日', () => {
  const month = monthGrid('2028-02-29')
  assert.equal(month.length, 42)
  assert.equal(month[0], '2028-01-31')
  assert.equal(month[29], '2028-02-29')
  assert.equal(month.at(-1), '2028-03-12')
  assert.equal(monthGrid('2027-02-14')[0], '2027-02-01')
})

test('方向键和翻月跨年时保留月末有效日期', () => {
  assert.equal(moveDay('2027-12-31', 1), '2028-01-01')
  assert.equal(moveDay('2028-01-31', 0, 1), '2028-02-29')
  assert.equal(moveDay('2028-02-29', 0, -12), '2027-02-28')
  assert.equal(moveDay('0001-01-01', -1), '')
  assert.equal(moveDay('9999-12-31', 1), '')
})

test('固定值不接受溢出日期、无效时间和时区后缀', () => {
  assert.equal(normalizeTemporal('2000-02-29', 'date'), '2000-02-29')
  for (const date of ['1900-02-29', '2026-00-11', '2026-12-32', '0000-01-01', '2028-02-01T12:00'])
    assert.equal(normalizeTemporal(date, 'date'), '')
  for (const time of ['24:00', '16:60', '12:12:60', '14:00Z'])
    assert.equal(normalizeTemporal(time, 'time', true), '')
  assert.equal(normalizeTemporal('2026-02-01T01:09:00Z', 'datetime-local', true), '')
})

test('基线和调度保留分钟，参数允许秒，日期时间存储使用 T', () => {
  assert.equal(normalizeTemporal('09:30:00', 'time'), '09:30')
  assert.equal(normalizeTemporal('09:30:17', 'time'), '')
  assert.equal(normalizeTemporal('09:30', 'time', true), '09:30:00')
  assert.equal(normalizeTemporal('2028-02-29 08:12', 'datetime-local'), '2028-02-29T08:12')
  assert.equal(normalizeTemporal('2028-02-29T08:12:54', 'datetime-local', true), '2028-02-29T08:12:54')
  assert.deepEqual(nowParts(new Date(2028, 1, 29, 3, 2, 1)), { day: '2028-02-29', time: '03:02:01' })
})

test('PDG 固定时间按用户输入预览，拒绝自动滚入下月的日期', () => {
  const param = { type: 'datetime-local', format: 'yyyy-MM-dd HH:mm:ss', value: '2026-03-08T02:30' }
  assert.equal(resolveParameter(param), '2026-03-08 02:30:00')
  assert.equal(resolveParameter({ type: 'time', value: '03:04:05', format: 'HHmmss' }), '030405')
  assert.match(timeError({ ...param, value: '2026-02-29T02:30' }), /有效的日期/)
})
