/**
 * [INPUT]: testdb 的 metric 四库、景区样例和各环境独立的指标目录。
 * [OUTPUT]: 核对 MySQL 保存的层级、版本、批次指针、订阅、凭据和审计隔离。核对同时领取、定点金额和跨语句分片读写。
 * [POS]: 回环 MySQL 集成用例。验证动态标签隔离和通用协议路径。SQLite 单独核对分层聚合。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/test/testdb"
)

func TestMySQLMetricMetadata(t *testing.T) {
	ctx := context.Background()
	pool, name, names, pools := testdb.Topology(t, "metric")
	stages := []string{"dev", "pre", "prod"}
	db, err := storage.OpenInstances(ctx, pool, name, stages, names, pools)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	_, catalog, u, plan := geoScene(t)
	envs := map[string]request{}
	for _, stage := range stages {
		part, err := db.In(stage)
		must(err)
		r := request{
			environment: &environment{store: store{part, stage, "platform"}, catalog: catalog},
			Request:     httptest.NewRequest("GET", "/metrics/history", nil), user: u,
			audit: &event{Action: "invoke", Subject: "daily", Trace: "trace_" + stage},
		}
		envs[stage] = r
		for key, c := range plan.Concepts {
			_, err = r.appendPlan(ctx, "concept", key, u.ID, 0, c, false, nil)
			must(err)
		}
		h := *plan.Hierarchy
		h.Name = stage + " 行政区划"
		_, err = r.appendPlan(ctx, "hierarchy", h.Code, u.ID, 0, h, false, nil)
		must(err)
		seq := int64(1)
		for key, d := range plan.Definitions {
			_, err = r.appendPlan(ctx, "metric", key, u.ID, 0, d, false, &seq)
			must(err)
			seq++
		}
		compiled, err := r.resolve(plan.Query)
		must(err)
		job := Publication{Name: "测试", Mode: "precomputed", Plan: compiled.Plan}
		a, err := r.save(ctx, "job", "regions", u.ID, 0, job, false)
		must(err)
		if stage == "dev" {
			must(r.claim(ctx, a, refreshState{}, 1000))
		}
		job.Job = &JobRef{a.Code, a.Revision}
		job.Method, job.Mode = "GET", "materialized"
		svc, err := r.save(ctx, "service", "daily", u.ID, 0, job, false)
		must(err)
		if stage == "dev" {
			must(r.subscribe(ctx, svc, u.ID, "admin", false))
		}
		r.record(time.Now(), 200, row{"code": 0})
	}
	for _, stage := range stages {
		t.Run(stage+"_分片与数值", func(t *testing.T) { checkMetricProtocol(t, envs[stage], names[stage], plan.Definitions) })
	}
	dev := envs["dev"]
	key, err := dev.rotate(ctx, u.ID, false)
	must(err)
	// 只在开发环境改版。其他库的同名查询继续使用原定义。
	h := *plan.Hierarchy
	h.Name = "新版行政区划"
	_, err = dev.appendPlan(ctx, "hierarchy", h.Code, u.ID, 1, h, false, nil)
	must(err)
	for stage, r := range envs {
		svc, pub, err := r.publication("service", "daily")
		must(err)
		if pub.Plan.Hierarchy.Name != stage+" 行政区划" {
			t.Fatal("层级串库", stage)
		}
		job, _, err := r.linked(*pub.Job)
		must(err)
		state, err := r.state(ctx, job)
		must(err)
		id, err := r.identify(ctx, key)
		must(err)
		grant := r.subscribed(ctx, svc, u.ID)
		_, compileErr := r.currentPlan(ctx, u, pub.Plan)
		if stage == "dev" {
			if id != u.ID || state.State != "running" || grant != nil || !errors.Is(compileErr, staleHierarchy) {
				t.Fatal(stage, id, state, grant, compileErr)
			}
		} else if id != "" || state.State != "" || !errors.Is(grant, denied) || compileErr != nil {
			t.Fatal("开发库的凭据、批次或授权泄漏", stage, id, state, grant, compileErr)
		}
		logs, err := history(r)
		must(err)
		entries := logs.(row)["entries"].([]event)
		if len(entries) != 1 || entries[0].Trace != "trace_"+stage {
			t.Fatal("审计串库", stage, entries)
		}
	}
	t.Run("PDT动态目录", func(t *testing.T) { checkDynamicPDTLabels(t, db) })
	checkSimultaneousEdits(t, dev.store, u.ID, int64(len(plan.Definitions)+1))
}

// 共用 MySQL 协议的读写路径。只在 testdb 创建的空库运行，不把此测试当作 StarRocks 联调。
func checkMetricProtocol(t *testing.T, r request, database string, defs map[string]Definition) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	w := warehouse{db: r.db.DB, name: database}
	e := &environment{warehouse: w, store: r.store}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := w.db.ExecContext(ctx, query, args...)
		must(err)
	}
	exec("CREATE TABLE " + w.table("ticket") + " (poi VARCHAR(80), buyer VARCHAR(80), cents DECIMAL(34,4))")
	exec("CREATE TABLE " + e.cacheTable() + " (batch_id VARCHAR(64) NOT NULL, part_no INT NOT NULL, part_body TEXT CHARACTER SET ascii NOT NULL, PRIMARY KEY(batch_id,part_no))")
	// 同一买家两次购票。分库使用同名表、相同批次编号，但分组和金额不同。
	whole := map[string]string{"dev": "9007199254740993", "pre": "9107199254740995", "prod": "9207199254740997"}[r.stage]
	exec("INSERT INTO "+w.table("ticket")+" VALUES(?, 'U1', ?),(?, 'U1', 0.0025),(?, 'U2', NULL)", r.stage, whole+".3100", r.stage, r.stage)
	p, err := compile(r.catalog, r.user, Plan{Definitions: defs, Query: Query{Metrics: []string{"paid", "buyers"}, Group: []string{"site"}}})
	must(err)
	data, err := w.compute(ctx, p)
	must(err)
	if len(data.Rows) != 1 || data.Rows[0]["paid"] != json.Number(whole+".3125") || data.Rows[0]["buyers"] != json.Number("2") || data.Rows[0]["site"] != r.stage {
		t.Fatal("聚合后金额、人数或分组有误", r.stage, data.Rows)
	}
	// 跨过每次插入的 16 片上限，核对多语句后顺序还原。
	detail := strings.Repeat("演算", chunk*(partsPerInsert+1)/6)
	data.Rows[0]["detail"] = detail
	id := strings.Repeat("a", 64)
	must(e.writeBatch(ctx, id, data))
	state := refreshState{Batch: id, Ready: data.AsOf, Scope: e.signature(p)}
	read, err := e.readBatch(ctx, state, p)
	must(err)
	if len(read.Rows) != 1 || read.Rows[0]["detail"] != detail || read.Rows[0]["site"] != r.stage || read.Rows[0]["paid"] != json.Number(whole+".3125") {
		t.Fatal("分片回读丢失金额、内容或串库", r.stage)
	}
	exec("DELETE FROM "+e.cacheTable()+" WHERE batch_id=? AND part_no=1", id)
	if _, err = e.readBatch(ctx, state, p); !errors.Is(err, notReady) {
		t.Fatal("缺片后仍可读取", err)
	}
}
