/**
 * [INPUT]: server.Service 提供进程上下文。执行配置选择本地只读查询或 DLC。
 * [OUTPUT]: Service 注册编辑辅助、查询、取消与只读快照接口。
 * [POS]: 主入口和独立入口共享业务路由。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import "github.com/keanying/pda-open-engine/pda-open-engine-app/server"

func Service() server.Service {
	q := newQueries()
	return server.Service{ID: "pdq", Name: "即席分析", Register: q.register, Start: q.start, Wait: q.wg.Wait}
}
