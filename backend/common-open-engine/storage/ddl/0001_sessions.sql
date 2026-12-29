# ----------------------------------------------------------------------------
# 文件   : 0001_sessions.sql
# 用途   : 创建统一登录会话表
# 作者   : Codex
# 日期   : 2026-12-28
# 说明   : 同一业务库下的主程序与独立服务共享登录。只保存令牌摘要。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-28 | Codex  | 新建     | 创建统一登录会话表
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 创建统一登录会话表
# [POS]: 后端启动时按版本执行。已执行的版本只读。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pds_session_f (
  session_digest CHAR(64) NOT NULL COMMENT '会话令牌的 SHA-256 摘要',
  account_id VARCHAR(96) NOT NULL COMMENT '平台账号标识',
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式，demo 本机演示，platform 平台账号',
  expire_time BIGINT NOT NULL COMMENT '会话过期时间，Unix 秒',
  PRIMARY KEY (session_digest),
  KEY idx_account_expire (account_id, provider_type, expire_time),
  KEY idx_expire (expire_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心统一登录会话';
