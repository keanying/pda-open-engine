# ----------------------------------------------------------------------------
# 文件   : 0005_inspection.sql
# 用途   : 提供授权、工作区和运行实例的只读检索列
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 从原快照派生可读字段，保留历史版本和原始字节。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 提供授权、工作区和运行实例的只读检索列
# ----------------------------------------------------------------------------
# [INPUT]: 环境库保存的授权、申请、摘要和运行快照。
# [OUTPUT]: 提供授权、工作区和运行实例的只读检索列。
# [POS]: 从原快照派生可读字段，保留历史版本和原始字节。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

ALTER TABLE pda.src_opr_pds_access_f
  ADD COLUMN role_code VARCHAR(32) GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(policy_body USING utf8mb4),'$.roles[0]'))) VIRTUAL COMMENT '该版本授权时的角色，当前全局角色以平台库为准';

-- +statement
ALTER TABLE pda.src_opr_pds_request_f
  ADD COLUMN asset_code VARCHAR(256) GENERATED ALWAYS AS (LEFT(JSON_UNQUOTE(JSON_EXTRACT(CONVERT(request_body USING utf8mb4),'$.asset')),256)) VIRTUAL COMMENT '申请的模型、标签、导出或运维环境标识';

-- +statement
ALTER TABLE pda.src_opr_pdg_workspace_f
  ADD COLUMN workspace_name VARCHAR(255) GENERATED ALWAYS AS (LEFT(JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.name')),255)) VIRTUAL COMMENT '工作区显示名称',
  ADD COLUMN revision_no BIGINT UNSIGNED GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.revision'))) VIRTUAL COMMENT '开发内容版本',
  ADD COLUMN ops_revision_no BIGINT UNSIGNED GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.opsRevision'))) VIRTUAL COMMENT '调度与基线版本',
  ADD COLUMN query_revision_no BIGINT UNSIGNED GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.queryRevision'))) VIRTUAL COMMENT '开发查询版本',
  ADD COLUMN task_count BIGINT UNSIGNED GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.taskCount'))) VIRTUAL COMMENT '当前任务数量',
  ADD COLUMN flow_count BIGINT UNSIGNED GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(summary_body USING utf8mb4),'$.flowCount'))) VIRTUAL COMMENT '当前工作流数量';

-- +statement
ALTER TABLE pda.src_opr_pdg_run_f
  ADD COLUMN target_id VARCHAR(256) GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(run_body USING utf8mb4),'$.target'))) VIRTUAL COMMENT '运行目标，任务或工作流标识',
  ADD COLUMN run_status VARCHAR(24) GENERATED ALWAYS AS (IF(lost_status=1,'lost',JSON_UNQUOTE(JSON_EXTRACT(CONVERT(run_body USING utf8mb4),'$.status')))) VIRTUAL COMMENT '执行状态，失联标记优先',
  ADD COLUMN initiator_id VARCHAR(96) GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(run_body USING utf8mb4),'$.initiator.id'))) VIRTUAL COMMENT '手动运行账号，系统调度和无发起人记录为空',
  ADD COLUMN started_time BIGINT GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(run_body USING utf8mb4),'$.start'))) VIRTUAL COMMENT '开始时间，Unix 毫秒',
  ADD COLUMN finished_time BIGINT GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(run_body USING utf8mb4),'$.end'))) VIRTUAL COMMENT '完成时间，Unix 毫秒，未完成时为空';
