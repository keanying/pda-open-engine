/**
 * [INPUT]: PDG 环境分钟、任务与服务计划、发布人实时范围、本体和层级版本和已验证的结果库。
 * [OUTPUT]: 领取到期计划，每层独立计算，全部分片写完后切换批次。失败保留上次成功的结果。
 * [POS]: 手工预计算和周期调度共用。读取前核对版本及全部来源行范围。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"pda-open-engine/backend/common-open-engine/auth"
)

const batchTable = "src_opr_pdt_result_f"
const chunk = 36 * 1024
const partsPerInsert = 16
const maxBatch = 8 << 20

type refreshState struct {
	Claim int64  `json:"claim"`
	Batch string `json:"batch"`
	Scope string `json:"-"`
	Ready int64  `json:"ready"`
	State string `json:"state"`
}

const jobWhere = scopeSQL + " AND plan_type=? AND plan_code=? AND revision_no=?"

func (s store) state(ctx context.Context, a asset) (refreshState, error) {
	var v refreshState
	rows, err := s.db.QueryContext(ctx, s.sql("SELECT claim_ms,batch_id,scope_hash,ready_ms,run_state FROM pda.src_opr_pdt_refresh_f WHERE "+jobWhere), s.args(a.Kind, a.Code, a.Revision)...)
	if err != nil {
		return v, unavailable
	}
	defer rows.Close()
	if rows.Next() && rows.Scan(&v.Claim, &v.Batch, &v.Scope, &v.Ready, &v.State) != nil {
		return v, unavailable
	}
	if rows.Err() != nil {
		return v, unavailable
	}
	return v, nil
}

func (s store) claim(ctx context.Context, a asset, v refreshState, now int64) error {
	if now <= v.Claim || v.State == "running" && now-v.Claim < 120000 {
		return conflict
	}
	if v.Claim == 0 {
		_, err := s.db.ExecContext(ctx, s.sql(`INSERT INTO pda.src_opr_pdt_refresh_f
 (stage_code,provider_type,plan_type,plan_code,revision_no,claim_ms,batch_id,scope_hash,ready_ms,run_state)
 VALUES(?,?,?,?,?,?,'','',0,'running')`), s.args(a.Kind, a.Code, a.Revision, now)...)
		if err != nil {
			if prior, e := s.state(ctx, a); e == nil && prior.Claim > 0 {
				return conflict
			}
			return unavailable
		}
		return nil
	}
	res, err := s.db.ExecContext(ctx, s.sql("UPDATE pda.src_opr_pdt_refresh_f SET claim_ms=?,run_state='running' WHERE "+jobWhere+" AND claim_ms=?"), now, s.stage, s.provider, a.Kind, a.Code, a.Revision, v.Claim)
	if err != nil {
		return unavailable
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return conflict
	}
	return nil
}

func (e *environment) cacheDB() *sql.DB {
	if e.warehouse.local {
		return e.db.DB
	}
	return e.warehouse.db
}
func (e *environment) cacheTable() string {
	if e.warehouse.local {
		return "main." + batchTable
	}
	return e.warehouse.table(batchTable)
}

func (e *environment) writeBatch(ctx context.Context, batch string, data result) error {
	raw, err := json.Marshal(data)
	if err != nil || len(raw) > maxBatch {
		return errors.New("结果超过 8 MiB，请缩小范围")
	}
	// 每次写入至多 16 片，避免大结果反复提交小事务。
	for first := 0; first < len(raw); {
		args := make([]any, 0, 3*partsPerInsert)
		for first < len(raw) && len(args) < cap(args) {
			end := min(len(raw), first+chunk)
			part := base64.StdEncoding.EncodeToString(raw[first:end])
			args = append(args, batch, first/chunk, part)
			first = end
		}
		stmt := "INSERT INTO " + e.cacheTable() + " (batch_id,part_no,part_body) VALUES(?,?,?)" + strings.Repeat(",(?,?,?)", len(args)/3-1)
		if _, err = e.cacheDB().ExecContext(ctx, stmt, args...); err != nil {
			return unavailable
		}
	}
	return nil
}

func (e *environment) signature(p compiled) string {
	b, _ := json.Marshal([]any{e.stage, e.provider, e.warehouse.name, e.sourceID, p.Plan, p.scope})
	return digest(string(b))
}
func (e *environment) readBatch(ctx context.Context, v refreshState, p compiled) (result, error) {
	var out result
	if v.Batch == "" || v.Scope != e.signature(p) {
		return out, notReady
	}
	rows, err := e.cacheDB().QueryContext(ctx, "SELECT part_no,part_body FROM "+e.cacheTable()+" WHERE batch_id=? ORDER BY part_no", v.Batch)
	if err != nil {
		return out, unavailable
	}
	defer rows.Close()
	var buf bytes.Buffer
	for i := 0; rows.Next(); i++ {
		var n int
		var s string
		if rows.Scan(&n, &s) != nil || n != i {
			return out, notReady
		}
		part, err := base64.StdEncoding.DecodeString(s)
		if err != nil || buf.Len()+len(part) > maxBatch {
			return out, unavailable
		}
		buf.Write(part)
	}
	decoder := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	decoder.UseNumber()
	if rows.Err() != nil || decoder.Decode(&out) != nil || out.AsOf != v.Ready || decoder.InputOffset() != int64(buf.Len()) {
		return result{}, notReady
	}
	return out, nil
}

func (e *environment) refresh(ctx context.Context, a asset, pub Publication, at time.Time, manual bool) (err error) {
	if pub.Disabled || pub.Job != nil || pub.Mode == "realtime" || e.warehouse.db == nil {
		return unavailable
	}
	old, err := e.state(ctx, a)
	if err != nil {
		return err
	}
	if !manual && at.UnixMilli() < old.Claim+int64(pub.Interval)*60000 {
		return nil
	}
	now := at.UnixMilli()
	if err = e.claim(ctx, a, old, now); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	batch := randomID()
	cleanup := ""
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err != nil {
			_, _ = e.db.ExecContext(c, e.sql("UPDATE pda.src_opr_pdt_refresh_f SET run_state='failed' WHERE "+jobWhere+" AND claim_ms=? AND run_state='running'"), e.args(a.Kind, a.Code, a.Revision, now)...)
		}
		if cleanup != "" {
			if _, failure := e.cacheDB().ExecContext(c, "DELETE FROM "+e.cacheTable()+" WHERE batch_id=?", cleanup); failure != nil {
				log.Ctx(c).Warn().Str("api", a.Code).Msg("历史指标批次等待清理")
			}
		}
	}()
	owner, err := e.lookup(ctx, e.stage, a.Author)
	if err != nil {
		return unavailable
	}
	module := "PDD"
	if a.Kind == "job" {
		module = "PDT"
	}
	if !owner.HasModule(module) || !canEdit(owner) {
		return denied
	}
	plan, err := e.currentPlan(ctx, owner, pub.Plan)
	if err != nil {
		return err
	}
	data, err := e.materialize(ctx, plan)
	if err != nil {
		return err
	}
	cleanup = batch
	if err = e.writeBatch(ctx, batch, data); err != nil {
		return err
	}
	// 更新回执丢失时不能删除可能已发布的批次。
	cleanup = ""
	res, err := e.db.ExecContext(ctx, e.sql(`UPDATE pda.src_opr_pdt_refresh_f SET batch_id=?,scope_hash=?,ready_ms=?,run_state='ready' WHERE `+jobWhere+" AND claim_ms=? AND run_state='running'"), batch, e.signature(plan), data.AsOf, e.stage, e.provider, a.Kind, a.Code, a.Revision, now)
	if err != nil {
		return unavailable
	}
	if n, failure := res.RowsAffected(); failure != nil || n != 1 {
		return conflict
	}
	cleanup = old.Batch
	return nil
}

func canEdit(u auth.Account) bool { return u.HasFeature("develop") && u.HasFeature("query") }

func (rt Runtime) Tick(ctx context.Context, stage string, at time.Time) error {
	e := rt[stage]
	if e == nil || e.warehouse.db == nil {
		return nil
	}
	var issues []error
	for _, kind := range []string{"job", "service"} {
		assets, err := e.list(ctx, kind, "")
		if err != nil {
			return err
		}
		for _, a := range assets {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var pub Publication
			if json.Unmarshal(a.Body, &pub) != nil {
				return unavailable
			}
			if pub.Mode != "scheduled" || pub.Disabled {
				continue
			}
			if err := e.refresh(ctx, a, pub, at, false); err != nil && !errors.Is(err, conflict) {
				issues = append(issues, fmt.Errorf("指标任务 %s: %w", a.Code, err))
			}
		}
	}
	return errors.Join(issues...)
}
