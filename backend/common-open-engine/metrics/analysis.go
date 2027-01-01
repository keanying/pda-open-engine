/**
 * [INPUT]: PDS 当前会话、按环境注册的 StarRocks 连接与 endpoint 的只读编译器。
 * [OUTPUT]: BindAnalysis 冻结本次授权。Models 只返回可读列，Run 生成有界快照并保留 NULL 和数值原文。
 * [POS]: PDT 预览与 PDQ、PDD 共享模型边界和连接额度。异步执行不持有 HTTP 请求，也不读取离线库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

type Analysis struct {
	env   *environment
	scope endpoint.Scope
}

func BindAnalysis(r *http.Request) (*Analysis, error) {
	env, _ := r.Context().Value(envKey{}).(*environment)
	user := auth.Current(r).Account
	if env == nil || env.stage != r.Header.Get("X-PDA-Environment") || env.warehouse.db == nil || env.warehouse.local {
		return nil, errors.New("当前环境未绑定 StarRocks 分析库")
	}
	if user.ID == "" || user.Data == nil || !user.HasModule("PDQ") || !user.HasFeature("query") {
		return nil, errors.New("当前账号没有即席查询权限")
	}
	scope := request{environment: env, user: user}.endpointScope()
	return &Analysis{env, scope}, nil
}

// 目录不含行规则、未授权字段或物理库名。
func (e *environment) visibleModels(scope endpoint.Scope) map[string]row {
	models := map[string]row{}
	for model, table := range scope.Models {
		models[model] = row{"name": e.catalog.Models[model].Name, "fields": table.Fields}
	}
	return models
}

func (a *Analysis) Models() map[string]row {
	return a.env.visibleModels(a.scope)
}

func (a *Analysis) Run(ctx context.Context, statement string, limit int) (*execution.Table, error) {
	plan, err := endpoint.CompileStatement(statement, a.scope)
	if err != nil {
		return nil, err
	}
	return a.preview(ctx, plan, limit)
}

func (a *Analysis) preview(ctx context.Context, plan endpoint.Plan, limit int) (*execution.Table, error) {
	return withCapacity(ctx, a.env, func(ctx context.Context) (*execution.Table, error) {
		rows, err := a.env.warehouse.db.QueryContext(ctx, plan.PreviewSQL(limit), plan.Args...)
		if err != nil {
			return nil, endpointReadError
		}
		defer rows.Close()
		columns := make([]string, len(plan.Columns))
		values := make([]sql.NullString, len(columns))
		dest := make([]any, len(columns))
		for i, field := range plan.Columns {
			columns[i], dest[i] = field.Name, &values[i]
		}
		table, err := execution.NewTable(columns)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			if rows.Scan(dest...) != nil {
				return nil, endpointReadError
			}
			line := make([]any, len(columns))
			for i, v := range values {
				if v.Valid {
					line[i] = v.String
				}
			}
			if err := table.Append(line, limit); err != nil {
				return nil, err
			}
			if table.Truncated {
				break
			}
		}
		if rows.Err() != nil {
			return nil, endpointReadError
		}
		return table, nil
	})
}
