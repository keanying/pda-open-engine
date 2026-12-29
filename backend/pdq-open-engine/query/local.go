/**
 * [INPUT]: shared/samples/pdq.json 只含前端同源的脱敏样例。go-sqlite3 在独立内存库中运行。
 * [OUTPUT]: localQuery 执行一条只读查询，按列序输出有界结果，取消时中断语句。
 * [POS]: PDQ 默认执行端。真实库连接与开发脚本均无法进入该进程内的查询连接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package query

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/shared/samples"
	sqlite "github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type sample struct {
	Fields [][]string
	Rows   [][]string
}

func loadSample(conn *sqlite.Conn, name string, t sample) error {
	var defs []string
	numeric := make([]bool, len(t.Fields))
	for i, f := range t.Fields {
		if len(f) < 3 {
			return errors.New("样例字段定义不完整")
		}
		numeric[i] = strings.Contains(f[2], "INT") || strings.HasPrefix(f[2], "DECIMAL")
		kind := " TEXT"
		if numeric[i] {
			kind = " NUMERIC"
		}
		defs = append(defs, f[0]+kind)
	}
	// 名称与列定义只来自编译期固定资源。所有行值都使用参数绑定。
	if err := conn.Exec("CREATE TABLE " + name + " (" + strings.Join(defs, ",") + ")"); err != nil {
		return err
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(t.Fields)), ",")
	insert, _, err := conn.Prepare("INSERT INTO " + name + " VALUES (" + marks + ")")
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, row := range t.Rows {
		if len(row) != len(t.Fields) {
			return errors.New("样例行与列不一致")
		}
		for i, v := range row {
			switch {
			case v == "" || v == "—":
				err = insert.BindNull(i + 1)
			case numeric[i]:
				n, e := strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64)
				if e != nil {
					return e
				}
				err = insert.BindFloat(i+1, n)
			default:
				err = insert.BindText(i+1, v)
			}
			if err != nil {
				return err
			}
		}
		if err = insert.Exec(); err != nil {
			return err
		}
	}
	return nil
}

func protect(conn *sqlite.Conn, tables map[string]sample) error {
	if err := conn.Exec("PRAGMA query_only=ON; PRAGMA trusted_schema=OFF; PRAGMA temp_store=MEMORY;"); err != nil {
		return err
	}
	conn.HardHeapLimit(32 << 20)
	conn.Limit(sqlite.LIMIT_LENGTH, 1<<20)
	conn.Limit(sqlite.LIMIT_ATTACHED, 0)
	conn.Limit(sqlite.LIMIT_COLUMN, execution.MaxColumns)
	conn.Limit(sqlite.LIMIT_COMPOUND_SELECT, 32)
	conn.Limit(sqlite.LIMIT_EXPR_DEPTH, 100)
	conn.Limit(sqlite.LIMIT_VDBE_OP, 100000)
	conn.Limit(sqlite.LIMIT_LIKE_PATTERN_LENGTH, 2048)
	conn.Limit(sqlite.LIMIT_VARIABLE_NUMBER, 0)
	return conn.SetAuthorizer(func(op sqlite.AuthorizerActionCode, table, field, schema, _ string) sqlite.AuthorizerReturnCode {
		switch op {
		case sqlite.AUTH_SELECT, sqlite.AUTH_RECURSIVE:
			return sqlite.AUTH_OK
		case sqlite.AUTH_READ:
			if _, ok := tables[table]; ok && (schema == "main" || schema == "") {
				return sqlite.AUTH_OK
			}
		case sqlite.AUTH_FUNCTION:
			switch strings.ToLower(field) {
			case "abs", "avg", "cast", "ceil", "ceiling", "char", "coalesce", "count", "date", "datetime", "dense_rank", "first_value", "floor", "group_concat", "hex", "ifnull", "iif", "instr", "julianday", "lag", "last_value", "lead", "length", "like", "lower", "ltrim", "max", "min", "nullif", "rank", "replace", "round", "row_number", "rtrim", "strftime", "substr", "substring", "sum", "time", "total", "trim", "typeof", "unixepoch", "upper":
				return sqlite.AUTH_OK
			}
		}
		return sqlite.AUTH_DENY
	})
}

func localQuery(ctx context.Context, sql string, maxRows int) (*execution.Table, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := sqlite.OpenContext(ctx, ":memory:")
	if err != nil {
		return nil, errors.New("本地查询引擎初始化失败")
	}
	defer conn.Close()
	conn.SetInterrupt(ctx)
	var tables map[string]sample
	if err = json.Unmarshal(samples.PDQ, &tables); err != nil {
		return nil, errors.New("查询样例不可用")
	}
	for name, t := range tables {
		if err = loadSample(conn, name, t); err != nil {
			return nil, fmt.Errorf("无法载入样例 %s", name)
		}
	}
	if err = protect(conn, tables); err != nil {
		return nil, errors.New("无法启用只读限制")
	}
	stmt, tail, err := conn.Prepare(sql)
	if err != nil {
		return nil, fmt.Errorf("本地只读查询未通过，请检查表名、字段和语法（%w）", err)
	}
	if stmt == nil {
		return nil, errors.New("没有可执行的查询")
	}
	defer stmt.Close()
	if !stmt.ReadOnly() || strings.TrimSpace(tail) != "" || stmt.BindCount() != 0 {
		return nil, errors.New("只允许单条无占位符的只读查询")
	}
	columns := make([]string, stmt.ColumnCount())
	for i := range columns {
		columns[i] = stmt.ColumnName(i)
	}
	table, err := execution.NewTable(columns)
	if err != nil {
		return nil, err
	}
	for stmt.Step() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		row := make([]any, len(columns))
		for i := range row {
			if stmt.ColumnType(i) != sqlite.NULL {
				row[i] = stmt.ColumnText(i)
			}
		}
		if err = table.Append(row, maxRows); err != nil {
			return nil, err
		}
		if table.Truncated {
			break
		}
	}
	if err = stmt.Err(); err != nil {
		return nil, fmt.Errorf("本地查询中断（%w）", err)
	}
	return table, nil
}
