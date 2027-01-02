/**
 * [INPUT]: 工作区业务库和不含脚本的实例快照。离线库同时保存负责人的基线消息。主入口和独立 PDG 共用 MySQL。
 * [OUTPUT]: 在环境库锁定本工作区。复核派发版本和重复提交。补数整批入队，按逻辑分钟去重并核对并发策略，保存排队标记、进度、取消意图和终态。裁剪日志时保留主流程、成员基线与独立的上线预检摘要。
 * [POS]: 运行记录不修改运维版本。节点保留停止或心跳中断原因。失联实例转为待核对，永不自动重放。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/repository"
)

type journal struct {
	db   *storage.Database
	zone *time.Location
}

// 完整记录移出列表后，基线只需目标最近一次完整运行的结果。
type Outcome struct {
	ID     string `json:"id"`
	Target string `json:"target"`
	Status string `json:"status"`
	End    int64  `json:"end"`
}

var errPlanChanged = errors.New("领取前工作区或调度配置已变更")
var errBusy = errors.New("已有手动运行实例，请先查看运行日志")
var errFull = errors.New("工作区运行队列已满")

const staleAfter = 45 * time.Second

func openJournal(dir string, zone *time.Location, business *storage.Database) (*journal, error) {
	if business.IsMySQL() {
		return &journal{business, zone}, nil
	}
	path, err := filepath.Abs(filepath.Join(dir, "runs.db"))
	if err != nil {
		return nil, err
	}
	db, err := driver.Open(path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS runs (
  seq INTEGER PRIMARY KEY, id TEXT UNIQUE, space TEXT NOT NULL, plan TEXT NOT NULL,
  live INTEGER NOT NULL, beat INTEGER NOT NULL, stop INTEGER NOT NULL DEFAULT 0,
  lost INTEGER NOT NULL DEFAULT 0, body BLOB NOT NULL);
 CREATE INDEX IF NOT EXISTS current_runs ON runs(space,live,plan);
 CREATE TABLE IF NOT EXISTS outcomes (
   space TEXT NOT NULL, mode TEXT NOT NULL, target TEXT NOT NULL,
   id TEXT NOT NULL, status TEXT NOT NULL, finished INTEGER NOT NULL,
   PRIMARY KEY(space,mode,target));
 CREATE TABLE IF NOT EXISTS run_checks (
   space TEXT NOT NULL, mode TEXT NOT NULL, target TEXT NOT NULL,
   seq INTEGER NOT NULL, revision INTEGER NOT NULL, body BLOB NOT NULL,
   PRIMARY KEY(space,mode,target));
 CREATE TABLE IF NOT EXISTS notices (
   notice_id TEXT PRIMARY KEY, stage_code TEXT NOT NULL, workspace_id TEXT NOT NULL,
   account_id TEXT NOT NULL, business_day TEXT NOT NULL, changed_time INTEGER NOT NULL,
   read_time INTEGER NOT NULL DEFAULT 0, notice_body BLOB NOT NULL);
 CREATE INDEX IF NOT EXISTS notice_day ON notices(stage_code,workspace_id,business_day);
 CREATE INDEX IF NOT EXISTS notice_inbox ON notices(stage_code,workspace_id,account_id,changed_time);
 CREATE TABLE IF NOT EXISTS ticks (
  space TEXT NOT NULL, plan TEXT NOT NULL, minute INTEGER NOT NULL, PRIMARY KEY(space,plan));`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &journal{storage.Local(db), zone}, nil
}

func (j *journal) claim(ctx context.Context, v *Instance, policy string) (bool, error) {
	return j.reserve(ctx, []*Instance{v}, policy)
}

// 同一工作区、同一计划的一批请求在同一事务中领取。事务提交前不启动执行协程。
func (j *journal) reserve(ctx context.Context, values []*Instance, policy string) (bool, error) {
	v := values[0]
	recovery := v.Trigger == "rerun" || v.Trigger == "backfill"
	tx, err := j.db.BeginLocal(ctx, true)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if j.db.IsMySQL() {
		// 只锁当前环境的工作区。旧单库部署沿用唯一初始化行。
		if j.db.Partitioned() {
			// 发布或停用计划在读取后、领取前提交时，不消耗这次触发分钟。
			var revision, ops int
			err = tx.QueryRow(tx.SQL(
				"SELECT COALESCE(revision_no,0),COALESCE(ops_revision_no,0) FROM pda.src_opr_pdg_workspace_f WHERE stage_code=? AND workspace_id=? FOR UPDATE", "",
			), j.db.Stage(), v.Workspace).Scan(&revision, &ops)
			if err == nil && (v.Trigger == "schedule" || recovery) && (revision != v.Revision || ops != v.OpsRevision) {
				return false, errPlanChanged
			}
		} else {
			var row int64
			err = tx.QueryRow(tx.SQL("SELECT seed_no FROM pda.src_opr_pdg_origin_f WHERE seed_no=1 FOR UPDATE", "")).Scan(&row)
		}
		if err != nil {
			return false, err
		}
	}
	now := time.Now()
	if _, err = tx.Exec(tx.SQL(
		"UPDATE pda.src_opr_pdg_run_f SET live_status=0,lost_status=1 WHERE workspace_id=? AND live_status=1 AND heartbeat_time<?",
		"UPDATE main.runs SET live=0,lost=1 WHERE space=? AND live=1 AND beat<?",
	), v.Workspace, now.Add(-staleAfter).UnixMilli()); err != nil {
		return false, err
	}
	if v.Trigger == "schedule" {
		planned, err := time.Parse(time.RFC3339, v.Planned)
		if err != nil {
			return false, err
		}
		res, err := tx.Exec(tx.SQL(
			`INSERT INTO pda.src_opr_pdg_tick_f(workspace_id,plan_id,scheduled_minute) VALUES(?,?,?) AS incoming
 ON DUPLICATE KEY UPDATE scheduled_minute=GREATEST(pda.src_opr_pdg_tick_f.scheduled_minute,incoming.scheduled_minute)`,
			`INSERT INTO main.ticks(space,plan,minute) VALUES (?,?,?)
    ON CONFLICT(space,plan) DO UPDATE SET minute=excluded.minute WHERE excluded.minute>ticks.minute`,
		), v.Workspace, v.Schedule, planned.Unix()/60)
		if err != nil {
			return false, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return false, nil
		}
	}
	if recovery {
		current, err := j.snapshots(tx, v.Workspace, "")
		if err != nil {
			return false, err
		}
		if err := checkRecovery(current, values); err != nil {
			return false, errRepeated
		}
	}
	var total, prior int
	err = tx.QueryRow(tx.SQL(
		"SELECT COUNT(*),COUNT(CASE WHEN plan_id=? THEN 1 END) FROM pda.src_opr_pdg_run_f WHERE workspace_id=? AND live_status=1",
		"SELECT COUNT(*),COUNT(CASE WHEN plan=? THEN 1 END) FROM main.runs WHERE space=? AND live=1",
	), v.Schedule, v.Workspace).Scan(&total, &prior)
	if err != nil {
		return false, err
	}
	if prior > 0 && v.Schedule == "" {
		return false, errBusy
	}
	if total+len(values) > queueLimit && v.Trigger != "schedule" {
		return false, errFull
	}
	if recovery && prior > 0 {
		return false, errBusy
	}
	if v.End == 0 && (total >= queueLimit || prior > 0 && policy != "queue" && policy != "parallel") {
		reason := "同一调度仍有运行实例，按并发策略跳过"
		if total >= queueLimit {
			reason = "工作区运行队列已满，跳过本次调度"
		}
		v.finishWaiting("skipped", reason)
	} else if v.End == 0 && prior > 0 && policy == "queue" {
		v.Queued = true
		v.note("INFO", "排队等待上次运行结束")
	}
	for i, v := range values {
		if i > 0 {
			v.Queued = true
			v.note("INFO", "排队等待前一时点结束")
		}
		body, err := json.Marshal(v)
		if err != nil {
			return false, err
		}
		_, err = tx.Exec(tx.SQL(
			"INSERT INTO pda.src_opr_pdg_run_f(run_id,workspace_id,plan_id,live_status,heartbeat_time,run_body) VALUES(?,?,?,?,?,?)",
			"INSERT INTO main.runs(id,space,plan,live,beat,body) VALUES (?,?,?,?,?,?)",
		), v.ID, v.Workspace, v.Schedule, v.End == 0, now.UnixMilli(), body)
		if err != nil {
			return false, err
		}
	}
	if err = j.trim(tx, v.Workspace, now); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// 先保留活动实例，再保留最近的终态。在同一事务内将移出的终态折叠到当日摘要。
func (j *journal) trim(tx *storage.Tx, space string, now time.Time) error {
	rows, err := tx.Query(tx.SQL(
		"SELECT run_no,run_body,lost_status,heartbeat_time FROM pda.src_opr_pdg_run_f WHERE workspace_id=? ORDER BY live_status DESC,run_no DESC LIMIT 18446744073709551615 OFFSET 60",
		"SELECT seq,body,lost,beat FROM main.runs WHERE space=? ORDER BY live DESC,seq DESC LIMIT -1 OFFSET 60",
	), space)
	if err != nil {
		return err
	}
	defer rows.Close()
	var removed []Instance
	var checks []runCheck
	var expired []int64
	for rows.Next() {
		var v Instance
		var body []byte
		var lost bool
		var beat, seq int64
		if err = rows.Scan(&seq, &body, &lost, &beat); err != nil {
			return err
		}
		if err = json.Unmarshal(body, &v); err != nil {
			return err
		}
		expired = append(expired, seq)
		if lost {
			v.finishAt("unknown", "服务心跳中断，请核查实例与云端状态", time.UnixMilli(beat))
		}
		if !v.Draft && !v.Partial && !v.Historical && v.End != 0 {
			checks = append(checks, summarize(v, seq))
		}
		if v.baselineEligible() {
			removed = append(removed, v)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, check := range checks {
		if err := check.archive(tx); err != nil {
			return err
		}
	}
	for _, seq := range expired {
		if _, err = tx.Exec(tx.SQL("DELETE FROM pda.src_opr_pdg_run_f WHERE run_no=? AND live_status=0", "DELETE FROM main.runs WHERE seq=? AND live=0"), seq); err != nil {
			return err
		}
	}
	midnight := j.midnight(now)
	if _, err = tx.Exec(tx.SQL(
		"DELETE FROM pda.src_opr_pdg_outcome_f WHERE workspace_id=? AND finished_time<?",
		"DELETE FROM main.outcomes WHERE space=? AND finished<?",
	), space, midnight); err != nil {
		return err
	}
	for _, v := range removed {
		if v.End < midnight {
			continue
		}
		items := v.memberOutcomes()
		items[v.Target] = Outcome{ID: v.ID, Target: v.Target, End: v.End, Status: v.Status}
		for _, outcome := range items {
			if outcome.End < midnight {
				continue
			}
			if _, err = tx.Exec(tx.SQL(
				`INSERT INTO pda.src_opr_pdg_outcome_f(workspace_id,engine_type,target_id,run_id,run_status,finished_time) VALUES(?,?,?,?,?,?) AS incoming
 ON DUPLICATE KEY UPDATE
 run_id=IF(incoming.finished_time>pda.src_opr_pdg_outcome_f.finished_time,incoming.run_id,pda.src_opr_pdg_outcome_f.run_id),
 run_status=IF(incoming.finished_time>pda.src_opr_pdg_outcome_f.finished_time,incoming.run_status,pda.src_opr_pdg_outcome_f.run_status),
 finished_time=GREATEST(pda.src_opr_pdg_outcome_f.finished_time,incoming.finished_time)`,
				`INSERT INTO main.outcomes(space,mode,target,id,status,finished) VALUES (?,?,?,?,?,?)
   ON CONFLICT(space,mode,target) DO UPDATE SET id=excluded.id,status=excluded.status,finished=excluded.finished
   WHERE excluded.finished>outcomes.finished`,
			), space, v.Mode, outcome.Target, outcome.ID, outcome.Status, outcome.End); err != nil {
				return err
			}
		}
	}
	return nil
}

func (j *journal) midnight(now time.Time) int64 {
	y, m, d := now.In(j.zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, j.zone).UnixMilli()
}

func (j *journal) earlier(space, mode string, now time.Time) ([]Outcome, error) {
	return j.readEarlier(j.db, space, mode, now)
}

func (j *journal) readEarlier(db repository.Reader, space, mode string, now time.Time) ([]Outcome, error) {
	rows, err := db.Query(db.SQL(
		"SELECT run_id,target_id,run_status,finished_time FROM pda.src_opr_pdg_outcome_f WHERE workspace_id=? AND engine_type=? AND finished_time>=? ORDER BY finished_time DESC,target_id",
		"SELECT id,target,status,finished FROM main.outcomes WHERE space=? AND mode=? AND finished>=? ORDER BY finished DESC,target",
	), space, mode, j.midnight(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := []Outcome{}
	for rows.Next() {
		var v Outcome
		if err = rows.Scan(&v.ID, &v.Target, &v.Status, &v.End); err != nil {
			return nil, err
		}
		records = append(records, v)
	}
	return records, rows.Err()
}

func (j *journal) write(v *Instance) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	now := time.Now()
	res, err := j.db.Exec(j.db.SQL(
		"UPDATE pda.src_opr_pdg_run_f SET live_status=?,heartbeat_time=GREATEST(heartbeat_time+1,?),run_body=? WHERE run_id=? AND live_status=1 AND heartbeat_time>=?",
		"UPDATE main.runs SET live=?,beat=?,body=? WHERE id=? AND live=1 AND beat>=?",
	), v.End == 0, now.UnixMilli(), body, v.ID, now.Add(-staleAfter).UnixMilli())
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("实例已失去执行权")
	}
	return nil
}

// 更新心跳时一并读取跨进程的停止请求。队列只等候自身之前的同一计划。
func (j *journal) pulse(v *Instance, queue bool) (stop, ready bool, err error) {
	var prior int
	now := time.Now()
	cutoff := now.Add(-staleAfter).UnixMilli()
	tx, err := j.db.Begin(context.Background(), true)
	if err != nil {
		return false, false, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(tx.SQL(
		"UPDATE pda.src_opr_pdg_run_f SET heartbeat_time=? WHERE run_id=? AND live_status=1 AND heartbeat_time>=?",
		"UPDATE main.runs SET beat=? WHERE id=? AND live=1 AND beat>=?",
	), now.UnixMilli(), v.ID, cutoff); err != nil {
		return false, false, err
	}
	err = tx.QueryRow(tx.SQL(
		`SELECT r.stop_status,(SELECT COUNT(*) FROM pda.src_opr_pdg_run_f older WHERE older.workspace_id=r.workspace_id
 AND older.plan_id=r.plan_id AND older.live_status=1 AND older.run_no<r.run_no AND older.heartbeat_time>=?)
 FROM pda.src_opr_pdg_run_f r WHERE r.run_id=? AND r.live_status=1 AND r.heartbeat_time>=?`,
		`SELECT r.stop,(SELECT COUNT(*) FROM main.runs older WHERE older.space=r.space AND older.plan=r.plan
 AND older.live=1 AND older.seq<r.seq AND older.beat>=?)
 FROM main.runs r WHERE r.id=? AND r.live=1 AND r.beat>=?`,
	), cutoff, v.ID, cutoff).Scan(&stop, &prior)
	if err != nil {
		return false, false, err
	}
	return stop, !queue || prior == 0, tx.Commit()
}

func (j *journal) cancel(space, id string) error {
	_, err := j.db.Exec(j.db.SQL(
		"UPDATE pda.src_opr_pdg_run_f SET stop_status=1 WHERE workspace_id=? AND run_id=? AND live_status=1",
		"UPDATE main.runs SET stop=1 WHERE space=? AND id=? AND live=1",
	), space, id)
	return err
}

func (j *journal) list(space, key string) ([]Instance, error) {
	return j.snapshots(j.db, space, key)
}

func (j *journal) snapshots(db repository.Reader, space, key string) ([]Instance, error) {
	rows, err := db.Query(db.SQL(
		"SELECT run_body,lost_status,live_status,heartbeat_time FROM pda.src_opr_pdg_run_f WHERE workspace_id=? AND (?='' OR run_id=?) ORDER BY live_status DESC,run_no DESC LIMIT 60",
		"SELECT body,lost,live,beat FROM main.runs WHERE space=? AND (?='' OR id=?) ORDER BY live DESC,seq DESC LIMIT 60",
	), space, key, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Instance{}
	for rows.Next() {
		var v Instance
		var raw []byte
		var live, lost bool
		var beat int64
		if err = rows.Scan(&raw, &lost, &live, &beat); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		if lost || live && time.Since(time.UnixMilli(beat)) > staleAfter {
			v.zone = j.zone
			v.finishAt("unknown", "服务心跳中断，请核查实例与云端状态", time.UnixMilli(beat))
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func (v *Instance) finishWaiting(state, reason string) {
	v.finishAt(state, reason, time.Now())
}

func (v *Instance) finishAt(state, reason string, at time.Time) {
	v.Status, v.End, v.Queued = state, at.UnixMilli(), false
	for _, n := range v.Nodes {
		if n.Status == "waiting" || n.Status == "running" {
			n.Status, n.Error, n.End = state, reason, v.End
			n.Log = appendLine(n.Log, v.logLine("WARN", reason, at), 120)
		}
	}
	v.noteAt("WARN", reason, at)
}
