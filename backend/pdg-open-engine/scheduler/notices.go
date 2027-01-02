/**
 * [INPUT]: 当前工作区摘要和已提交的运维规则、调度时钟、当前实例、裁剪摘要和负责人账号。
 * [OUTPUT]: 冻结调度时区。每日同一保障对象合并预警、超时和失败。恢复保留原触发实例。已读只作用于本人所见版本。
 * [POS]: 与运行记录共用环境库。通知不改变告警确认、运维版本、执行权限或任务状态。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

type NoticeVersion struct {
	ID        string `json:"id"`
	ChangedAt int64  `json:"changedAt"`
}

type Notice struct {
	NoticeVersion
	Baseline    string `json:"baseline"`
	Name        string `json:"name"`
	Target      string `json:"target"`
	Day         string `json:"day"`
	Time        string `json:"time"`
	Timezone    string `json:"timezone"`
	Mode        string `json:"mode"`
	Alert       string `json:"alert"`
	RunID       string `json:"runId,omitempty"`
	RecoveryRun string `json:"recoveryRun,omitempty"`
	RecoveredAt int64  `json:"recoveredAt,omitempty"`
	ReadAt      int64  `json:"readAt"`
}

// 暂停派发后仍须提示未就绪。每次重新对齐自然分钟，避免定时器漂移。
func (r *Runner) observeNotices(ctx context.Context) {
	for ctx.Err() == nil {
		r.RefreshNotices()
		next := time.Now().Truncate(time.Minute).Add(time.Minute)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (r *Runner) RefreshNotices() {
	if r.store == nil || r.ctx.Err() != nil {
		return
	}
	r.noticeMu.Lock()
	defer r.noticeMu.Unlock()
	p, err := r.store.ActiveOperations(r.stage)
	if err == nil {
		err = r.syncNotices(p, time.Now())
	}
	if err != nil && r.ctx.Err() == nil {
		log.Error().Err(err).Str("stage", r.stage).Msg("PDG 基线消息刷新失败")
	}
}

func (r *Runner) syncNotices(p domain.Project, now time.Time) error {
	rules, err := domain.ReadBaselines(p.Ops)
	if err != nil {
		return err
	}
	rules = slices.DeleteFunc(rules, func(b domain.Baseline) bool {
		return !b.Enabled || b.OwnerID == "" || b.Target == "" || len(b.Events) == 0
	})
	if len(rules) == 0 {
		return nil
	}
	tx, err := r.journal.db.BeginLocal(r.ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 多个派发进程按工作区串行。旧配置不得向已变更的负责人投递。
	if r.journal.db.IsMySQL() {
		var body []byte
		err = tx.QueryRow(tx.SQL("SELECT summary_body FROM pda.src_opr_pdg_workspace_f WHERE stage_code=? AND workspace_id=? FOR UPDATE", ""), r.stage, p.ID).Scan(&body)
		if err != nil {
			return err
		}
		var info domain.Summary
		if err = json.Unmarshal(body, &info); err != nil || info.OpsRevision != p.OpsRevision {
			return err
		}
	}
	now = now.In(r.Zone)
	day := now.Format(time.DateOnly)
	latest, err := r.latestOutcomes(tx, p.ID, now)
	if err != nil {
		return err
	}
	table := tx.SQL("pda.src_opr_pdg_notice_f", "main.notices")
	before, err := noticeRows(tx, "SELECT notice_body,read_time FROM "+table+" WHERE stage_code=? AND workspace_id=? AND business_day=?", r.stage, p.ID, day)
	if err != nil {
		return err
	}
	previous := make(map[string]Notice, len(before))
	for _, n := range before {
		previous[n.ID] = n
	}
	for _, b := range rules {
		scope, _ := json.Marshal([]string{r.stage, p.ID, r.Mode, r.Zone.String(), day, b.Time, b.ID, b.Target, b.OwnerID})
		sum := sha256.Sum256(scope)
		id := hex.EncodeToString(sum[:])
		old := previous[id]
		n, changed := nextNotice(b, latest[b.Target], now, old)
		if !changed {
			continue
		}
		n.ID, n.Mode, n.Day, n.Timezone = id, r.Mode, day, r.Zone.String()
		n.ChangedAt, n.ReadAt = max(now.UnixMilli(), old.ChangedAt+1), 0
		body, err := json.Marshal(n)
		if err != nil {
			return err
		}
		if old.ID == "" {
			_, err = tx.Exec("INSERT INTO "+table+"(notice_id,stage_code,workspace_id,account_id,business_day,changed_time,notice_body) VALUES(?,?,?,?,?,?,?)", id, r.stage, p.ID, b.OwnerID, day, n.ChangedAt, body)
		} else {
			_, err = tx.Exec("UPDATE "+table+" SET notice_body=?,changed_time=?,read_time=0 WHERE notice_id=?", body, n.ChangedAt, id)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// 与基线监控共用完整实例、成员结果和裁剪历史。只取当天最新的结果。
func (r *Runner) latestOutcomes(tx *storage.Tx, space string, now time.Time) (map[string]Outcome, error) {
	runs, err := r.journal.snapshots(tx, space, "")
	if err != nil {
		return nil, err
	}
	earlier, err := r.journal.readEarlier(tx, space, r.Mode, now)
	if err != nil {
		return nil, err
	}
	latest := make(map[string]Outcome)
	midnight := r.journal.midnight(now)
	add := func(o Outcome) {
		if o.End >= midnight && o.End <= now.UnixMilli() && o.End > latest[o.Target].End {
			latest[o.Target] = o
		}
	}
	for i := range runs {
		v := &runs[i]
		if v.Mode == r.Mode && v.baselineEligible() {
			add(Outcome{ID: v.ID, Target: v.Target, End: v.End, Status: v.Status})
		}
	}
	for _, o := range r.MemberOutcomes(runs, now) {
		add(o)
	}
	for _, o := range earlier {
		add(o)
	}
	// 尚无完整结果时，超时消息可定位到正在运行的主流程和受保障成员。
	for i := range runs {
		v := &runs[i]
		if v.Mode != r.Mode || v.End != 0 || v.Historical || v.Draft || v.Partial || v.Start < midnight {
			continue
		}
		link := func(target string) {
			if _, ok := latest[target]; !ok {
				latest[target] = Outcome{ID: v.ID, Target: target, Status: "running"}
			}
		}
		link(v.Target)
		for id := range v.Nodes {
			link(id)
		}
		for id := range v.Subflows {
			link(id)
		}
	}
	return latest, nil
}

func nextNotice(b domain.Baseline, last Outcome, now time.Time, old Notice) (Notice, bool) {
	if last.Status == "success" {
		if old.ID == "" || old.RecoveryRun != "" {
			return old, false
		}
		old.RecoveryRun, old.RecoveredAt = last.ID, last.End
		return old, true
	}
	t, err := time.Parse("15:04", b.Time)
	if err != nil {
		return old, false
	}
	// 按服务时区的当地钟点判断。夏令时不改变用户设置的分钟数。
	delta := (t.Hour()-now.Hour())*60 + t.Minute() - now.Minute()
	reasons := []string{}
	failure := map[string]string{"failed": "运行失败", "blocked": "上游阻塞", "unknown": "待核对"}[last.Status]
	if failure != "" && slices.Contains(b.Events, "failed") {
		reasons = append(reasons, failure)
	}
	if delta <= 0 && slices.Contains(b.Events, "late") {
		reasons = append(reasons, "超时未就绪")
	} else if delta > 0 && delta <= b.Lead && slices.Contains(b.Events, "warning") {
		reasons = append(reasons, "临近保障时间")
	}
	alert := strings.Join(reasons, "、")
	if alert == "" || old.Alert == alert && old.RunID == last.ID && old.RecoveryRun == "" {
		return old, false
	}
	return Notice{Baseline: b.ID, Name: b.Name, Target: b.Target, Time: b.Time, Alert: alert, RunID: last.ID}, true
}

func noticeRows(db storage.Reader, query string, args ...any) ([]Notice, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Notice{}
	for rows.Next() {
		var body []byte
		var n Notice
		var read int64
		if err = rows.Scan(&body, &read); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(body, &n); err != nil {
			return nil, err
		}
		n.ReadAt = read
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *Runner) Notices(space, account string) ([]Notice, error) {
	db := r.journal.db
	table := db.SQL("pda.src_opr_pdg_notice_f", "main.notices")
	return noticeRows(db, "SELECT notice_body,read_time FROM "+table+" WHERE stage_code=? AND workspace_id=? AND account_id=? ORDER BY changed_time DESC,notice_id", r.stage, space, account)
}

func (r *Runner) MarkNotices(space, account string, seen []NoticeVersion) error {
	if len(seen) == 0 {
		return errors.New("缺少已读消息")
	}
	tx, err := r.journal.db.BeginLocal(r.ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	table := tx.SQL("pda.src_opr_pdg_notice_f", "main.notices")
	stamp := time.Now().UnixMilli()
	for _, item := range seen {
		if _, err := tx.Exec("UPDATE "+table+" SET read_time=? WHERE notice_id=? AND stage_code=? AND workspace_id=? AND account_id=? AND changed_time=? AND read_time=0", stamp, item.ID, r.stage, space, account, item.ChangedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}
