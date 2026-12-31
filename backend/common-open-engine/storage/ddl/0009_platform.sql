# ----------------------------------------------------------------------------
# 文件   : 0009_platform.sql
# 用途   : 登记环境绑定，分离全站角色与环境授权
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 平台库保留原表。环境库有独立的版本序列。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 登记环境绑定，分离全站角色与环境授权
# ----------------------------------------------------------------------------
# [INPUT]: 原业务库的账号、授权历史和上线单。
# [OUTPUT]: 登记环境绑定，分离全站角色与环境授权。
# [POS]: 平台库保留原表。环境库有独立的版本序列。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pda_environment_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境标识，按平台启用顺序路由',
  database_name VARCHAR(64) NOT NULL COMMENT '同一实例的独立环境库名，首次绑定后禁止静默改指',
  bound_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '完成初始数据导入并绑定的时间',
  PRIMARY KEY (stage_code),
  UNIQUE KEY uk_database_name (database_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='平台环境与业务库绑定';

-- +statement
CREATE TABLE pda.src_opr_pds_role_f (
  provider_type VARCHAR(16) NOT NULL COMMENT '账号身份来源',
  account_id VARCHAR(96) NOT NULL COMMENT '管理员创建的账号标识',
  role_code VARCHAR(32) NOT NULL COMMENT '全站基础角色编码，模块和功能上限来自角色模板',
  role_revision BIGINT UNSIGNED NOT NULL COMMENT '最近一次变更角色的授权版本，早于此版本的环境授权失效',
  last_revision BIGINT UNSIGNED NOT NULL COMMENT '该账号在所有环境已分配的最大授权版本',
  actor_id VARCHAR(96) NOT NULL COMMENT '设置当前角色的管理员，历史迁移填 migration',
  updated_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '设置当前角色的时间',
  PRIMARY KEY (provider_type,account_id),
  KEY idx_role_members (provider_type,role_code,account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='平台账号基础角色和授权版本分配';

-- +statement
INSERT INTO pda.src_opr_pds_role_f(provider_type,account_id,role_code,role_revision,last_revision,actor_id)
SELECT a.provider_type,a.account_id,JSON_UNQUOTE(JSON_EXTRACT(CONVERT(p.policy_body USING utf8mb4),'$.roles[0]')),
       p.revision_no,p.revision_no,'migration'
FROM pda.src_opr_pds_account_f a JOIN pda.src_opr_pds_access_f p
  ON p.provider_type=a.provider_type AND p.account_id=a.account_id
WHERE p.revision_no=(SELECT MAX(v.revision_no) FROM pda.src_opr_pds_access_f v
  WHERE v.provider_type=a.provider_type AND v.account_id=a.account_id);

-- +statement
ALTER TABLE pda.src_opr_pdg_release_f
  ADD COLUMN applicant_id VARCHAR(96) GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(CONVERT(ticket_body USING utf8mb4),'$.applicant'))) STORED COMMENT '提交人账号，从冻结单据提取，供本人记录检索',
  ADD INDEX idx_applicant_created (applicant_id,source_code,created_time,ticket_id),
  ADD INDEX idx_source_status (source_code,ticket_status,created_time);

-- +statement
ALTER TABLE pda.src_opr_pdg_audit_f
  ADD INDEX idx_stage_audit (stage_code,audit_no);
