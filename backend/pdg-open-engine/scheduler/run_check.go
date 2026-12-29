/**
 * [INPUT]: 实例快照、入队序号和工作区版本。MySQL 复用打包事务，离线模式读取 runs.db。
 * [OUTPUT]: ReleaseRuns 返回当前执行模式下各目标最近一次完整运行结果。
 * [POS]: 裁剪时以摘要接替实例。活动实例和更新的失败终态优先于旧成功。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package scheduler

import (
	"context"
	"encoding/json"
	"slices"

	"pda-open-engine/backend/common-open-engine/storage"
)

// FullRun 不包含用户脚本、参数和日志。只有全部节点成功才记录可核对的任务集合。
type FullRun struct {
	Outcome
	Tasks []string `json:"tasks,omitempty"`
}

type runCheck struct {
	FullRun
	workspace, mode string
	revision        int
	seq             int64
}

func summarize(v Instance, seq int64) runCheck {
	result := runCheck{
		FullRun:   FullRun{Outcome: Outcome{ID: v.ID, Target: v.Target, Status: v.Status, End: v.End}},
		workspace: v.Workspace, mode: v.Mode, revision: v.Revision, seq: seq,
	}
	if v.Status != "success" || v.End == 0 {
		return result
	}
	for id, n := range v.Nodes {
		if n == nil || n.ID != id || n.Status != "success" {
			result.Status = "incomplete"
			result.Tasks = nil
			return result
		}
		result.Tasks = append(result.Tasks, id)
	}
	slices.Sort(result.Tasks)
	return result
}

func (v runCheck) archive(tx *storage.Tx) error {
	body, err := json.Marshal(v.FullRun)
	if err != nil {
		return err
	}
	_, err = tx.Exec(tx.SQL(
		`INSERT INTO pda.src_opr_pdg_run_check_f(workspace_id,engine_type,target_id,run_no,revision_no,result_body) VALUES(?,?,?,?,?,?) AS incoming
 ON DUPLICATE KEY UPDATE
 revision_no=IF(incoming.run_no>pda.src_opr_pdg_run_check_f.run_no,incoming.revision_no,pda.src_opr_pdg_run_check_f.revision_no),
 result_body=IF(incoming.run_no>pda.src_opr_pdg_run_check_f.run_no,incoming.result_body,pda.src_opr_pdg_run_check_f.result_body),
 run_no=GREATEST(pda.src_opr_pdg_run_check_f.run_no,incoming.run_no)`,
		`INSERT INTO main.run_checks(space,mode,target,seq,revision,body) VALUES(?,?,?,?,?,?)
 ON CONFLICT(space,mode,target) DO UPDATE SET revision=excluded.revision,body=excluded.body,seq=excluded.seq
 WHERE excluded.seq>run_checks.seq`,
	), v.workspace, v.mode, v.Target, v.seq, v.revision, body)
	return err
}

// ReleaseRuns 在一个读取快照内合并运行日志与裁剪摘要。草稿和局部运行都不能证明完整运行通过。
func (r *Runner) ReleaseRuns(ctx context.Context, tx *storage.Tx, space string, revision int) (map[string]FullRun, error) {
	if !r.journal.db.IsMySQL() {
		local, err := r.journal.db.Begin(ctx, false)
		if err != nil {
			return nil, err
		}
		defer local.Rollback()
		tx = local
	}
	list, err := r.journal.snapshots(tx, space, "")
	if err != nil {
		return nil, err
	}
	result := make(map[string]FullRun)
	for _, v := range list {
		if v.Workspace != space || v.Mode != r.Mode || v.Revision != revision || v.Partial || v.Draft {
			continue
		}
		if _, seen := result[v.Target]; !seen {
			result[v.Target] = summarize(v, 0).FullRun
		}
	}
	rows, err := tx.Query(tx.SQL(
		"SELECT result_body FROM pda.src_opr_pdg_run_check_f WHERE workspace_id=? AND engine_type=? AND revision_no=?",
		"SELECT body FROM main.run_checks WHERE space=? AND mode=? AND revision=?",
	), space, r.Mode, revision)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var v FullRun
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		if _, seen := result[v.Target]; !seen {
			result[v.Target] = v
		}
	}
	return result, rows.Err()
}
