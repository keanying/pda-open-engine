/**
 * [INPUT]: 分库前的公共库表，或旧 SQLite 首次导入的同结构数据。
 * [OUTPUT]: 仅在首次绑定时复制本环境的业务行。保留主键、版本、实例顺序和审批凭据。
 * [POS]: 绑定、复制和标记在同一事务内。例行启动不再读取旧数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"errors"
	"fmt"
	"time"
)

// 明确列清单，允许环境库独立增加带默认值的列。表名和列名均为源码常量。
type transfer struct {
	table   string
	columns string
}

func (t transfer) copy(dst *Tx, condition string, args ...any) error {
	q := "INSERT INTO pda.src_opr_" + t.table + "_f(" + t.columns + ") SELECT " + t.columns +
		" FROM platform.src_opr_" + t.table + "_f" + condition
	if _, err := dst.Exec(dst.SQL(q, ""), args...); err != nil {
		return fmt.Errorf("%s: %w", t.table, err)
	}
	return nil
}

func importAccess(dst *Tx, stage string) error {
	// 旧版永久授权没有环境。只将其归入开发库。运维申请按原始目标分流。
	if stage == "dev" {
		policy := transfer{"pds_access", "provider_type,account_id,revision_no,policy_body,actor_id,updated_time"}
		if err := policy.copy(dst, ""); err != nil {
			return err
		}
	}
	requests := transfer{"pds_request", "provider_type,request_id,account_id,revision_no,request_type,claim_key,request_state,request_body,created_time,expire_time,export_body"}
	return requests.copy(dst, ` WHERE CASE WHEN request_type='ops'
   THEN JSON_UNQUOTE(JSON_EXTRACT(CONVERT(request_body USING utf8mb4),'$.asset'))
   ELSE 'dev' END=?`, stage)
}

func ImportDevelopment(tx *Tx, stage string) error {
	if !tx.Partitioned() {
		return nil
	}
	dst, err := tx.In(stage)
	if err != nil {
		return err
	}
	// 旧运行表仅有工作区标识。存在歧义或活动写入时禁止猜测归属。
	var busy bool
	err = tx.QueryRow(tx.Platform().SQL(`SELECT
 EXISTS(SELECT 1 FROM pda.src_opr_pdg_workspace_f a JOIN pda.src_opr_pdg_workspace_f b
   ON a.workspace_id=b.workspace_id AND a.stage_code<>b.stage_code WHERE a.stage_code=?)
 OR EXISTS(SELECT 1 FROM pda.src_opr_pdg_lease_f WHERE stage_code=? AND expire_time>?)
 OR EXISTS(SELECT 1 FROM pda.src_opr_pdg_run_f r JOIN pda.src_opr_pdg_workspace_f w ON r.workspace_id=w.workspace_id
   WHERE w.stage_code=? AND r.live_status=1)`, ""), stage, stage, time.Now().UnixMilli(), stage).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return errors.New("旧数据存在跨环境同名工作区、有效编辑锁或活动实例，请先核对归属并停止写入")
	}
	for _, t := range []transfer{
		{"pdg_workspace", "workspace_no,stage_code,workspace_id,summary_body,workspace_body,operation_body,query_body"},
		{"pdg_version", "stage_code,workspace_id,revision_no,author_id,created_time,workspace_body"},
		{"pdg_object", "stage_code,workspace_id,object_id,object_type,object_name,folder_id,object_body"},
		{"pdg_stream", "stage_code,task_id,job_id,revision_no,action_code,job_status,version_no,receipt_body,updated_time"},
	} {
		if err = t.copy(dst, " WHERE stage_code=?", stage); err != nil {
			return err
		}
	}
	for _, t := range []transfer{
		{"pdg_tick", "workspace_id,plan_id,scheduled_minute"},
		{"pdg_run", "run_no,run_id,workspace_id,plan_id,live_status,heartbeat_time,stop_status,lost_status,run_body"},
		{"pdg_outcome", "workspace_id,engine_type,target_id,run_id,run_status,finished_time"},
		{"pdg_run_check", "workspace_id,engine_type,target_id,run_no,revision_no,result_body"},
	} {
		if err = t.copy(dst, " WHERE workspace_id IN (SELECT workspace_id FROM platform.src_opr_pdg_workspace_f WHERE stage_code=?)", stage); err != nil {
			return err
		}
	}
	return nil
}
