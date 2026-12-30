/**
 * [INPUT]: PDA 工作台 Vue 模板和两种工作台展示范围。
 * [OUTPUT]: 验证所有账号均无模块卡片，完整工作台在页头后直接展示最近工作和待办。
 * [POS]: 使用空记录渲染工作台。具体角色的路由授权由 pdsRoles.test.js 覆盖。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { compile, createSSRApp, h } from 'vue'
import { parse } from 'vue/compiler-sfc'
import { renderToString } from 'vue/server-renderer'

const source = readFileSync(new URL('../src/pages/pda/home.vue', import.meta.url), 'utf8')
const render = compile(parse(source).descriptor.template.content)

async function home(full) {
  const app = createSSRApp({
    render,
    setup: () => ({
      full, mock: { currentUser: { name: '测试账号' } }, today: '', mine: '#/review',
      pending: [], expiring: [], failed: 0, mayApply: () => true, ui: { recent: '全部' },
      recent: [], todos: [], tasks: [], notices: [], unread: 0, favorites: [], failure: ''
    })
  })
  app.component('PageHeader', (_, { slots }) => h('header', [slots.title(), slots.desc(), slots.default()]))
  app.component('StatusTag', () => null)
  return renderToString(app)
}

for (const full of [false, true]) {
  test((full ? '完整工作台' : '基础工作台') + '不展示模块入口卡片', async () => {
    const html = await home(full)
    assert.doesNotMatch(html, /module-entries|已发布标签|可查询模型|进入数据开发|首版预留/)
    assert.equal(html.includes('id="quick-actions"'), full)
    assert.equal(html.includes('继续最近工作'), full)
    assert.equal(html.includes('待办与提醒'), full)
    if (full) assert.match(html, /<\/header>(?:<!--.*?-->\s*)*<section id="row-work"/)
  })
}
