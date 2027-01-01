/**
 * [INPUT]: PDG 环境分钟、任务与服务计划、发布人实时范围、本体和层级版本和已验证的结果库。
 * [OUTPUT]: 领取到期计划，每层独立计算，校验全部分片后切换批次。领取失效时只清理本次未发布的分片。
 * [POS]: 调度先获取当前标签目录，再按作者权限执行。由 batch.go 写入和回读。失败时保留上次成功批次。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"pda-open-engine/backend/common-open-engine/auth"
)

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
	n, failure := res.RowsAffected()
	if failure != nil {
		return unavailable
	}
	if n != 1 {
		// 没有命中领取记录，说明新批次未发布。回执不明时不能执行这一步。
		if n == 0 {
			cleanup = batch
		}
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
	snapshot := *e
	current, err := rt.Catalog(ctx, stage)
	if err != nil {
		return err
	}
	snapshot.catalog = current
	e = &snapshot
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
