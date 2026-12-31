/**
 * [INPUT]: PDT 正在编辑的层级、已核实的概念版本、来源字段及 PDS 行范围。
 * [OUTPUT]: 按连线统计空码、归属冲突、相邻关系缺口和可见行数。不返回实际取值。
 * [POS]: 画布只读检查。复用指标读取快照、映射和执行额度，不登记版本，不修改批次。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"strings"

	"pda-open-engine/backend/common-open-engine/auth"
)

type edgeReport struct {
	From           string `json:"from"`
	To             string `json:"to"`
	Rows           int64  `json:"rows"`
	Children       int64  `json:"children"`
	Parents        int64  `json:"parents"`
	EmptyRows      int64  `json:"emptyRows"`
	InvalidParents int64  `json:"invalidParents"`
	MissingNext    int64  `json:"missingNext"`
}

// 仅归并对照表，不读取指标事实。先按下级去重，再和紧邻的上级表对齐。
func (w sourceView) inspectEdge(ctx context.Context, p compiled, lower, upper Level) (edgeReport, error) {
	report := edgeReport{From: lower.Code, To: upper.Code}
	var args []any
	from := " FROM (" + w.mappingSQL(p, lower.Via, true, &args) + ") lo"
	const validChild = "lo.raw_key IS NOT NULL AND TRIM(lo.raw_key) <> ''"
	const validParent = "lo.bad_key = 0 AND lo.standard_key IS NOT NULL AND TRIM(lo.standard_key) <> ''"
	const valid = validChild + " AND " + validParent
	fields := []string{
		"COALESCE(SUM(lo.source_rows),0)",
		"COUNT(CASE WHEN " + validChild + " THEN 1 END)",
		"COUNT(DISTINCT CASE WHEN " + valid + " THEN lo.standard_key END)",
		"COALESCE(SUM(CASE WHEN " + validChild + " THEN 0 ELSE lo.source_rows END),0)",
		"COUNT(CASE WHEN " + validChild + " AND NOT (" + validParent + ") THEN 1 END)",
	}
	missing := "0"
	if upper.Via != nil {
		from += " LEFT JOIN (" + w.mappingSQL(p, upper.Via, true, &args) + ") hi ON lo.standard_key=hi.raw_key"
		missing = "COUNT(CASE WHEN " + valid + " AND hi.raw_key IS NULL THEN 1 END)"
	}
	query := "SELECT " + strings.Join(append(fields, missing), ",") + from
	err := w.reader.QueryRowContext(ctx, query, args...).Scan(&report.Rows, &report.Children, &report.Parents, &report.EmptyRows, &report.InvalidParents, &report.MissingNext)
	if err != nil {
		return report, unavailable
	}
	return report, nil
}

func inspectHierarchy(r request) (any, error) {
	if !canEdit(r.user) {
		return nil, denied
	}
	var in struct {
		Definition Hierarchy `json:"definition"`
	}
	if err := r.decode(&in); err != nil {
		return nil, err
	}
	h := in.Definition
	r.audit.Subject = h.Code
	if h.Disabled {
		return nil, staleHierarchy
	}
	if err := r.loadLevels(r.Context(), r.user, h, map[string]Concept{}); err != nil {
		return nil, err
	}
	p := compiled{scope: map[string]auth.RowScope{}}
	for _, l := range h.Levels[:len(h.Levels)-1] {
		if err := p.addScope(r.catalog, r.user, l.Via.Model); err != nil {
			return nil, err
		}
	}
	return withSlot(r.Context(), r.environment, func(ctx context.Context) (row, error) {
		return withSource(ctx, r.warehouse, func(s sourceView) (row, error) {
			edges := make([]edgeReport, 0, len(h.Levels)-1)
			for i, lower := range h.Levels[:len(h.Levels)-1] {
				item, err := s.inspectEdge(ctx, p, lower, h.Levels[i+1])
				if err != nil {
					return nil, err
				}
				edges = append(edges, item)
			}
			return row{"edges": edges}, nil
		})
	})
}
