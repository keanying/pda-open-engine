# ----------------------------------------------------------------------------
# 文件   : 0008_permission_requests.sql
# 用途   : 保存数据、导出与环境运维申请及处理记录
# 作者   : Codex
# 日期   : 2026-12-29
# 说明   : 同一权限范围仅保留一份待批或生效申请。撤销或到期释放占用。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-29 | Codex  | 新建     | 新增权限申请与操作历史
# ----------------------------------------------------------------------------
# [INPUT]: 登录来源、申请账号、授权版本及服务端查询预览。
# [OUTPUT]: 按来源和本人隔离申请。审批列表不读取导出内容。
# [POS]: PDS 与 PDG、PDQ 共用的授权凭据。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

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
  KEY idx_request_expire (provider_type, expire_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心权限申请';
