/**
 * [INPUT]: PDS 授权标签、模型采集版本、字段类型与指标草稿。
 * [OUTPUT]: 核验新标签权限，冻结字段、维度和条件列类型。执行前仅核对实际依赖。
 * [POS]: 只为本次试算扩充临时目录。正式标签和口径原子写入同一个版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// 只有已授予全部标签的开发人员可扩充目录。已有编码不允许改名或覆盖授权来源。
func (r *request) bindDefinition(d *Definition, previous Definition) error {
	if !identifier.MatchString(d.Code) || utf8.RuneCountInString(d.Description) > 500 {
		return invalid
	}
	if r.catalog.Tags[d.Code] == "" {
		if !r.catalog.StarRocks || !canEdit(r.user) || r.user.Data == nil || !r.user.Data.AllTags || previous.Code != "" || d.Name == "" {
			return denied
		}
		if !titleOK(d.Name, 80) {
			return errors.New("标签名称限 1 至 80 个字符，请去掉首尾空格")
		}
		if strings.EqualFold(d.Code, "__proto__") || d.Code == "constructor" || d.Code == "prototype" {
			return errors.New("请更换标签编码")
		}
		view := *r.environment
		view.catalog.Tags = maps.Clone(r.catalog.Tags)
		if view.catalog.Tags == nil {
			view.catalog.Tags = make(map[string]string)
		}
		view.catalog.Tags[d.Code] = d.Name
		r.environment = &view
	} else {
		if d.Name != "" && d.Name != previous.Name {
			return errors.New("标签编码已登记，请保留原名称")
		}
		d.Name = previous.Name
	}
	if err := checkDefinition(r.catalog, r.user, *d); err != nil {
		return err
	}
	if d.Formula != nil || !r.catalog.StarRocks {
		if d.ModelRevision != 0 || d.Schema != nil {
			return invalid
		}
		return nil
	}
	a, err := r.latest(r.Context(), "model", d.Model)
	if err != nil {
		return err
	}
	if d.ModelRevision != 0 && a.Revision != d.ModelRevision {
		return conflict
	}
	if a.Revision == 0 {
		// 配置预置的授权指标继续兼容现有来源。新增标签必须先完成模型登记。
		if d.Name != "" || d.Schema != nil {
			return errors.New("请先在模型管理中采集并划分这张表")
		}
		return nil
	}
	var model physicalModel
	if json.Unmarshal(a.Body, &model) != nil {
		return unavailable
	}
	schema, err := inputSchema(*d, model.Columns)
	if err != nil {
		return err
	}
	if d.Schema != nil && !maps.Equal(d.Schema, schema) {
		return staleModel
	}
	d.ModelRevision, d.Schema = a.Revision, schema
	return nil
}

func inputSchema(d Definition, columns []modelColumn) (map[string]string, error) {
	types := make(map[string]string, len(columns))
	for _, column := range columns {
		types[column.Name] = column.Type
	}
	keys := []string{d.Field}
	for _, v := range d.Dimensions {
		keys = append(keys, v)
	}
	for _, f := range d.Filters {
		keys = append(keys, f.Field)
	}
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if types[key] == "" {
			return nil, staleModel
		}
		out[key] = types[key]
	}
	kind, _, _ := strings.Cut(out[d.Field], "(")
	if d.Aggregate != "COUNT" && d.Aggregate != "COUNT_DISTINCT" &&
		!slices.Contains([]string{"TINYINT", "SMALLINT", "INT", "INTEGER", "BIGINT", "LARGEINT", "FLOAT", "DOUBLE", "DECIMAL", "DECIMALV2", "DECIMAL32", "DECIMAL64", "DECIMAL128", "DECIMAL256"}, kind) {
		return nil, errors.New("该字段不是数值，请改用计数或去重计数")
	}
	return out, nil
}

func (p compiled) modelCodes() []string {
	codes := map[string]bool{}
	for _, d := range p.Definitions {
		if d.ModelRevision > 0 {
			codes[d.Model] = true
		}
	}
	return slices.Sorted(maps.Keys(codes))
}

// 新增无关字段或调整分类不影响现有任务。已有批次的读取不需要重新访问明细。
func (w warehouse) verifyModels(ctx context.Context, p compiled) error {
	codes := p.modelCodes()
	if len(codes) == 0 {
		return nil
	}
	columns, err := w.columns(ctx, codes)
	if err != nil {
		return err
	}
	return checkSchema(p.Definitions, columns)
}

func checkSchema(definitions map[string]Definition, columns map[string]map[string]modelColumn) error {
	for _, d := range definitions {
		if d.ModelRevision == 0 {
			continue
		}
		if len(d.Schema) == 0 {
			return staleModel
		}
		for key, kind := range d.Schema {
			if kind == "" || columns[d.Model][key].Type != kind {
				return staleModel
			}
		}
	}
	return nil
}

func (r request) verifyModels(p compiled) error {
	if len(p.modelCodes()) == 0 {
		return nil
	}
	_, err := withSlot(r.Context(), r.environment, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, r.warehouse.verifyModels(ctx, p)
	})
	return err
}
