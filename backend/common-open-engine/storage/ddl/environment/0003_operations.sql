# ----------------------------------------------------------------------------
# 文件   : 0003_operations.sql
# 用途   : 保存本环境实例、基线和调度凭据
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 跨库上线仅核验来源环境的完整运行。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 保存本环境实例、基线和调度凭据
# ----------------------------------------------------------------------------
# [INPUT]: 调度派发、实例状态和任务结果。
# [OUTPUT]: 保存本环境实例、基线和调度凭据。
# [POS]: 跨库上线仅核验来源环境的完整运行。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdg_run_f (
  run_no BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '实例排队顺序',
  run_id VARCHAR(64) NOT NULL COMMENT '运行实例标识',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  plan_id VARCHAR(256) NOT NULL COMMENT '调度计划标识，空串代表手动运行',
  live_status TINYINT UNSIGNED NOT NULL COMMENT '活动状态，0 已结束，1 活动中',
  heartbeat_time BIGINT NOT NULL COMMENT '最近心跳时间，Unix 毫秒',
  stop_status TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '停止请求，0 未申请，1 已申请',
  lost_status TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '心跳状态，0 正常，1 失联',
  run_body LONGBLOB NOT NULL COMMENT '实例进度与运行日志 JSON，不含脚本原文',
  PRIMARY KEY (run_no),
  UNIQUE KEY uk_run (run_id),
  KEY idx_workspace_run (workspace_id,run_no),
  KEY idx_live_plan (workspace_id, live_status, plan_id),
  KEY idx_live_heartbeat (live_status, heartbeat_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='调度和手动运行实例';

-- +statement
CREATE TABLE pda.src_opr_pdg_outcome_f (
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  engine_type VARCHAR(16) NOT NULL COMMENT '执行模式，preview 本机预演，dlc 云执行',
  target_id VARCHAR(256) NOT NULL COMMENT '执行目标标识',
  run_id VARCHAR(64) NOT NULL COMMENT '最近完成的实例标识',
  run_status VARCHAR(24) NOT NULL COMMENT '终态，success 成功，failed 失败，stopped 已停止，unknown 待核查',
  finished_time BIGINT NOT NULL COMMENT '完成时间，Unix 毫秒',
  PRIMARY KEY (workspace_id, engine_type, target_id),
  KEY idx_finished_time (workspace_id,engine_type,finished_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='基线所需的当日运行结果摘要';

-- +statement
CREATE TABLE pda.src_opr_pdg_tick_f (
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  plan_id VARCHAR(256) NOT NULL COMMENT '调度计划标识',
  scheduled_minute BIGINT NOT NULL COMMENT '最后已领取的逻辑分钟，Unix 秒除以 60',
  PRIMARY KEY (workspace_id, plan_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='按逻辑分钟防止重复派发';

-- +statement
CREATE TABLE pda.src_opr_pdg_run_check_f (
  workspace_id VARCHAR(288) NOT NULL COMMENT '来源环境工作区标识',
  engine_type VARCHAR(32) NOT NULL COMMENT '执行模式',
  target_id VARCHAR(256) NOT NULL COMMENT '完整运行的工作流或任务标识',
  run_no BIGINT UNSIGNED NOT NULL COMMENT '运行实例入队序号',
  revision_no BIGINT NOT NULL COMMENT '运行时的工作区版本',
  result_body LONGBLOB NOT NULL COMMENT '完整运行状态、时间和任务标识 JSON',
  PRIMARY KEY (workspace_id, engine_type, target_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='上线预检的最近完整运行摘要';
