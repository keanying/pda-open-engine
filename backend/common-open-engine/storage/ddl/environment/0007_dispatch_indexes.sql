# ----------------------------------------------------------------------------
# 文件   : 0007_dispatch_indexes.sql
# 用途   : 按工作区检索运行记录与基线结果，按授权版本读取有效申请
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 环境库按实例列表、失联回收和授权复核的查询顺序建索引。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 按工作区检索运行记录与基线结果，按授权版本读取有效申请
# ----------------------------------------------------------------------------
# [INPUT]: 0001 权限申请、0003 运行实例与基线结果。
# [OUTPUT]: 按工作区检索运行记录与基线结果，按授权版本读取有效申请。
# [POS]: 环境库按实例列表、失联回收和授权复核的查询顺序建索引。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

ALTER TABLE pda.src_opr_pdg_run_f
  DROP INDEX idx_workspace_run,
  DROP INDEX idx_live_plan,
  DROP INDEX idx_live_heartbeat,
  ADD INDEX idx_workspace_history (workspace_id, live_status DESC, run_no DESC, plan_id),
  ADD INDEX idx_workspace_heartbeat (workspace_id, live_status, heartbeat_time);

-- +statement
ALTER TABLE pda.src_opr_pdg_outcome_f
  DROP INDEX idx_finished_time,
  ADD INDEX idx_outcome_latest (workspace_id, engine_type, finished_time DESC, target_id),
  ADD INDEX idx_outcome_expiry (workspace_id, finished_time);

-- +statement
ALTER TABLE pda.src_opr_pds_request_f
  DROP INDEX idx_request_account,
  ADD INDEX idx_grant_revision (provider_type, account_id, request_state, revision_no, expire_time);
