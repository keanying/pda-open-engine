/**
 * [INPUT]: 模块目录、旧文件导入开关、执行配置、业务数据库、连接池、HTTP 路由和上下文。
 * [OUTPUT]: Service 声明模块的配置、存储、运行、路由和停止入口。
 * [POS]: 业务包返回描述。公共 server 按固定次序装配模块。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package common

import (
	"context"
	"net/http"

	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/storage"
)

type Service struct {
	ID          string                                        `json:"id"`
	Name        string                                        `json:"name"`
	Configure   func(execution.Config) error                  `json:"-"`
	Start       func(context.Context, execution.Config) error `json:"-"`
	Wait        func()                                        `json:"-"`
	OpenStorage func(string, *storage.Database, bool) error   `json:"-"`
	Register    func(*http.ServeMux, *data.Clients)           `json:"-"`
}
