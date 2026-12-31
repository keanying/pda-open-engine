# ----------------------------------------------------------------------------
# 文件   : 0001_access.sql
# 用途   : 绑定当前环境并保存授权、申请与导出
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 每个环境独立执行。业务授权不跨库复制。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 绑定当前环境并保存授权、申请与导出
# ----------------------------------------------------------------------------
# [INPUT]: 平台库名、当前环境与经过校验的账号。
# [OUTPUT]: 绑定当前环境并保存授权、申请与导出。
# [POS]: 每个环境独立执行。业务授权不跨库复制。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pda_binding_f (
  binding_no TINYINT UNSIGNED NOT NULL COMMENT '单例行，固定为 1',
  platform_name VARCHAR(64) NOT NULL COMMENT '首次绑定的平台公共库名',
  stage_code VARCHAR(8) NOT NULL COMMENT '本库所属环境',
  bound_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '绑定建立时间',
  PRIMARY KEY (binding_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='环境库归属，防止不同平台或环境混用';

-- +statement
CREATE TABLE pda.src_opr_pds_access_f (
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  account_id VARCHAR(96) NOT NULL COMMENT '授权账号，包含身份配置中的预置账号',
  revision_no BIGINT UNSIGNED NOT NULL COMMENT '账号授权版本，首次写入为 1',
  policy_body MEDIUMBLOB NOT NULL COMMENT '模块、业务角色和数据授权 JSON',
  actor_id VARCHAR(96) NOT NULL COMMENT '操作管理员账号',
  updated_time BIGINT NOT NULL COMMENT '操作时间，Unix 毫秒',
  PRIMARY KEY (provider_type, account_id, revision_no),
  KEY idx_actor_time (provider_type,actor_id,updated_time),
  KEY idx_access_time (provider_type,updated_time,account_id,revision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心账号授权历史';

-- +statement
CREATE TABLE pda.src_opr_pds_request_f (
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  request_id CHAR(32) NOT NULL COMMENT '申请编号',
  account_id VARCHAR(96) NOT NULL COMMENT '申请人',
  revision_no BIGINT UNSIGNED NOT NULL COMMENT '申请时账号授权版本',
  request_type VARCHAR(16) NOT NULL COMMENT '模型、标签、导出或运维',
  claim_key VARCHAR(128) NULL COMMENT '防止重复申请，结束时释放',
  request_state VARCHAR(16) NOT NULL COMMENT '申请当前状态',
  request_body MEDIUMBLOB NOT NULL COMMENT '申请范围与逐次处理记录',
  created_time BIGINT NOT NULL COMMENT '申请时间，Unix 毫秒',
  expire_time BIGINT NOT NULL COMMENT '失效时间，Unix 毫秒，零表示尚未生效',
  export_body MEDIUMBLOB NULL COMMENT '已授权查询预览的限时导出副本',
  PRIMARY KEY (provider_type, request_id),
  UNIQUE KEY uk_active_request (provider_type, account_id, revision_no, claim_key),
  KEY idx_request_account (provider_type, account_id, request_state, expire_time),
  KEY idx_request_kind (provider_type, request_type, created_time),
  KEY idx_request_queue (provider_type,request_state,created_time,request_id),
  KEY idx_owner_created (provider_type,account_id,created_time,request_id),
  KEY idx_request_expire (provider_type, expire_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心权限申请';
