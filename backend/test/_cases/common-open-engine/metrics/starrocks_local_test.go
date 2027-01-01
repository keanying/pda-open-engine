/**
 * [INPUT]: PDA_TEST_STARROCKS_LOCAL=1、本机专用配置和 StarRocks 指标结果表。
 * [OUTPUT]: 用正式连接池核对物理列、过期标签、跨语句分片、金额原文、缺片拒读与定点清理。
 * [POS]: 按需运行的实库测试。仅在专用回环库写入随机批次，不修改应用的批次指针。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
	"pda-open-engine/backend/common-open-engine/config"
	"pda-open-engine/backend/common-open-engine/data"
)

func TestStarRocksLocalParts(t *testing.T) {
	if os.Getenv("PDA_TEST_STARROCKS_LOCAL") != "1" {
		t.Skip("仅在本地 StarRocks 联调时启用")
	}
	path := filepath.Join("..", "..", "..", "bin", "starrocks-local", "config.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings struct{ Data data.Config }
	if err = yaml.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	env, err := config.Load(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = settings.Data.Bind(env); err != nil {
		t.Fatal(err)
	}
	src := settings.Data.StarRocks
	if src.Address != "127.0.0.1:9030" || src.Database != "pda_sr_analytics" || src.Username != "pda_metric" || env.Get("PDA_IT_SR") == "" {
		t.Fatal("只允许本机专用指标实例")
	}
	clients, err := data.Open(settings.Data)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	db := clients.StarRocks
	e := environment{warehouse: warehouse{db: db, name: src.Database}}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	var version string
	if err = db.QueryRowContext(ctx, "SELECT current_version()").Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Log("StarRocks", version)
	t.Run("核对日成交快照与真实列", func(t *testing.T) {
		// 用历史快照模拟类型变更，保留联调表及其权限。
		d := Definition{Code: "daily", Model: "day_trade", ModelRevision: 1,
			Aggregate: "SUM", Field: "amount", Dimensions: map[string]string{"period": "sold_on"},
			Schema: map[string]string{"amount": "DECIMAL(22,2)", "sold_on": "DATE"}}
		p := compiled{Plan: Plan{Definitions: map[string]Definition{d.Code: d}}}
		if err := e.warehouse.verifyModels(ctx, p); err != nil {
			t.Fatal("真实列不匹配", err)
		}
		d.Schema["amount"] = "DECIMAL(22,4)"
		if err := e.warehouse.verifyModels(ctx, p); !errors.Is(err, staleModel) {
			t.Fatal("未拒绝金额精度变化", err)
		}
		d.Schema["amount"] = "DECIMAL(22,2)"
		d.Schema["old_city"] = "VARCHAR(64)"
		if err := e.warehouse.verifyModels(ctx, p); !errors.Is(err, staleModel) {
			t.Fatal("未拒绝已删除字段", err)
		}
	})
	batch := randomID()
	// 只删除本用例持有的随机编号。用户任务与调度器仍在使用同一张结果表。
	defer func() {
		cleanup, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if _, err := db.ExecContext(cleanup, "DELETE FROM "+e.cacheTable()+" WHERE batch_id=?", batch); err != nil {
			t.Error(err)
		}
	}()
	item := result{AsOf: time.Now().UnixMilli(), Rows: []row{}}
	for i := 0; i < 2200; i++ {
		item.Rows = append(item.Rows, row{"name": strings.Repeat("贵阳", 48), "paid": json.Number("9007199254740993.17"), "index": json.Number(fmt.Sprint(i))})
	}
	if err = e.writeBatch(ctx, batch, item); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+e.cacheTable()+" WHERE batch_id=?", batch).Scan(&count); err != nil || count <= partsPerInsert {
		t.Fatal("未跨过单语句分片上限", count, err)
	}
	t.Log("分片数", count, "结果行", len(item.Rows))
	p := compiled{}
	state := refreshState{Ready: item.AsOf, Batch: batch, Scope: e.signature(p)}
	read, err := e.readBatch(ctx, state, p)
	if err != nil || !reflect.DeepEqual(read, item) {
		t.Fatal("回读与原始行不符", err)
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM "+e.cacheTable()+" WHERE batch_id=? AND part_no=?", batch, partsPerInsert); err != nil {
		t.Fatal(err)
	}
	if _, err = e.readBatch(ctx, state, p); !errors.Is(err, notReady) {
		t.Fatal("分片缺失后仍返回数据", err)
	}
}
