/**
 * [INPUT]: PDA_TEST_STARROCKS_LOCAL=1、本机专用配置和三套环境。
 * [OUTPUT]: 核对 MySQL 与 StarRocks 跨库拒绝、Redis 同键隔离、指标草稿、物理列、金额原文与分片校验。
 * [POS]: 仅向本机联调库写入随机批次和短时测试键。不修改应用的批次指针。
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
	"pda-open-engine/backend/common-open-engine/metrics/endpoint"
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
	var settings struct {
		Data         data.Config
		Metrics      map[string]Source
		Environments config.Environments
	}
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
	stages := &settings.Environments
	if err = stages.Resolve(env); err != nil {
		t.Fatal(err)
	}
	if _, err = settings.Data.BindStages(stages); err != nil {
		t.Fatal(err)
	}
	if err = settings.Data.BindRedis(stages.Enabled); err != nil {
		t.Fatal(err)
	}
	const localMySQL = "127.0.0.1:13306"
	if settings.Data.MySQL.Address != localMySQL || settings.Data.Redis.Address != "127.0.0.1:16379" ||
		!reflect.DeepEqual(stages.Enabled, []string{"dev", "pre", "prod"}) || len(settings.Data.Stages) != 2 {
		t.Fatal("只允许本机专用三环境")
	}
	src := settings.Data.StarRocks
	if src.Address != "127.0.0.1:9030" || src.Database != "pda_sr_analytics" || src.Username != "pda_metric" || env.Get("PDA_IT_SR") == "" {
		t.Fatal("只允许本机专用指标实例")
	}
	for _, stage := range []string{"pre", "prod"} {
		if settings.Data.Stages[stage].Address != localMySQL {
			t.Fatal("只允许本机专用业务实例")
		}
		s := settings.Metrics[stage]
		if s.Database != src.Database+"_"+stage || s.Username != src.Username+"_"+stage {
			t.Fatal("缺少本机三环境配置，请先更新联调服务")
		}
		if err := settings.Data.BindWarehouse(stage, s.Database, s.Username, s.Password); err != nil {
			t.Fatal(err)
		}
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
	t.Run("各账号只读本环境业务表", func(t *testing.T) {
		for _, stage := range stages.Enabled {
			pool := clients.Stages[stage]
			if stage == "dev" {
				pool = clients.MySQL
			}
			for other, database := range stages.Databases {
				_, err := pool.ExecContext(ctx, "SELECT 1 FROM "+quote(database)+".src_opr_pda_binding_f LIMIT 0")
				if stage == other {
					if err != nil {
						t.Fatalf("%s 应能访问本环境业务表: %v", stage, err)
					}
				} else if err == nil || !strings.Contains(strings.ToLower(err.Error()), "denied") {
					t.Fatalf("%s 读取 %s 业务表应被权限拒绝: %v", stage, other, err)
				}
			}
		}
	})
	t.Run("各账号同名缓存互不覆盖", func(t *testing.T) {
		key := "pda:it:" + randomID()
		for stage, cache := range clients.RedisStages {
			ok, err := cache.SetNX(ctx, key, stage, time.Minute).Result()
			if err != nil || !ok {
				t.Fatalf("%s 缓存键冲突或连接失败: %v", stage, err)
			}
			defer cache.Del(ctx, key)
		}
		for _, stage := range stages.Enabled {
			value, err := clients.RedisStages[stage].Get(ctx, key).Result()
			if err != nil || value != stage {
				t.Fatalf("%s 读取缓存不符: %v", stage, err)
			}
		}
	})
	t.Run("各账号只读本环境样本", func(t *testing.T) {
		for stage, own := range settings.Metrics {
			pool := clients.Warehouse(stage)
			for other, target := range settings.Metrics {
				var n int64
				err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quote(target.Database)+".ticket").Scan(&n)
				if stage == other {
					if err != nil {
						t.Fatalf("%s 未连接到 %s: %v", stage, own.Database, err)
					}
				} else if err == nil || !strings.Contains(strings.ToLower(err.Error()), "denied") && !strings.Contains(strings.ToLower(err.Error()), "privilege") {
					t.Fatalf("%s 读取 %s 应被权限拒绝: %v", stage, other, err)
				}
			}
		}
	})
	t.Run("AI城市人均净支付", func(t *testing.T) {
		_, c, u, plan := geoScene(t)
		plan.Query.Metrics = []string{"per"}
		p, err := compile(c, u, plan)
		if err != nil {
			t.Fatal(err)
		}
		scope := draftScope(src.Database, c)
		draft, err := p.atLevel(1, nil).draftSQL(scope)
		if err != nil {
			t.Fatal(err)
		}
		statement, err := endpoint.CompileStatement(draft, scope)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := db.QueryContext(ctx, statement.PreviewSQL(100), statement.Args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		values := map[string]float64{}
		for rows.Next() {
			var province, city string
			var per float64
			if err := rows.Scan(&province, &city, &per); err != nil {
				t.Fatal(err)
			}
			values[province+"/"+city] = per
		}
		if rows.Err() != nil || !reflect.DeepEqual(values, map[string]float64{"云南/昆明": 3000, "贵州/安顺": 3750, "贵州/贵阳": 10000}) {
			t.Fatal(values, rows.Err())
		}
	})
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
