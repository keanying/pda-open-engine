/**
 * [INPUT]: 普通 API 的标签编码、分组、时间周期和确认的概念版本。
 * [OUTPUT]: 冻结 PDT 依赖。调用时先将维度参数下推到各来源，再按返回契约裁列。
 * [POS]: 复用指标计划的粒度、权限、口径与数值计算，不读取浏览器样本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

func (r request) prepareTags(d *endpointDefinition, inspect, probe bool) ([]endpoint.Field, error) {
	spec := &d.Spec
	src := spec.Source
	var p compiled
	var err error
	if d.Tags == nil {
		p, err = r.resolve(Query{Metrics: src.Tags, Group: src.Dimensions, Concepts: src.Concepts, Periods: src.Periods})
	} else {
		p, err = r.currentPlan(r.Context(), r.user, *d.Tags)
	}
	if err != nil {
		return nil, err
	}
	if _, err := tagFilters(p, spec.Params, nil); err != nil {
		return nil, err
	}
	d.Tags = &p.Plan
	var columns []endpoint.Field
	for _, key := range src.Dimensions {
		columns = append(columns, endpoint.Field{Name: key, From: "分组"})
	}
	for _, key := range src.Tags {
		columns = append(columns, endpoint.Field{Name: key, From: "标签"})
	}
	if inspect {
		return columns, nil
	}
	fields, err := endpoint.Select(spec.Fields, columns)
	if err != nil {
		return nil, endpointError(err)
	}
	for _, key := range src.Dimensions {
		if !slices.ContainsFunc(fields, func(f endpoint.Field) bool { return f.Name == key }) {
			return nil, errors.New("返回列须保留全部分组字段")
		}
	}
	if len(fields) == len(src.Dimensions) {
		return nil, errors.New("请至少返回一个标签")
	}
	spec.Fields = fields
	if probe {
		_, err = r.run(r.Context(), p)
	}
	return fields, err
}

// 每个来源按同一组分组键过滤。用共同周期校验日期范围的两个端点。
func tagFilters(p compiled, params []endpoint.Param, args endpoint.Args) (endpoint.Filter, error) {
	return endpoint.BindFilter(params, args, func(field string, values []any) error {
		if !slices.Contains(p.Query.Group, field) {
			return errors.New("标签参数只能映射到已选分组字段")
		}
		layout := periodLayout(p.groupPeriod(field))
		for _, v := range values {
			text := fmt.Sprint(v)
			if len(text) > maxFilterBytes {
				return errors.New("筛选值超过 512 字节")
			}
			if layout != "" {
				if _, err := time.Parse(layout, text); err != nil {
					return fmt.Errorf("%s 的时间筛选值无效，格式如 %s", field, layout)
				}
			}
		}
		return nil
	})
}

func (r request) runTags(d endpointDefinition, in endpoint.Input) row {
	if d.Tags == nil {
		return endpointFailure(unavailable)
	}
	spec := d.Spec
	p, err := r.currentPlan(r.Context(), r.user, *d.Tags)
	if err != nil {
		return endpointFailure(err)
	}
	p.dynamic, err = tagFilters(p, spec.Params, in.Values)
	if err != nil {
		return envelope(4002, err.Error())
	}
	data, err := r.run(r.Context(), p)
	if err != nil {
		return endpointFailure(err)
	}
	for i, item := range data.Rows {
		projected := row{}
		for _, field := range spec.Fields {
			projected[field.Name] = item[field.Name]
		}
		data.Rows[i] = projected
	}
	if !spec.Paging {
		in.Page, in.Size = 1, maxGroups
	}
	out := response(data, in.Page, in.Size, nil)
	if !spec.Paging {
		delete(out, "page")
		delete(out, "pageSize")
	}
	delete(out, "units")
	delete(out, "asOf")
	return out
}
