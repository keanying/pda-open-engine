/**
 * [INPUT]: 前端打包时同步到 public/dist 的生产文件。
 * [OUTPUT]: Files 只暴露 dist 内的静态资源。
 * [POS]: 主入口嵌入网页。服务启动时检查首页，离线探针不依赖网页。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:public
var assets embed.FS

func Files() fs.FS {
	dist, err := fs.Sub(assets, "public/dist")
	if err != nil {
		panic(err)
	}

	return dist
}
