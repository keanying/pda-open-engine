/**
 * [INPUT]: 环境内的 StarRocks 物理表、PDS 行列授权和 store 的模型版本。
 * [OUTPUT]: 枚举可采集模型，预览最多 20 行，按结构指纹确认业务域和数据域。
 * [POS]: PDT 只在已有授权上登记物理表。PDQ 和 PDD 复用相同查询编译器与源表编码。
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
	"unicode"
	"unicode/utf8"

	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
)

var staleModel = errors.New("来源字段已变化，请同步模型并复核标签口径")

type modelColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Comment  string `json:"comment,omitempty"`
}

type physicalModel struct {
	Business string        `json:"business"`
	Domain   string        `json:"domain"`
	Columns  []modelColumn `json:"columns"`
}

type modelEntry struct {
	physicalModel
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Level       string   `json:"level"`
	Owner       string   `json:"owner,omitempty"`
	Revision    int64    `json:"revision"`
	Updated     int64    `json:"updated,omitempty"`
	Status      string   `json:"status"`
	Editable    bool     `json:"editable"`
	Stamp       string   `json:"stamp,omitempty"`
	Differences []string `json:"differences,omitempty"`
}

// 名单和库名只取自当前环境。按物理名称精确匹配，列的显示顺序沿用 PDS。
func (w warehouse) columns(ctx context.Context, codes []string) (map[string]map[string]modelColumn, error) {
	if w.db == nil || w.local {
		return nil, unavailable
	}
	out := make(map[string]map[string]modelColumn)
	for chunk := range slices.Chunk(codes, 100) {
		args := []any{w.name}
		for _, code := range chunk {
			if !identifier.MatchString(code) || strings.EqualFold(code, "src_opr_pdt_result_f") {
				return nil, denied
			}
			args = append(args, code)
		}
		query := `SELECT c.TABLE_NAME,c.COLUMN_NAME,c.COLUMN_TYPE,c.IS_NULLABLE,COALESCE(c.COLUMN_COMMENT,'')
FROM information_schema.columns c JOIN information_schema.tables t
ON t.TABLE_SCHEMA=c.TABLE_SCHEMA AND t.TABLE_NAME=c.TABLE_NAME
WHERE t.TABLE_TYPE='BASE TABLE' AND c.TABLE_SCHEMA=? AND c.TABLE_NAME IN (` + strings.Repeat("?,", len(chunk)-1) + "?)"
		rows, err := w.db.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, unavailable
		}
		for rows.Next() {
			var code, nullable string
			var col modelColumn
			if rows.Scan(&code, &col.Name, &col.Type, &nullable, &col.Comment) != nil {
				rows.Close()
				return nil, unavailable
			}
			if out[code] == nil {
				out[code] = make(map[string]modelColumn)
			}
			col.Nullable = nullable == "YES"
			col.Type = strings.ToUpper(strings.ReplaceAll(col.Type, " ", ""))
			out[code][col.Name] = col
		}
		if rows.Close() != nil || rows.Err() != nil {
			return nil, unavailable
		}
	}
	return out, nil
}

func projectModel(scope endpoint.Model, latest map[string]modelColumn, old physicalModel, registered bool) modelEntry {
	item := modelEntry{physicalModel: physicalModel{Business: old.Business, Domain: old.Domain, Columns: []modelColumn{}}, Status: "available"}
	previous := make(map[string]modelColumn)
	for _, c := range old.Columns {
		previous[c.Name] = c
	}
	for _, key := range scope.Fields {
		c, ok := latest[key]
		if !ok {
			item.Differences = append(item.Differences, "缺少字段 "+key)
			continue
		}
		item.Columns = append(item.Columns, c)
		if !registered {
			continue
		}
		if prior, ok := previous[key]; !ok {
			item.Differences = append(item.Differences, "新增字段 "+key)
		} else if prior.Type != c.Type {
			item.Differences = append(item.Differences, key+" · "+prior.Type+" → "+c.Type)
		} else if prior != c {
			item.Differences = append(item.Differences, key+" · 字段属性变化")
		}
	}
	switch {
	case len(item.Columns) != len(scope.Fields):
		item.Status = "missing"
	case len(item.Differences) > 0:
		item.Status = "changed"
	case registered:
		item.Status = "registered"
	}
	return item
}

func (r request) physicalModels(code string) ([]modelEntry, error) {
	if !r.user.HasFeature("query") {
		return nil, denied
	}
	if !r.catalog.StarRocks {
		return nil, unavailable
	}
	scope := r.endpointScope()
	if code != "" {
		if len(scope.Models[code].Fields) == 0 {
			return nil, denied
		}
		scope.Models = map[string]endpoint.Model{code: scope.Models[code]}
	}
	codes := slices.Sorted(maps.Keys(scope.Models))
	columns, err := withSlot(r.Context(), r.environment, func(ctx context.Context) (map[string]map[string]modelColumn, error) {
		return r.warehouse.columns(ctx, codes)
	})
	if err != nil {
		return nil, err
	}
	assets, err := r.list(r.Context(), "model", code)
	if err != nil {
		return nil, err
	}
	models := make(map[string]asset, len(assets))
	for _, a := range assets {
		models[a.Code] = a
	}
	out := make([]modelEntry, 0, len(codes))
	for _, k := range codes {
		a, exists := models[k]
		var old physicalModel
		if exists && json.Unmarshal(a.Body, &old) != nil {
			return nil, unavailable
		}
		allowed := scope.Models[k]
		item := projectModel(allowed, columns[k], old, exists)
		meta := r.catalog.Models[k]
		item.Code, item.Name, item.Level = k, meta.Name, meta.Level
		item.Owner, item.Revision, item.Updated = a.Owner, a.Revision, a.Created
		item.Editable = canEdit(r.user) && len(allowed.Fields) == len(meta.Fields) && item.Status != "missing" &&
			(!exists || a.Owner == r.user.ID || r.user.HasFeature("system"))
		raw, _ := json.Marshal(item.Columns)
		item.Stamp = digest(k + "\x00" + string(raw))
		out = append(out, item)
	}
	return out, nil
}

func models(r request) (any, error) {
	items, err := r.physicalModels("")
	return row{"models": items}, err
}

func titleOK(v string, limit int) bool {
	return v != "" && strings.TrimSpace(v) == v && utf8.RuneCountInString(v) <= limit && strings.IndexFunc(v, unicode.IsControl) < 0
}

func saveModel(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		JobRef
		Business string `json:"business"`
		Domain   string `json:"domain"`
		Stamp    string `json:"stamp"`
	}
	if err := r.decode(&in); err != nil || in.Code == "" {
		return nil, invalid
	}
	r.audit.Subject = in.Code
	if !titleOK(in.Business, 64) || !titleOK(in.Domain, 64) {
		return nil, errors.New("请填写业务域和数据域，每项最多 64 个字符")
	}
	items, err := r.physicalModels(in.Code)
	if err != nil {
		return nil, err
	}
	item := items[0]
	if item.Revision != in.Revision {
		return nil, conflict
	}
	if in.Stamp != item.Stamp || item.Status == "missing" {
		return nil, staleModel
	}
	if !item.Editable {
		return nil, denied
	}
	if item.Status == "registered" && in.Business == item.Business && in.Domain == item.Domain {
		return nil, errors.New("模型结构与归属未变化")
	}
	item.Business, item.Domain = in.Business, in.Domain
	return r.appendPlan(r.Context(), "model", in.Code, r.user.ID, in.Revision, item.physicalModel, r.user.HasFeature("system"), nil)
}

// 模型浏览只接收编码，采用与 PDQ 相同的行约束、排序和精确文本快照。
func previewModel(r request) (any, error) {
	var in struct {
		Code string `json:"code"`
	}
	if err := r.decode(&in); err != nil || in.Code == "" {
		return nil, invalid
	}
	r.audit.Subject = in.Code
	scope := r.endpointScope()
	if len(scope.Models[in.Code].Fields) == 0 {
		return nil, denied
	}
	if !r.catalog.StarRocks {
		return nil, unavailable
	}
	q, err := endpoint.CompileModel(in.Code, scope)
	if err != nil {
		return nil, endpointError(err)
	}
	a := Analysis{env: r.environment, scope: scope, viewer: r.user.ID}
	table, err := a.preview(r.Context(), q, 20)
	if err != nil {
		return nil, err
	}
	return row{"columns": table.Columns, "rows": table.Rows, "truncated": table.Truncated}, nil
}
