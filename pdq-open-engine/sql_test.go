/**
 * [INPUT]: PDQ Service、HTTP 内存请求及查询样例。
 * [OUTPUT]: 验证词表与路由、排版稳定性、原文保护和输入边界。
 * [POS]: 仅连接测试路由，不访问数据源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdq

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSQLCatalog(t *testing.T) {
	mux := http.NewServeMux()
	Service().Register(mux, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/sql/catalog", nil))
	var terms []sqlTerm
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &terms) != nil {
		t.Fatal(rec.Body.String())
	}
	names := map[string]string{}
	for _, term := range terms {
		if term.Name == "" || term.Description == "" || names[term.Name] != "" {
			t.Errorf("无效词条 %+v", term)
		}
		if term.Kind == "function" && !strings.HasPrefix(term.Signature, term.Name+"(") {
			t.Errorf("缺少签名 %+v", term)
		}
		names[term.Name] = term.Kind
	}
	for _, name := range []string{"SELECT", "GROUP BY", "ORDER BY", "LEFT JOIN"} {
		if names[name] != "keyword" {
			t.Errorf("缺少关键词 %s", name)
		}
	}
	for _, name := range []string{"COUNT", "SUM", "AVG", "ROW_NUMBER", "DATE_FORMAT"} {
		if names[name] != "function" {
			t.Errorf("缺少函数 %s", name)
		}
	}
}

func TestFormatSQL(t *testing.T) {
	cases := []struct{ sql, want string }{
		{"select store_id,count(order_id) as order_cnt from dwd_order_detail group by store_id",
			"SELECT\n  store_id,\n  COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nGROUP BY store_id"},
		{"select distinct a.id,round(sum(a.amt),2) as total from orders a left join stores s on a.id=s.id where amt between -2 and 1e+2 and flag in (1,2) order by total desc limit 9;",
			"SELECT DISTINCT\n  a.id,\n  ROUND(SUM(a.amt), 2) AS total\nFROM orders a\nLEFT JOIN stores s\n  ON a.id = s.id\nWHERE amt BETWEEN -2 AND 1e+2\n  AND flag IN (1, 2)\nORDER BY total DESC\nLIMIT 9;"},
		{"with t as (select id from orders) select * from t where id in (select id from shops)",
			"WITH t AS (\n  SELECT\n    id\n  FROM orders\n)\nSELECT\n  *\nFROM t\nWHERE id IN (\n  SELECT\n    id\n  FROM shops\n)"},
		{"-- select *\nselect 'a  b''--,from', \"A,B\", `id` from t where name=:user.name and day=${day}",
			"-- select *\nSELECT\n  'a  b''--,from',\n  \"A,B\",\n  `id`\nFROM t\nWHERE name = :user.name\n  AND day = ${day}"},
		{"select count(*) as c, -- 注释\nsum(amount) from t;select row_number() over(partition by k order by d) as n from t",
			"SELECT\n  COUNT(*) AS c, -- 注释\n  SUM(amount)\nFROM t;\nSELECT\n  ROW_NUMBER() OVER (PARTITION BY k ORDER BY d) AS n\nFROM t"},
		{"select 名称,price*-0.25,custom_fn(a,b) /* x, y */ from 订单 where x=1- -2",
			"SELECT\n  名称,\n  price * -0.25,\n  custom_fn(a, b) /* x, y */\nFROM 订单\nWHERE x = 1 - -2"},
		{"select left(name,2),right(name,1) from shops s left join city c on c.id=s.city_id and c.open=1",
			"SELECT\n  LEFT(name, 2),\n  RIGHT(name, 1)\nFROM shops s\nLEFT JOIN city c\n  ON c.id = s.city_id\n  AND c.open = 1"},
		{"select /*+ SET_VAR(query_timeout = 10) */ ((amt+10)*-2) as value from orders where id in (:items[].storeId)",
			"SELECT /*+ SET_VAR(query_timeout = 10) */\n  ((amt + 10) * -2) AS value\nFROM orders\nWHERE id IN (:items[].storeId)"},
	}
	for _, c := range cases {
		got, err := formatSQL(c.sql)
		if err != nil || got != c.want {
			t.Errorf("%s\n得到 %q，错误 %v\n期望 %q", c.sql, got, err, c.want)
		}
		again, err := formatSQL(got)
		if err != nil || again != got {
			t.Errorf("再次格式化改变内容 %q", again)
		}
	}
}

func TestFormatEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	Service().Register(mux, nil)
	for _, tt := range []struct {
		method, body string
		status       int
	}{
		{"POST", `{"sql":"select count(*) from t"}`, 200},
		{"POST", "not JSON", 400}, {"POST", `{"sql":"   "}`, 400},
		{"POST", `{"sql":"select 'abc"}`, 422}, {"POST", `{"sql":"select (1"}`, 422},
		{"POST", `{"sql":"select 1)"}`, 422}, {"POST", `{"sql":"/* select"}`, 422},
		{"POST", `{"sql":"select #{missing"}`, 422},
		{"POST", `{"sql":"` + strings.Repeat("(", 65) + strings.Repeat(")", 65) + `"}`, 422},
		{"POST", strings.Repeat(" ", (1<<20)+1), 413}, {"GET", "", 405},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tt.method, "/sql/format", strings.NewReader(tt.body)))
		if rec.Code != tt.status {
			t.Errorf("状态码 %d，期望 %d", rec.Code, tt.status)
		}
		if rec.Code == 200 {
			var data map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil || data["sql"] != "SELECT\n  COUNT(*)\nFROM t" {
				t.Error(rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Error("编辑内容不可缓存")
			}
		}
	}
}
