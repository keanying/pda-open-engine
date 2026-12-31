/**
 * [INPUT]: 两个 SQLite 连接共用 WAL 来源。售票和归属在两次聚合之间提交变更。
 * [OUTPUT]: 证明一次读取内各层使用同一组数据。下一次查询可见新金额和归属。
 * [POS]: 用同步提交复现并发写入，无需依赖调度时机或睡眠。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/ncruces/go-sqlite3/driver"
	"pda-open-engine/shared/samples"
)

func TestOneOfflineSnapshotPerCalculation(t *testing.T) {
	ctx := context.Background()
	_, c, u, plan := geoScene(t)
	p, err := compile(c, u, plan)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "snapshot.db")
	db, err := driver.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("PRAGMA journal_mode=WAL;" + samples.GeographySQL); err != nil {
		t.Fatal(err)
	}
	w := warehouse{db, "main", true}
	value := func(data result, province string) any {
		for _, r := range data.Rows {
			if r["province"] == province {
				return r["net"]
			}
		}
		t.Fatal("缺少省份", province)
		return nil
	}
	_, err = withSource(ctx, w, func(s sourceView) (result, error) {
		byProvince := p.atLevel(2, nil)
		first, err := s.aggregate(ctx, byProvince)
		if err != nil {
			return result{}, err
		}
		if got := value(first, "贵州"); got != json.Number("27500") {
			t.Fatal(first)
		}
		// 另一个连接修正收入，并把景区 B 划到昆明。
		if _, err = db.Exec("UPDATE ticket SET cents=cents+100 WHERE poi='001';UPDATE region SET city='昆明',province='云南' WHERE scenic='B';INSERT INTO region VALUES ('E','贵阳','贵州')"); err != nil {
			return result{}, err
		}
		city, err := s.aggregate(ctx, p.atLevel(1, map[string]string{"province": "贵州"}))
		if err != nil {
			return result{}, err
		}
		if len(city.Rows) != 2 || city.Rows[1]["city"] != "贵阳" || city.Rows[1]["net"] != json.Number("20000") {
			t.Fatal("同一轮计算混入新数据", city)
		}
		report, err := s.inspectEdge(ctx, p, p.Hierarchy.Levels[0], p.Hierarchy.Levels[1])
		if err != nil {
			return result{}, err
		}
		if report.InvalidParents != 0 || report.Children != 4 {
			t.Fatal(report)
		}
		return first, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	newest, err := w.compute(ctx, p.atLevel(2, nil))
	if err != nil || value(newest, "贵州") != json.Number("20600") || value(newest, "云南") != json.Number("10000") {
		t.Fatal(newest, err)
	}
	if db.Stats().InUse != 0 {
		t.Fatal("读事务未释放")
	}
}
