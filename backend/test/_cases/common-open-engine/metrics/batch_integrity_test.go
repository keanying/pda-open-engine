/**
 * [INPUT]: 定时任务、订阅服务与隔离 SQLite 结果表。测试触发器只影响本次场景。
 * [OUTPUT]: 验证分片漏写、同长替换、领取过期时旧批次可读。首次手工计算失败不发布批次。核对未发布分片清理和重新计算。
 * [POS]: 在写分片与更新批次号之间制造故障，复用 PDQ、PDD 和调度入口核对结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func (h *hierarchyFixture) onlyBatch(want string) {
	h.t.Helper()
	var count int
	var id string
	err := h.runtime["dev"].cacheDB().QueryRow("SELECT COUNT(DISTINCT batch_id),COALESCE(MIN(batch_id),'') FROM main.src_opr_pdt_result_f").Scan(&count, &id)
	if err != nil || count != 1 || id != want {
		h.t.Fatalf("只有当前批次应保留分片，预期 %s，实际 %d 批、最小标识 %s，错误 %v", want, count, id, err)
	}
}

func TestVerifyBeforePublishingBatch(t *testing.T) {
	for name, trigger := range map[string]string{
		"末片缺失": `BEFORE INSERT ON src_opr_pdt_result_f WHEN NEW.part_no>=2 BEGIN SELECT RAISE(IGNORE); END`,
		"中间片缺失": `BEFORE INSERT ON src_opr_pdt_result_f WHEN NEW.part_no=1
  BEGIN SELECT RAISE(IGNORE); END`,
		// 把 {"layers" 改成 {"Layers"。JSON 和 Go 字段仍然有效，只有比对原文才能识别。
		"内容等长替换": `AFTER INSERT ON src_opr_pdt_result_f WHEN NEW.part_no=0
  BEGIN UPDATE src_opr_pdt_result_f SET part_body='eyJM'||substr(NEW.part_body,5)
   WHERE batch_id=NEW.batch_id AND part_no=0; END`,
	} {
		t.Run(name, func(t *testing.T) {
			h := scheduledGeography(t)
			at := time.Now().Add(-time.Hour)
			h.tick(at, true)
			prev := h.invoke(row{"level": "scenic"}, 0)
			original := prev["batch"].(string)
			db := h.runtime["dev"].cacheDB()
			// 放大末级结果，保证单次 INSERT 跨过第二片。
			if _, err := h.source.Exec(`WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<950)
   INSERT INTO region SELECT 'S'||n,'贵阳','贵州' FROM seq;
   INSERT INTO codes SELECT scenic,scenic FROM region WHERE scenic LIKE 'S%';
   INSERT INTO ticket SELECT scenic,scenic,100 FROM region WHERE scenic LIKE 'S%'`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("CREATE TRIGGER damage " + trigger); err != nil {
				t.Fatal(err)
			}
			h.tick(at.Add(5*time.Minute), false)
			h.onlyBatch(original)
			read := h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1, "level": "scenic", "batch": original}, 200)
			actual := h.invoke(row{"level": "scenic", "batch": original}, 0)
			for _, r := range []row{read, actual} {
				if r["batchState"] != "failed" || r["total"] != float64(4) || r["asOf"] != prev["asOf"] || r["batch"] != original {
					t.Fatal("失败后不能更新批次、行数或时间", r["batchState"], r["total"], r["asOf"], r["batch"])
				}
			}
			if _, err := db.Exec("DROP TRIGGER damage"); err != nil {
				t.Fatal(err)
			}
			h.tick(at.Add(10*time.Minute), true)
			h.invoke(row{"level": "scenic", "batch": original}, 4091)
			next := h.invoke(row{"level": "scenic"}, 0)
			if next["total"] != float64(954) || next["batchState"] != "ready" || next["batch"] == original {
				t.Fatal("恢复后没有发布完整的新批次", next["total"], next["batchState"])
			}
			h.onlyBatch(next["batch"].(string))
			var parts int
			if err := db.QueryRow("SELECT COUNT(*) FROM main.src_opr_pdt_result_f").Scan(&parts); err != nil || parts < 3 {
				t.Fatal("场景需要覆盖中间分片", parts, err)
			}
		})
	}
}

func TestFirstManualBatchNeedsReadableParts(t *testing.T) {
	h := scheduledGeography(t)
	db := h.runtime["dev"].cacheDB()
	if _, err := db.Exec("CREATE TRIGGER skip BEFORE INSERT ON src_opr_pdt_result_f BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	h.post("pdt/metrics/jobs/refresh", row{"jobId": "regions", "revision": 1}, 503)
	state := h.bookItem("jobs")["refresh"].(map[string]any)
	if state["state"] != "failed" || state["ready"] != float64(0) || state["batch"] != "" {
		t.Fatal("首次失败却显示可用批次", state)
	}
	h.post("pdq/metrics/batch", row{"code": "regions", "revision": 1}, 409)
	h.invoke(row{}, 4091)
	if _, err := db.Exec("DROP TRIGGER skip"); err != nil {
		t.Fatal(err)
	}
	h.tick(time.Now().Add(6*time.Minute), true)
	active := h.invoke(row{}, 0)
	if active["batchState"] != "ready" {
		t.Fatal(active["batchState"])
	}
	h.onlyBatch(active["batch"].(string))
}

func TestSupersededRefreshDiscardsOnlyItsOwnParts(t *testing.T) {
	h := scheduledGeography(t)
	at := time.Now().Add(-time.Hour)
	h.tick(at, true)
	original := h.invoke(row{}, 0)["batch"].(string)
	e := h.runtime["dev"]
	ctx := context.Background()
	a, err := e.latest(ctx, "job", "regions")
	if err != nil {
		t.Fatal(err)
	}
	var pub Publication
	if err := json.Unmarshal(a.Body, &pub); err != nil {
		t.Fatal(err)
	}
	// 模拟新执行者已接管，而旧执行者此时才完成写入。
	if _, err := e.cacheDB().Exec(`CREATE TRIGGER takeover AFTER INSERT ON src_opr_pdt_result_f WHEN NEW.part_no=0 BEGIN
 UPDATE src_opr_pdt_refresh_f SET claim_ms=claim_ms+120000 WHERE plan_type='job' AND plan_code='regions';
 END`); err != nil {
		t.Fatal(err)
	}
	claimed := at.Add(5 * time.Minute)
	if err := e.refresh(ctx, a, pub, claimed, false); err != conflict {
		t.Fatal("旧任务不能提交", err)
	}
	state, err := e.state(ctx, a)
	if err != nil || state.State != "running" || state.Claim != claimed.Add(2*time.Minute).UnixMilli() || state.Batch != original {
		t.Fatal("旧任务改写了新执行者的状态", state, err)
	}
	h.onlyBatch(original)
	if old := h.invoke(row{"batch": original}, 0); old["batchState"] != "running" {
		t.Fatal("执行中仍可读取前一批次")
	}
}
