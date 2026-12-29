# ----------------------------------------------------------------------------
# 文件   : 0007_account_access.sql
# 用途   : 持久化 PDS 新增账号及模块、角色和数据授权
# 作者   : Codex
# 日期   : 2026-12-29
# 说明   : 登录方式隔离账号。授权逐版追加，历史记录不含口令。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-29 | Codex  | 新建     | 新增账号与授权版本
# ----------------------------------------------------------------------------
# [INPUT]: 业务库连接与统一身份提供方。
# [OUTPUT]: 保存管理员创建的账号和全部账号的授权快照。
# [POS]: 预置账号仍由身份配置维护。授权表只追加，不覆盖历史。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pds_account_f (
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  account_id VARCHAR(96) NOT NULL COMMENT '账号标识',
  display_name VARCHAR(64) NOT NULL COMMENT '显示姓名',
  password_hash VARBINARY(80) NULL COMMENT '仅平台密码模式保存 bcrypt 哈希',
  PRIMARY KEY (provider_type, account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心新增账号';

-- +statement
CREATE TABLE pda.src_opr_pds_access_f (
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  account_id VARCHAR(96) NOT NULL COMMENT '授权账号，包含身份配置中的预置账号',
  revision_no BIGINT UNSIGNED NOT NULL COMMENT '账号授权版本，首次写入为 1',
  policy_body MEDIUMBLOB NOT NULL COMMENT '模块、业务角色和数据授权 JSON',
  actor_id VARCHAR(96) NOT NULL COMMENT '操作管理员账号',
  updated_time BIGINT NOT NULL COMMENT '操作时间，Unix 毫秒',
  PRIMARY KEY (provider_type, account_id, revision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心账号授权历史';
