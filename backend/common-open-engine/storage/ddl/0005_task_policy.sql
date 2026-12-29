# ----------------------------------------------------------------------------
# 文件   : 0005_task_policy.sql
# 用途   : 记录 PDS 新建开发任务配置版本
# 作者   : Codex
# 日期   : 2026-12-29
# 说明   : 全部环境共用最新版本。已提交任务保留原有类型与引擎。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-29 | Codex  | 新建     | 记录 PDS 新建开发任务配置版本
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 新增任务配置表与审计索引。补充全局操作注释。
# [POS]: 后端启动时按版本执行。已执行的版本只读。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pds_task_policy_f (
  revision_no BIGINT UNSIGNED NOT NULL COMMENT '配置版本号，首个保存版本为 1',
  policy_body BLOB NOT NULL COMMENT '启用的任务类型与 SQL 执行引擎 JSON，空列表表示全部停用',
  actor_id VARCHAR(96) NOT NULL COMMENT '保存配置的平台管理员账号',
  updated_time BIGINT NOT NULL COMMENT '保存时间，Unix 毫秒',
  PRIMARY KEY (revision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='全局新建开发任务配置版本';

-- +statement
ALTER TABLE pda.src_opr_pdg_audit_f
  MODIFY COLUMN stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产，global 平台全局',
  MODIFY COLUMN action_code VARCHAR(96) NOT NULL COMMENT '动作，acquire 占锁，take 抢锁，submit 提交，approve 通过，reject 驳回，withdraw 撤回，deploy 发布，oceanus.start 启动，oceanus.resume 恢复，oceanus.pause 暂停，oceanus.stop 停止，oceanus.status 查状态，taskPolicy.update 新建任务配置变更',
  ADD INDEX idx_actor_audit (actor_id, audit_no);
