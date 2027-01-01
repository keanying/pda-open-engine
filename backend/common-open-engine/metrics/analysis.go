/**
 * [INPUT]: PDS 当前会话、当前环境的模型归属、StarRocks 连接与 endpoint 的只读编译器。
 * [OUTPUT]: BindAnalysis 冻结本次授权。Run 为有界快照附上编译后的来源供审计。拒绝时仅复核本人可申请的模型和显式列。
 * [POS]: PDT 预览与 PDQ、PDD 共享模型边界和连接额度。异步执行不持有 HTTP 请求，也不读取离线库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

type Analysis struct {
	env    *environment
	scope  endpoint.Scope
	viewer string
	access *auth.DataAccess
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
	return &Analysis{env: env, scope: scope, viewer: user.ID, access: user.Data}, nil
}

func (a *Analysis) Models(ctx context.Context) map[string]row {
	return a.env.visibleModels(ctx, a.scope, a.viewer)
}

// PDQ 与 PDD 只展示已授权的模型和字段。标识不授予权限，也不暴露他人的账号。
func (e *environment) visibleModels(ctx context.Context, scope endpoint.Scope, viewer string) map[string]row {
	models := map[string]row{}
	for model, table := range scope.Models {
		models[model] = row{"name": e.catalog.Models[model].Name, "fields": table.Fields}
	}
	if len(models) == 0 || e.db == nil || viewer == "" {
		return models
	}
	// 首版负责人在改版时保持不变。标识加载失败不影响原有查询。
	rows, err := e.db.QueryContext(ctx, e.sql("SELECT plan_code FROM pda.src_opr_pdt_plan_f WHERE "+scopeSQL+
		" AND plan_type='model' AND revision_no=1 AND owner_id<>'' AND owner_id<>?"), e.args(viewer)...)
	if err != nil {
		return models
	}
	defer rows.Close()
	var shared []string
	for rows.Next() {
		var code string
		if rows.Scan(&code) != nil {
			return models
		}
		if models[code] != nil {
			shared = append(shared, code)
		}
	}
	if rows.Err() == nil {
		for _, code := range shared {
			models[code]["shared"] = true
		}
	}
	return models
}

func (a *Analysis) Run(ctx context.Context, statement string, limit int) (*execution.Table, error) {
	plan, err := endpoint.CompileStatement(statement, a.scope)
	if errors.Is(err, endpoint.ErrScope) && a.access != nil {
		model, fields := endpoint.MissingAccess(statement, a.scope, func(name string) []string {
			if a.access.Model(name) || strings.EqualFold(name, "src_opr_pdt_result_f") {
				return nil
			}
			return a.env.catalog.Models[name].Fields
		})
		if model != "" {
			kind := "model"
			if a.access.Model(model) {
				kind = "field"
			}
			return nil, &auth.MissingAccess{Kind: kind, Asset: model, Fields: fields, Cause: err}
		}
	}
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
		table.Models = plan.Models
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
