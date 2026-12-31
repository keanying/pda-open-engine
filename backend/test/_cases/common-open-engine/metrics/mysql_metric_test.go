/**
 * [INPUT]: testdb 的 metric 四库、景区样例和各环境独立的指标目录。
 * [OUTPUT]: 核对 MySQL 保存的层级、版本、批次指针、订阅、凭据和审计隔离。核对同时写入和领取。
 * [POS]: 真实业务库集成用例。业务明细与聚合另由 SQLite 用例验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"errors"
	"net/http/httptest"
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
	checkSimultaneousEdits(t, dev.store, u.ID, int64(len(plan.Definitions)+1))
}
