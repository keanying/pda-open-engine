/**
 * [INPUT]: pnpm run build 调用 Vite 写入 public/dist。
 * [OUTPUT]: Files 返回前端文件系统。
 * [POS]: 主入口在编译时嵌入静态资源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package web

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:public
var assets embed.FS

func Files() fs.FS {
	dist, err := fs.Sub(assets, "public/dist")
	if err != nil {
		panic(err)
	}
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		panic(fmt.Errorf("找不到前端资源，请先在 web-open-engine 执行 pnpm install --frozen-lockfile 和 pnpm run build: %w", err))
	}
	return dist
}
