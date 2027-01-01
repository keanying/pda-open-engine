/**
 * [INPUT]: compute_test.go 的日流水、汇总到月的退款记录和授权范围。
 * [OUTPUT]: 验证按月对账、按年汇总、固定和动态筛选。拦截向下拆分并保留原口径。
 * [POS]: 在 SQLite 运行共同计划。真实 DATE 与 DECIMAL 由 StarRocks 联调再次核对。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCalendarGrain(t *testing.T) {
	w, c, u, plan := scene(t)
	if _, err := w.db.Exec(`UPDATE refund SET ref_date='2026-07';
    INSERT INTO payment VALUES('A','2026-08-10','web','U1',1500,'ok');
    INSERT INTO refund VALUES('A','2026-08',800);`); err != nil {
		t.Fatal(err)
	}
	date := plan.Concepts["date"]
	date.Bindings[0].Grain = "day"
	date.Bindings[1].Grain = "month"
	// 未参与本次计算的更粗来源不能压低可查询粒度。
	date.Bindings = append(date.Bindings, Binding{Model: "hidden", Field: "dt", Space: "ISO", Grain: "year"})
	plan.Concepts["date"] = date
	run := func() []row {
		t.Helper()
		p, err := compile(c, u, plan)
		if err != nil {
			t.Fatal(err)
		}
		data, err := w.compute(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		return data.Rows
	}
	plan.Query.Periods = nil
	if rows := run(); len(rows) != 2 || rows[0]["date"] != "2026-07" || rows[0]["net"] != json.Number("27500") || rows[1]["net"] != json.Number("700") {
		t.Fatal(rows)
	}
	plan.Query.Where = map[string][]string{"date": {"2026-07"}}
	if rows := run(); len(rows) != 1 || rows[0]["paid"] != json.Number("30000") || rows[0]["buyers"] != json.Number("3") || rows[0]["net"] != json.Number("27500") {
		t.Fatal(rows)
	}
	plan.Query.Group = nil
	if rows := run(); len(rows) != 1 || rows[0]["net"] != json.Number("27500") {
		t.Fatal(rows)
	}
	plan.Query.Group = []string{"date"}
	plan.Query.Periods = map[string]string{"date": "year"}
	plan.Query.Where["date"] = []string{"2026"}
	if rows := run(); len(rows) != 1 || rows[0]["date"] != "2026" || rows[0]["net"] != json.Number("28200") || rows[0]["buyers"] != json.Number("3") {
		t.Fatal(rows)
	}
	plan.Query.Periods["date"] = "month"
	for _, v := range []string{"2026-07-22", "2026-13", "2026-7", "", "2026"} {
		plan.Query.Where["date"] = []string{v}
		_, err := compile(c, u, plan)
		if !errors.Is(err, invalidPeriodFilter) || errResponse(err)["code"] != 4002 {
			t.Fatalf("不应接受 %q %v", v, err)
		}
	}
	plan.Query.Where = nil
	plan.Query.Periods["date"] = "day"
	if _, err := compile(c, u, plan); err == nil || !strings.Contains(err.Error(), "按月") {
		t.Fatal(err)
	}
	plan.Query.Metrics = []string{"paid"}
	if rows := run(); len(rows) != 3 || rows[0]["date"] != "2026-07-01" {
		t.Fatal(rows)
	}
}

func TestCalendarLegacyAndValidation(t *testing.T) {
	w, c, u, plan := scene(t)
	plan.Query.Where = map[string][]string{"date": {"2026-07-02"}}
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	data, err := w.compute(context.Background(), p)
	if err != nil || len(data.Rows) != 1 || data.Rows[0]["net"] != json.Number("13000") {
		t.Fatal(data.Rows, err)
	}
	date := plan.Concepts["date"]
	date.Bindings[0].Grain = "day"
	if checkConcept(c, u, date) == nil {
		t.Fatal("不能遗漏部分时间来源")
	}
	date.Bindings[1].Grain = "week"
	if checkConcept(c, u, date) == nil {
		t.Fatal("不应支持未定义的周期")
	}
	store := plan.Concepts["store"]
	store.Bindings[0].Grain = "month"
	if checkConcept(c, u, store) == nil {
		t.Fatal("实体概念不应设置周期")
	}
}

// 不能先截出年份再让不存在的月份和日期混入汇总。筛选也须保留错误。
func TestCalendarRejectsInvalidSourceBeforeRollup(t *testing.T) {
	for _, sample := range []struct{ day, month string }{
		{"2026-02-29", "2026-02"}, {"2026-07-01", "2026-13"}, {"not-a-date", "2026-07"},
	} {
		w, c, u, plan := scene(t)
		if _, err := w.db.Exec("UPDATE payment SET dt=? WHERE store='A'", sample.day); err != nil {
			t.Fatal(err)
		}
		if _, err := w.db.Exec("UPDATE refund SET ref_date=?", sample.month); err != nil {
			t.Fatal(err)
		}
		concept := plan.Concepts["date"]
		concept.Bindings[0].Grain = "day"
		concept.Bindings[1].Grain = "month"
		plan.Concepts["date"] = concept
		plan.Query.Periods = map[string]string{"date": "year"}
		plan.Query.Where = map[string][]string{"date": {"2026"}}
		p, err := compile(c, u, plan)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.compute(context.Background(), p); err == nil || !strings.Contains(err.Error(), "时间来源") {
			t.Errorf("无效来源不应计入全年 %v %v", sample, err)
		}
	}
}
