/**
 * [INPUT]: 售票、退款、买家与城市目标，覆盖无明细、空金额、退款冲正及不同聚合顺序。
 * [OUTPUT]: 检查表格与接口的数值精度、总计与分组口径、嵌套公式、目标层去重和各层行键。
 * [POS]: 复用 scene 和 geoScene。用独立结果核对真实 SQL 聚合，不改业务库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestTotalsDistinguishMissingAndNull(t *testing.T) {
	n := func(v string) any { return json.Number(v) }
	for _, tc := range []struct {
		name, sql                      string
		zero                           bool
		paid, refund, net, buyers, per any
	}{
		{"没有退款记录", "DELETE FROM refund", true, n("30000"), nil, n("30000"), n("3"), n("10000")},
		{"没有开启缺行补零", "DELETE FROM refund", false, n("30000"), nil, nil, n("3"), nil},
		{"有退款记录但金额全为空", "UPDATE refund SET cents=NULL", true, n("30000"), nil, nil, n("3"), nil},
		{"没有支付记录但有退款", "DELETE FROM payment", true, nil, n("2500"), n("-2500"), n("0"), nil},
		{"支付金额为空且有退款", "UPDATE payment SET cents=NULL", true, nil, n("2500"), nil, n("3"), nil},
		{"所有明细均为空", "DELETE FROM payment; DELETE FROM refund", true, nil, nil, nil, n("0"), nil},
		{"实付金额为零", "UPDATE payment SET cents=0", true, n("0"), n("2500"), n("-2500"), n("3"), n("-833.3333333333")},
		{"没有可去重的买家", "UPDATE payment SET buyer=NULL", true, n("30000"), n("2500"), n("27500"), n("0"), nil},
		{"仅有退款冲正", "UPDATE refund SET cents=-cents", true, n("30000"), n("-2500"), n("32500"), n("3"), n("10833.3333333333")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, c, u, s := scene(t)
			if _, err := w.db.Exec(tc.sql); err != nil {
				t.Fatal(err)
			}
			s.Query = Query{Metrics: []string{"net", "per", "paid", "buyers", "refund"}}
			s.Definitions["net"].Formula.ZeroMissing = tc.zero
			p, err := compile(c, u, s)
			if err != nil {
				t.Fatal(err)
			}
			r, err := w.compute(context.Background(), p)
			if err != nil || len(r.Rows) != 1 {
				t.Fatal(r, err)
			}
			for k, want := range (row{"paid": tc.paid, "refund": tc.refund, "net": tc.net, "buyers": tc.buyers, "per": tc.per}) {
				if got, ok := r.Rows[0][k]; !ok || got != want {
					t.Errorf("%s = %v，应为 %v", k, got, want)
				}
			}
		})
	}
}

func TestExactNumbersOnlyForWebTables(t *testing.T) {
	data := result{Rows: []row{
		{"key": "A", "amount": json.Number("100")},
		{"key": "B", "amount": json.Number("9007199254740993"), "average": json.Number("442342.2222222222"), "missing": nil},
	}}
	r := request{Request: httptest.NewRequest("POST", "/metrics/query", nil)}
	r.Header.Set("X-PDA-Metric-Numbers", "text")
	page := r.tableResponse(data, 2, 1, nil)
	rows := page["data"].([]row)
	if len(rows) != 1 || rows[0]["key"] != "B" || rows[0]["amount"] != "9007199254740993" || rows[0]["average"] != "442342.2222222222" || rows[0]["missing"] != nil || page["page"] != 2 || page["total"] != 2 {
		t.Fatal(page)
	}
	r.Header.Del("X-PDA-Metric-Numbers")
	for _, regular := range []row{r.tableResponse(data, 2, 1, nil), response(data, 2, 1, nil)} {
		if regular["data"].([]row)[0]["amount"] != json.Number("9007199254740993") {
			t.Fatal("默认接口应保留数字类型", regular)
		}
	}
}

func TestNoSyntheticGroupFromAnotherMetric(t *testing.T) {
	w, c, u, s := geoScene(t)
	if _, err := w.db.Exec("INSERT INTO region VALUES('E','遵义','贵州'); INSERT INTO target VALUES('遵义',7000)"); err != nil {
		t.Fatal(err)
	}
	s.Query.Metrics = []string{"net", "per", "goal"}
	p, err := compile(c, u, s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.rollup(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range b.Layers["city"] {
		if r["city"] == "遵义" {
			if r["net"] != nil || r["per"] != nil || r["goal"] != json.Number("7000") {
				t.Fatal("无支付和退款的城市不应虚构净支付", r)
			}
			return
		}
	}
	t.Fatal("城市目标独有的分组被过滤")
}
