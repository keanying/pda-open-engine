/**
 * [INPUT]: 固定业务日、时间表达式、数字、布尔值和文本槽位。
 * [OUTPUT]: 验证闰月、覆盖顺序、日志范围和 SQL 值边界。
 * [POS]: 两个模块共用的参数回归。测试不依赖系统时区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"strings"
	"testing"
	"time"
)

func TestRunParameters(t *testing.T) {
	now := time.Date(2024, 3, 31, 8, 7, 0, 0, time.UTC)
	vars, err := ResolveParameters(now, []Parameter{{Name: "d", Type: "date", Relative: true, Unit: "month", Value: "T-1", Format: "yyyyMMdd"}, {Name: "batch", Type: "expression", Value: "$[yyyy-MM-dd-1]"}, {Name: "n", Type: "number", Value: "1"}, {Name: "status", Type: "string", Value: "SUCCESS"}}, []Parameter{{Name: "n", Type: "number", Value: "2"}})
	if err != nil || vars.Dates() != "batch=2024-03-30 · d=20240229" {
		t.Fatal(err, vars.Dates())
	}
	sql, err := vars.BindSQL("SELECT '${d}', ${batch}, ${n}, ${status}")
	if err != nil || sql != "SELECT '20240229', '2024-03-30', 2, 'SUCCESS'" {
		t.Fatal(sql, err)
	}
	vars["bad"] = variable{value: "a';delete"}
	vars["large"] = variable{value: strings.Repeat("v", 1024)}
	for _, q := range []string{"SELECT '${wrong}'", "SELECT '${bad}'", "SELECT ${a-b}", "SELECT `a${status}`", "SELECT '" + strings.Repeat("${large}", 1024) + "'"} {
		if _, err := vars.BindSQL(q); err == nil {
			t.Fatal("未拒绝无效槽位或过长结果")
		}
	}
	for _, values := range [][]Parameter{{{Name: "n"}, {Name: "n"}}, {{Name: "n", Type: "number", Value: "x"}}, {{Name: "d", Type: "date", Value: "2025-02-29"}}, {{Name: "s", Type: "string", Value: []int{2}}}} {
		if _, err := ResolveParameters(now, values); err == nil {
			t.Fatal(values)
		}
	}
}
