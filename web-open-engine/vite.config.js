/**
 * [INPUT]: 根目录 config.yaml、Vue 插件和JetBrains Mono 与 Semi 插画原始许可。
 * [OUTPUT]: 开发与预览代理、浏览器构建和主程序静态资源同步。
 * [POS]: 前端独立运行时复用平台的同源 API 路径。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { readFileSync } from 'node:fs'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { parse } from 'yaml'
import { embeddedWeb } from './build/embeddedWeb.js'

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

// 为直接引用的本地字体和插画保留原始许可。
const assetLicenses = {
  name: 'asset-licenses',
  apply: 'build',
  generateBundle() {
    for (const [dir, name] of [['fonts', 'JetBrainsMono'], ['illustrations', 'SemiIllustrations']]) {
      const source = readFileSync(new URL(`./src/${dir}/LICENSE.txt`, import.meta.url))
      this.emitFile({ type: 'asset', fileName: `licenses/${name}.txt`, source })
    }
  }
}

export default defineConfig({
  publicDir: false,
  plugins: [vue(), assetLicenses, embeddedWeb, { name: 'runtime-config', configureServer: runtime, configurePreviewServer: runtime }],
  server, preview: server,
  build: { outDir: 'public/dist' }
})
