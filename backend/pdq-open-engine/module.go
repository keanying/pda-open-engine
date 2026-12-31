/**
 * [INPUT]: 公共服务契约、metrics 指标查询、editor 文本辅助和 query 执行引擎。
 * [OUTPUT]: Service 组合编辑与查询路由，绑定查询服务的启动与停止。
 * [POS]: 主应用与独立 PDQ 共用这一处装配。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import (
	"net/http"

	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/metrics"
	"pda-open-engine/backend/pdq-open-engine/editor"
	"pda-open-engine/backend/pdq-open-engine/query"
)

func Service() common.Service {
	q := query.New()
	return common.Service{ID: "pdq", Name: "即席分析", Register: func(mux *http.ServeMux, _ *data.Clients) {
		metrics.RegisterPDQ(mux)
		editor.Register(mux)
		q.Register(mux)
	}, Start: q.Start, Wait: q.Wait}
}
