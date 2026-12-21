/**
 * [INPUT]: 根目录 config.yaml 和 Vue 插件。
 * [OUTPUT]: 声明开发、预览代理与嵌入目录。
 * [POS]: 前端独立运行时复用平台的同源 API 路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { readFileSync } from 'node:fs'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { parse } from 'yaml'

const { app, web, services, api } = parse(readFileSync(new URL('../config.yaml', import.meta.url), 'utf8'))
const { hostname, port } = new URL(web.domain)
if (!['app', 'services'].includes(web.proxy)) throw Error('web.proxy 仅支持 app 或 services')
const proxy = Object.fromEntries(Object.entries(services).map(([id, service]) =>
  [api + '/' + id + '/', web.proxy === 'app' ? app.domain : service.domain]
))
const server = { host: hostname, port: Number(port), strictPort: true, proxy }
function runtime({ middlewares }) {
  middlewares.use('/runtime-config.json', (_, res) => {
    res.setHeader('Content-Type', 'application/json')
    res.end(JSON.stringify({ api, services: Object.keys(services).map(id => ({ id })) }))
  })
}

export default defineConfig({
  publicDir: false,
  plugins: [vue(), { name: 'runtime-config', configureServer: runtime, configurePreviewServer: runtime }],
  server, preview: server,
  build: { outDir: 'public/dist' }
})
