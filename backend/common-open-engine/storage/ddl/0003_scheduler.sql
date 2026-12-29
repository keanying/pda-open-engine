# ----------------------------------------------------------------------------
# 文件   : 0003_scheduler.sql
# 用途   : 创建实例、基线摘要和调度防重表
# 作者   : Codex
# 日期   : 2026-12-28
# 说明   : 以工作区和调度计划隔离运行记录。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-28 | Codex  | 新建     | 创建实例、基线摘要和调度防重表
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 创建实例、基线摘要和调度防重表
# [POS]: 后端启动时按版本执行。已执行的版本只读。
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
  PRIMARY KEY (workspace_id, engine_type, target_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='基线所需的当日运行结果摘要';

-- +statement
CREATE TABLE pda.src_opr_pdg_tick_f (
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  plan_id VARCHAR(256) NOT NULL COMMENT '调度计划标识',
  scheduled_minute BIGINT NOT NULL COMMENT '最后已领取的逻辑分钟，Unix 秒除以 60',
  PRIMARY KEY (workspace_id, plan_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='按逻辑分钟防止重复派发';
