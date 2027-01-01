/**
 * [INPUT]: 普通 API 定义、当前环境数仓、调用账号的模型和行列权限。
 * [OUTPUT]: 排除平台分片表。构造授权来源，解析返回列。发布前核对实际列。调用时下推分页并保留精确数值。
 * [POS]: 复用指标环境的只读连接、执行限额和超时。查询失败不切换数据源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

var endpointReadError = errors.New("查询执行失败，请核对来源表、字段类型、分组和表达式")
var endpointTooLarge = errors.New("结果超过 10000 行或 4 MiB，请开启分页、减小页长或增加筛选")

type endpointDefinition struct {
	Spec endpoint.Spec `json:"spec"`
	Tags *Plan         `json:"tags,omitempty"`
}

func (r request) endpointScope() endpoint.Scope {
	scope := endpoint.Scope{Database: r.warehouse.name, Models: map[string]endpoint.Model{}}
	access := r.user.Data
	if access == nil || !r.user.HasFeature("query") {
		return scope
	}
	for model, meta := range r.catalog.Models {
		if !identifier.MatchString(model) || !access.Model(model) || strings.EqualFold(model, "src_opr_pdt_result_f") {
			continue
		}
		table := endpoint.Model{AllFields: meta.Fields}
		for _, field := range meta.Fields {
			if validField(r.catalog, r.user, model, field) {
				table.Fields = append(table.Fields, field)
			}
		}
		if len(table.Fields) == 0 {
			continue
		}
		if rule, filtered := access.Rows[model]; filtered {
			if !identifier.MatchString(rule.Field) || !slices.Contains(meta.Fields, rule.Field) || len(rule.Values) == 0 {
				continue
			}
			table.RowField, table.RowValues = rule.Field, rule.Values
		}
		scope.Models[model] = table
	}
	return scope
}

func endpointError(err error) error {
	if errors.Is(err, endpoint.ErrScope) {
		return denied
	}
	return err
}

// inspect 识别可选列，发布同时向数仓核对可执行性。授权永远按本次身份重新计算。
func (r request) prepareEndpoint(d *endpointDefinition, inspect, probe bool) ([]endpoint.Field, error) {
	if r.warehouse.db == nil {
		return nil, unavailable
	}
	spec := &d.Spec
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if spec.Source.Kind == "tag" {
		return r.prepareTags(d, inspect, probe)
	}
	q, err := endpoint.Compile(*spec, r.endpointScope(), nil)
	if err != nil {
		return nil, endpointError(err)
	}
	if inspect {
		return q.Columns, nil
	}
	fields, err := endpoint.Select(spec.Fields, q.Columns)
	if err != nil {
		return nil, endpointError(err)
	}
	spec.Fields = fields
	if probe {
		_, err = withSlot(r.Context(), r.environment, func(ctx context.Context) (bool, error) {
			rows, err := r.warehouse.db.QueryContext(ctx, q.PageSQL(fields, 0, 0), q.Args...)
			if err != nil {
				return false, endpointReadError
			}
			defer rows.Close()
			if rows.Next() || rows.Err() != nil {
				return false, endpointReadError
			}
			return true, nil
		})
	}
	return fields, err
}

func (r request) runEndpoint(d endpointDefinition, args endpoint.Args) row {
	spec := d.Spec
	in, problem := spec.Arguments(args)
	if problem != nil {
		return envelope(problem.Code, problem.Msg)
	}
	if spec.Source.Kind == "tag" {
		return r.runTags(d, in)
	}
	q, err := endpoint.Compile(spec, r.endpointScope(), in.Values)
	if err != nil {
		return endpointFailure(endpointError(err))
	}
	fields, err := endpoint.Select(spec.Fields, q.Columns)
	if err != nil {
		return endpointFailure(endpointError(err))
	}
	limit, offset := maxGroups+1, 0
	if spec.Paging {
		limit, offset = in.Size, (in.Page-1)*in.Size
	}
	out, err := withSlot(r.Context(), r.environment, func(ctx context.Context) (row, error) {
		return withSource(ctx, r.warehouse, func(w sourceView) (row, error) {
			return w.page(ctx, q, fields, offset, limit)
		})
	})
	if err != nil {
		return endpointFailure(err)
	}
	if spec.Paging {
		out["page"], out["pageSize"] = in.Page, in.Size
	}
	return out
}

func (w sourceView) page(ctx context.Context, q endpoint.Plan, fields []endpoint.Field, offset, limit int) (row, error) {
	rows, err := w.reader.QueryContext(ctx, q.PageSQL(fields, offset, limit), q.Args...)
	if err != nil {
		log.Ctx(ctx).Warn().Msg("普通 API 读取分析库失败")
		return nil, endpointReadError
	}
	defer rows.Close()
	types, err := rows.ColumnTypes()
	if err != nil || len(types) != len(fields)+1 {
		return nil, endpointReadError
	}
	data := []row{}
	total, bytes := 0, 0
	values := make([]any, len(fields))
	dest := make([]any, len(types))
	for i := range values {
		dest[i] = &values[i]
	}
	dest[len(values)] = &total
	for rows.Next() {
		if rows.Scan(dest...) != nil {
			return nil, endpointReadError
		}
		item := row{}
		for i, f := range fields {
			value, err := endpointValue(values[i], types[i].DatabaseTypeName())
			if err != nil {
				return nil, err
			}
			item[f.Name] = value
		}
		raw, err := json.Marshal(item)
		if err != nil {
			return nil, endpointReadError
		}
		bytes += len(raw)
		if bytes > 4<<20 || len(data) >= maxGroups {
			return nil, endpointTooLarge
		}
		data = append(data, item)
	}
	if rows.Err() != nil {
		return nil, endpointReadError
	}
	// 空页没有窗口计数，仅在越过末页时补查总数。
	if len(data) == 0 && offset > 0 {
		if err := w.reader.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+q.SQL+") AS api_count", q.Args...).Scan(&total); err != nil {
			return nil, endpointReadError
		}
	}
	out := envelope(0, "成功")
	if len(data) == 0 {
		out = envelope(3001, "查询结果为空")
	}
	out["data"], out["total"] = data, total
	return out, nil
}

func endpointValue(value any, column string) (any, error) {
	if value == nil {
		return nil, nil
	}
	if raw, ok := value.([]byte); ok {
		value = string(raw)
	}
	switch strings.TrimPrefix(strings.ToUpper(column), "UNSIGNED ") {
	case "TINYINT", "SMALLINT", "MEDIUMINT", "INT", "INTEGER", "BIGINT", "LARGEINT", "FLOAT", "DOUBLE", "DECIMAL", "NEWDECIMAL", "NUMERIC", "REAL":
		n := fmt.Sprint(value)
		if len(n) == 0 || !strings.ContainsRune("-0123456789", rune(n[0])) || !json.Valid([]byte(n)) {
			return nil, endpointReadError
		}
		return json.Number(n), nil
	}
	return value, nil
}

func endpointFailure(err error) row {
	switch {
	case errors.Is(err, denied), errors.Is(err, staleConcept), errors.Is(err, staleHierarchy), errors.Is(err, invalidPeriodFilter):
		return errResponse(err)
	case errors.Is(err, endpointTooLarge):
		return envelope(5001, endpointTooLarge.Error())
	default:
		return envelope(5001, endpointReadError.Error())
	}
}
