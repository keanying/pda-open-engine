/**
 * [INPUT]: statement.go 的分组查询、来源日期、编码和层级校验结果、已校验计划、环境物理库和 PDS 行范围。
 * [OUTPUT]: 执行前复核登记的字段类型。同一离线快照内按事实来源下推过滤与聚合，合并完整键，区分缺行与空值，用有理数计算衍生指标，输出时统一舍入。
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

// 一次计算的所有来源共用读取入口。离线库在首条 SELECT 锁定快照。
// StarRocks 仍逐条执行聚合，不能套用 SQLite 的多语句读事务。
type sourceView struct {
	warehouse
	reader interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
		QueryRowContext(context.Context, string, ...any) *sql.Row
	}
}

func withSource[T any](ctx context.Context, w warehouse, read func(sourceView) (T, error)) (T, error) {
	var zero T
	if w.db == nil {
		return zero, unavailable
	}
	if !w.local {
		return read(sourceView{w, w.db})
	}
	// 只读由打开来源时的 mode=ro 和 query_only 保证。避免在复用连接上切换 PRAGMA。
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return zero, unavailable
	}
	defer tx.Rollback()
	return read(sourceView{w, tx})
}

type row map[string]any
type result struct {
	View   *viewInfo         `json:"-"`
	Layers map[string][]row  `json:"layers,omitempty"`
	Units  map[string]string `json:"units,omitempty"`
	Rows   []row             `json:"rows"`
	AsOf   int64             `json:"asOf"`
}

func quote(s string) string                   { return "`" + s + "`" }
func (w warehouse) table(table string) string { return quote(w.name) + "." + quote(table) }

func (w sourceView) read(ctx context.Context, p compiled, d Definition, groups map[string]row) error {
	text, args := w.statement(p, d)
	rows, err := w.reader.QueryContext(ctx, text, args...)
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
	var invalidKey sql.NullInt64
	var facts int64
	dest = append(dest, &invalidKey, &facts)
	var bytes int
	for rows.Next() {
		if rows.Scan(dest...) != nil {
			return unavailable
		}
		if invalidKey.Valid && invalidKey.Int64 == 2 {
			return fmt.Errorf("%s 的时间来源包含无效日期，请核对来源粒度和公历日期", d.Code)
		}
		if invalidKey.Valid && invalidKey.Int64 != 0 {
			return fmt.Errorf("%s 的本体编码为空、对照缺失或归属不唯一，请复核映射与行范围", d.Code)
		}
		keys := make([]any, len(p.Query.Group))
		for i, k := range p.Query.Group {
			if !cols[i].Valid {
				continue
			}
			s := cols[i].String
			if period := p.groupPeriod(k); period != "" {
				if _, err := time.Parse(periodLayout(period), s); err != nil {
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
			// 无分组时即使无明细也有一行。仅将真实存在的空值保留为 NULL。
			if facts == 0 {
				continue
			}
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
	if err := w.verifyModels(ctx, p); err != nil {
		return result{}, err
	}
	return withSource(ctx, w, func(s sourceView) (result, error) { return s.aggregate(ctx, p) })
}
func (w sourceView) aggregate(ctx context.Context, p compiled) (result, error) {
	groups := map[string]row{}
	out := result{Rows: []row{}, AsOf: time.Now().UnixMilli()}
	out.Units = map[string]string{}
	for _, code := range p.Query.Metrics {
		if unit := p.units[code]; unit != "" {
			out.Units[code] = unit
		}
	}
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
				// 其他指标可能引入独有的维度键，不能在两项均缺行时生成零值。
				_, left := r[f.Left]
				_, right := r[f.Right]
				if !left && !right {
					continue
				}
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
