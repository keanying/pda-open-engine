/**
 * [INPUT]: Vite 的输出目录和 Go 主应用的静态资源目录。
 * [OUTPUT]: embeddedWeb 在生产构建完成后同步 dist，移除上一版资源。
 * [POS]: 仅连接两端构建产物。独立前端保留 public/dist。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { existsSync } from 'node:fs'
import { cp, realpath, rm } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../../', import.meta.url))
const host = join(root, 'backend/pda-open-engine-app/web')
const destination = join(host, 'public/dist')

export const embeddedWeb = {
  name: 'pda-embedded-web',
  apply: 'build',
  async writeBundle({ dir }) {
    if (!existsSync(join(host, 'embed.go'))) return
    const source = join(root, 'web-open-engine/public/dist')
    if (!dir || resolve(dir) !== source) return
    // 仅允许替换仓库内固定的产物目录，拒绝目录联接指向外部路径。
    const expected = join(await realpath(root), 'backend/pda-open-engine-app/web/public')
    if ((await realpath(join(host, 'public'))) !== expected ||
        (existsSync(destination) && (await realpath(destination)) !== join(expected, 'dist'))) {
      throw new Error('主应用静态资源目录异常，已停止同步')
    }
    await rm(destination, { recursive: true, force: true })
    await cp(source, destination, { recursive: true })
  }
}
