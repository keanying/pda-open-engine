/**
 * [INPUT]: 环境库指标序号、初版名称和 PDS 配置的模型与标签。
 * [OUTPUT]: 为登录、授权、查询和调度提供隔离的目录快照。
 * [POS]: 每个环境单独缓存标签名称。只读首版的新增名称，口径改版不改授权对象。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"maps"
	"sync"

	"pda-open-engine/backend/common-open-engine/auth"
)

type labelIndex struct {
	mu    sync.Mutex
	seq   int64
	names map[string]string
}

// 权限目录不依赖分析库可用性。新建与改版通过同一唯一序号提交，跨进程按序号失效。
func (rt Runtime) Catalog(ctx context.Context, stage string) (auth.Catalog, error) {
	e := rt[stage]
	if e == nil {
		return auth.Catalog{}, unavailable
	}
	base := e.catalog
	if e.labels == nil {
		return base, nil
	}
	var seq int64
	if err := e.db.QueryRowContext(ctx, e.sql("SELECT COALESCE(MAX(catalog_seq),0) FROM pda.src_opr_pdt_plan_f WHERE "+scopeSQL), e.args()...).Scan(&seq); err != nil {
		return auth.Catalog{}, unavailable
	}
	idx := e.labels
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if seq > idx.seq {
		// 只查名称与编码，避免把公式、来源或筛选值带入认证层。
		rows, err := e.db.QueryContext(ctx, e.sql(`SELECT plan_code,JSON_UNQUOTE(JSON_EXTRACT(plan_body,'$.name'))
FROM pda.src_opr_pdt_plan_f WHERE `+scopeSQL+` AND plan_type='metric' AND revision_no=1
AND JSON_TYPE(JSON_EXTRACT(plan_body,'$.name'))='STRING'`), e.args()...)
		if err != nil {
			return auth.Catalog{}, unavailable
		}
		defer rows.Close()
		names := maps.Clone(base.Tags)
		if names == nil {
			names = make(map[string]string)
		}
		for rows.Next() {
			var code, name string
			if rows.Scan(&code, &name) != nil || !identifier.MatchString(code) || name == "" {
				return auth.Catalog{}, unavailable
			}
			if names[code] == "" {
				names[code] = name
			}
		}
		if rows.Err() != nil {
			return auth.Catalog{}, unavailable
		}
		idx.seq, idx.names = seq, names
	}
	if idx.names != nil {
		base.Tags = idx.names
	}
	return base, nil
}
