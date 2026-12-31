/**
 * [INPUT]: 已校验计划、环境物理库和 PDS 行范围。
 * [OUTPUT]: 对每个事实来源下推过滤与聚合，合并完整键，用有理数计算衍生指标，输出时统一舍入。
 * [POS]: 所有在线查询及 PDG 刷新共用，禁止拼入用户 SQL 和参数值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type warehouse struct {
	db    *sql.DB
	name  string
	local bool
}
type row map[string]any
type result struct {
	Rows []row `json:"rows"`
	AsOf int64 `json:"asOf"`
}

func quote(s string) string                   { return "`" + s + "`" }
func (w warehouse) table(table string) string { return quote(w.name) + "." + quote(table) }

func (w warehouse) statement(p compiled, d Definition) (string, []any) {
	q := p.Query
	var args []any
	var clauses, keys []string
	for _, key := range q.Group {
		col := quote(d.Dimensions[key])
		if period := q.Periods[key]; period != "" {
			size := map[string]int{"day": 10, "month": 7, "year": 4}[period]
			col = fmt.Sprintf("SUBSTR(%s,1,%d)", col, size)
		}
		keys = append(keys, col)
	}
	add := func(field string, values []string) {
		clauses = append(clauses, quote(field)+" IN (?"+strings.Repeat(",?", len(values)-1)+")")
		for _, v := range values {
			args = append(args, v)
		}
	}
	if scope, ok := p.scope[d.Model]; ok {
		add(scope.Field, scope.Values)
	}
	for _, f := range d.Filters {
		clauses = append(clauses, quote(f.Field)+" "+f.Op+" ?")
		args = append(args, f.Value)
	}
	for _, k := range slices.Sorted(maps.Keys(q.Where)) {
		add(d.Dimensions[k], q.Where[k])
	}
	agg := d.Aggregate + "(" + quote(d.Field) + ")"
	if d.Aggregate == "COUNT_DISTINCT" {
		agg = "COUNT(DISTINCT " + quote(d.Field) + ")"
	}
	text := "SELECT " + strings.Join(append(slices.Clone(keys), agg), ",") + " FROM " + w.table(d.Model)
	if len(clauses) > 0 {
		text += " WHERE " + strings.Join(clauses, " AND ")
	}
	if len(keys) > 0 {
		text += " GROUP BY " + strings.Join(keys, ",")
	}
	return fmt.Sprintf("%s LIMIT %d", text, maxGroups+1), args
}

func (w warehouse) read(ctx context.Context, p compiled, d Definition, groups map[string]row) error {
	text, args := w.statement(p, d)
	rows, err := w.db.QueryContext(ctx, text, args...)
	if err != nil {
		log.Ctx(ctx).Warn().Str("metric", d.Code).Msg("指标来源读取失败")
		return unavailable
	}
	defer rows.Close()
	cols := make([]sql.NullString, len(p.Query.Group)+1)
	dest := make([]any, len(cols))
	for i := range cols {
		dest[i] = &cols[i]
	}
	var bytes int
	for rows.Next() {
		if rows.Scan(dest...) != nil {
			return unavailable
		}
		keys := make([]any, len(p.Query.Group))
		for i, k := range p.Query.Group {
			if !cols[i].Valid {
				continue
			}
			s := cols[i].String
			if period := p.Query.Periods[k]; period != "" {
				if _, err := time.Parse(map[string]string{"month": "2006-01", "day": "2006-01-02", "year": "2006"}[period], s); err != nil {
					return fmt.Errorf("%s 不是有效的日期分组", k)
				}
			}
			if len(s) > 1024 {
				return errors.New("维度值过长，请调整分组")
			}
			keys[i] = s
		}
		enc, _ := json.Marshal(keys)
		bytes += len(enc)
		if bytes > 4<<20 {
			return errors.New("结果过大，请缩小查询范围")
		}
		id := string(enc)
		r := groups[id]
		if r == nil {
			if len(groups) >= maxGroups {
				return errors.New("分组超过 10000 行，请增加筛选条件")
			}
			r = row{}
			for i, k := range p.Query.Group {
				r[k] = keys[i]
			}
			groups[id] = r
		}
		if _, exists := r[d.Code]; exists {
			return errors.New("来源返回重复分组键")
		}
		value := cols[len(keys)]
		if !value.Valid {
			r[d.Code] = nil
			continue
		}
		n := value.String
		if len(n) > 100 || !json.Valid([]byte(n)) || !strings.ContainsRune("-0123456789", rune(n[0])) {
			return errors.New("指标必须返回数值")
		}
		r[d.Code] = json.Number(n)
	}
	if rows.Err() != nil {
		return unavailable
	}
	return nil
}

// 只给缺少该来源行的加减项补零。空值与除零保持为空。
func calculate(r row, f *Formula) (*big.Rat, error) {
	get := func(name string) (*big.Rat, error) {
		value, exists := r[name]
		if !exists && f.ZeroMissing && (f.Op == "+" || f.Op == "-") {
			return new(big.Rat), nil
		}
		if value == nil {
			return nil, nil
		}
		if v, ok := value.(*big.Rat); ok {
			return v, nil
		}
		n, ok := new(big.Rat).SetString(value.(json.Number).String())
		if !ok || n.Num().BitLen() > 4096 || n.Denom().BitLen() > 4096 {
			return nil, errors.New("指标数值过大")
		}
		return n, nil
	}
	a, err := get(f.Left)
	if err != nil || a == nil {
		return nil, err
	}
	b, err := get(f.Right)
	if err != nil || b == nil {
		return nil, err
	}
	n := new(big.Rat)
	switch f.Op {
	case "+":
		n.Add(a, b)
	case "-":
		n.Sub(a, b)
	case "*":
		n.Mul(a, b)
	case "/":
		if b.Sign() == 0 {
			return nil, nil
		}
		n.Quo(a, b)
	}
	if n.Num().BitLen() > 4096 || n.Denom().BitLen() > 4096 {
		return nil, errors.New("组合公式超出可计算范围")
	}
	return n, nil
}

func outputNumber(value any) (any, error) {
	n, ok := value.(*big.Rat)
	if !ok {
		return value, nil
	}
	if n == nil {
		return nil, nil
	}
	str := strings.TrimRight(strings.TrimRight(n.FloatString(10), "0"), ".")
	if str == "-0" {
		str = "0"
	}
	if len(str) > 100 {
		return nil, errors.New("组合指标数值过大")
	}
	return json.Number(str), nil
}

func (w warehouse) compute(ctx context.Context, p compiled) (result, error) {
	if w.db == nil {
		return result{}, unavailable
	}
	groups := map[string]row{}
	out := result{Rows: []row{}, AsOf: time.Now().UnixMilli()}
	for _, code := range p.order {
		d := p.Definitions[code]
		if d.Formula == nil {
			if err := w.read(ctx, p, d, groups); err != nil {
				return result{}, err
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		if ctx.Err() != nil {
			return result{}, ctx.Err()
		}
		r := groups[id]
		for _, code := range p.order {
			if f := p.Definitions[code].Formula; f != nil {
				value, err := calculate(r, f)
				if err != nil {
					return result{}, err
				}
				r[code] = value
			}
		}
		ret := row{}
		for _, k := range p.Query.Group {
			ret[k] = r[k]
		}
		for _, k := range p.Query.Metrics {
			val, err := outputNumber(r[k])
			if err != nil {
				return result{}, err
			}
			ret[k] = val
		}
		out.Rows = append(out.Rows, ret)
	}
	return out, nil
}
