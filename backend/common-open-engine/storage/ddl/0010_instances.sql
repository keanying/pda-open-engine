# ----------------------------------------------------------------------------
# 文件   : 0010_instances.sql
# 用途   : 登记环境库身份和跨实例事务决策
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 同名库按实际实例区分。保留原绑定并在升级时补齐标识。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 登记环境库身份和跨实例事务决策
# ----------------------------------------------------------------------------
# [INPUT]: 已有的库绑定和跨实例事务标识。
# [OUTPUT]: 登记环境库身份和跨实例事务决策。
# [POS]: 同名库按实际实例区分。保留原绑定并在升级时补齐标识。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

ALTER TABLE pda.src_opr_pda_environment_f
  DROP INDEX uk_database_name,
  MODIFY COLUMN database_name VARCHAR(64) NOT NULL COMMENT '环境库名称，在目标实例内唯一',
  ADD COLUMN binding_id CHAR(32) DEFAULT NULL COMMENT '公共库和环境库共同保存的随机绑定标识',
  ADD UNIQUE KEY uk_binding_id (binding_id);

-- +statement
CREATE TABLE pda.src_opr_pda_decision_f (
  decision_no TINYINT UNSIGNED NOT NULL COMMENT '固定为 1，同一个公共库串行协调跨实例写入',
  transaction_id CHAR(32) NOT NULL COMMENT '本次跨实例事务标识，与各分支回执对应',
  decision_code VARCHAR(12) NOT NULL COMMENT 'rollback 表示未提交，commit 表示公共库已提交',
  branch_map JSON NOT NULL COMMENT '参与环境、实例 UUID 和库名，不保存连接凭据',
  updated_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最近一次决策时间',
  PRIMARY KEY (decision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='未清理的跨实例事务决策';
