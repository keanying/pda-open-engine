/**
 * [INPUT]: 按请求创建空内存库。仅从服务实例显式提供的表加载授权行。
 * [OUTPUT]: localQuery 按 SQLite 读操作校验模型和字段。记录已校验的来源。缺权只完成语法检查，返回目录中的申请目标。
 * [POS]: PDQ 默认执行端。真实库连接与开发脚本均无法进入该进程内的查询连接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package query

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	sqlite "github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/embed"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
)

type localTable struct {
	Fields [][]string
	Rows   [][]string
}

func loadLocalTable(conn *sqlite.Conn, name string, t localTable, access auth.DataAccess) error {
	var defs []string
	numeric := make([]bool, len(t.Fields))
	for i, f := range t.Fields {
		if len(f) < 3 {
			return errors.New("字段定义不完整")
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
	if !access.Model(name) {
		return nil
	}
	rule, limited := access.Rows[name]
	column := -1
	if limited {
		column = slices.IndexFunc(t.Fields, func(f []string) bool { return f[0] == rule.Field })
		if column < 0 {
			return errors.New("行权限字段无效")
		}
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(t.Fields)), ",")
	insert, _, err := conn.Prepare("INSERT INTO " + name + " VALUES (" + marks + ")")
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, row := range t.Rows {
		if len(row) != len(t.Fields) {
			return errors.New("行与列不一致")
		}
		if limited && !slices.Contains(rule.Values, row[column]) {
			continue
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

type localAccess struct {
	auth.MissingAccess
	models []string
}

func protect(conn *sqlite.Conn, tables map[string]localTable, access auth.DataAccess, observed *localAccess) error {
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
			if meta, ok := tables[table]; ok && (schema == "main" || schema == "") {
				if !access.Field(table, field) {
					// SQLite 的隐式 ROWID 不在授权目录。COUNT(*) 的空列名代表整表计数。
					if field != "" && !slices.ContainsFunc(meta.Fields, func(f []string) bool { return f[0] == field }) {
						return sqlite.AUTH_DENY
					}
					denied := &observed.MissingAccess
					if denied.Asset == "" {
						denied.Asset, denied.Kind = table, "model"
						if access.Model(table) {
							denied.Kind = "field"
						}
					}
					if field != "" && denied.Asset == table && !slices.Contains(denied.Fields, field) {
						denied.Fields = append(denied.Fields, field)
					}
					// 不读取列值。让 SQLite 继续核对后续字段和语法，拒绝的语句不进入 Step。
					return sqlite.AUTH_IGNORE
				}
				if !slices.Contains(observed.models, table) {
					observed.models = append(observed.models, table)
				}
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

func (s *Service) localQuery(ctx context.Context, access auth.DataAccess, sql string, maxRows int) (*execution.Table, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := sqlite.OpenContext(ctx, ":memory:")
	if err != nil {
		return nil, errors.New("本地查询引擎初始化失败")
	}
	defer conn.Close()
	conn.SetInterrupt(ctx)
	for name, t := range s.tables {
		if err = loadLocalTable(conn, name, t, access); err != nil {
			return nil, fmt.Errorf("无法载入本地表 %s", name)
		}
	}
	var observed localAccess
	if err = protect(conn, s.tables, access, &observed); err != nil {
		return nil, errors.New("无法启用只读限制")
	}
	stmt, tail, err := conn.Prepare(sql)
	if err != nil {
		if len(s.tables) == 0 && strings.Contains(err.Error(), "no such table") {
			return nil, errors.New("本地只读引擎未接入业务表。请使用无表查询，或联系管理员配置当前环境的 StarRocks 或 DLC")
		}
		return nil, fmt.Errorf("本地只读查询未通过，请检查表名、字段和语法（%w）", err)
	}
	if stmt == nil {
		return nil, errors.New("没有可执行的查询")
	}
	defer stmt.Close()
	if !stmt.ReadOnly() || strings.TrimSpace(tail) != "" || stmt.BindCount() != 0 {
		return nil, errors.New("只允许单条无占位符的只读查询")
	}
	if observed.Asset != "" {
		observed.Cause = errors.New("无权查询该模型或字段，请联系平台管理员授权")
		return nil, &observed.MissingAccess
	}
	columns := make([]string, stmt.ColumnCount())
	for i := range columns {
		columns[i] = stmt.ColumnName(i)
	}
	table, err := execution.NewTable(columns)
	if err != nil {
		return nil, err
	}
	table.Models = observed.models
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
