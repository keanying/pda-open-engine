# ----------------------------------------------------------------------------
# 文件   : 0000_history.sql
# 用途   : 创建平台结构版本记录表
# 作者   : Codex
# 日期   : 2026-12-28
# 说明   : 版本按文件名升序执行。记录每个成功完成的脚本。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-28 | Codex  | 新建     | 创建平台结构版本记录表
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 创建平台结构版本记录表
# [POS]: 后端在核对历史版本前创建此表。已有版本表时保留原记录。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE IF NOT EXISTS pda.src_opr_pda_schema_version_f (
  version_no INT UNSIGNED NOT NULL COMMENT '递增的结构版本号',
  script_name VARCHAR(160) NOT NULL COMMENT '迁移脚本文件名',
  script_digest CHAR(64) NOT NULL COMMENT '脚本内容的 SHA-256 摘要',
  migration_status VARCHAR(12) NOT NULL COMMENT '迁移状态，applying 执行中或待检查，applied 已完成',
  applied_time DATETIME(3) NULL COMMENT '脚本完成时间',
  PRIMARY KEY (version_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据平台业务库结构版本记录';
