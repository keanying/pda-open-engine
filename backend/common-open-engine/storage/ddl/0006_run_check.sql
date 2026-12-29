# ----------------------------------------------------------------------------
# 文件   : 0006_run_check.sql
# 用途   : 记录移出运行日志的最近完整运行结果
# 作者   : Codex
# 日期   : 2026-12-29
# 说明   : 按工作区、执行模式和目标隔离，不保存代码和日志。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-29 | Codex  | 新建     | 记录移出运行日志的最近完整运行结果
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 记录移出运行日志的最近完整运行结果
# [POS]: 后端启动时按版本执行。已执行的版本只读。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdg_run_check_f (
  workspace_id VARCHAR(288) NOT NULL COMMENT '来源环境工作区标识',
  engine_type VARCHAR(32) NOT NULL COMMENT '执行模式',
  target_id VARCHAR(256) NOT NULL COMMENT '完整运行的工作流或任务标识',
  run_no BIGINT UNSIGNED NOT NULL COMMENT '运行实例入队序号',
  revision_no BIGINT NOT NULL COMMENT '运行时的工作区版本',
  result_body LONGBLOB NOT NULL COMMENT '完整运行状态、时间和任务标识 JSON',
  PRIMARY KEY (workspace_id, engine_type, target_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='上线预检的最近完整运行摘要';
