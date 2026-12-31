# ----------------------------------------------------------------------------
# 文件   : 0004_collections.sql
# 用途   : 分环境保存各模块的个人目录与业务记录
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 集合版本用于并发校验。每条记录有独立标识、名称和顺序。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 分环境保存各模块的个人目录与业务记录
# ----------------------------------------------------------------------------
# [INPUT]: 会话环境、身份来源、账号和有权限的集合。
# [OUTPUT]: 分环境保存各模块的个人目录与业务记录。
# [POS]: 集合版本用于并发校验。每条记录有独立标识、名称和顺序。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pda_collection_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码，与本库绑定一致',
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  account_id VARCHAR(96) NOT NULL COMMENT '所属平台账号',
  module_code VARCHAR(8) NOT NULL COMMENT '业务模块编码',
  collection_code VARCHAR(32) NOT NULL COMMENT '模块内的集合编码，如 queryTasks',
  format_version SMALLINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '记录结构版本，升级时与内容版本分开',
  revision_no BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '集合内容版本，用于并发更新检查',
  record_count INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '已保存的记录数，空集合也保留版本',
  created_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '首次保存时间',
  updated_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最近一次内容变更时间',
  PRIMARY KEY (stage_code,provider_type,account_id,module_code,collection_code),
  KEY idx_module_updated (module_code,collection_code,updated_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='账号在当前环境的业务集合版本与容量';

-- +statement
CREATE TABLE pda.src_opr_pda_record_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '所属环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '登录方式',
  account_id VARCHAR(96) NOT NULL COMMENT '所属平台账号',
  module_code VARCHAR(8) NOT NULL COMMENT '业务模块编码',
  collection_code VARCHAR(32) NOT NULL COMMENT '集合编码，与所属集合一致',
  record_id VARCHAR(96) NOT NULL COMMENT '稳定记录标识，支持原有数值和字符串标识',
  display_name VARCHAR(255) NOT NULL COMMENT '便于检索的业务名称或目录路径',
  sort_no INT UNSIGNED NOT NULL COMMENT '集合内的展示顺序，从零开始',
  record_body JSON NOT NULL COMMENT '该条记录的属性，不保存查询行集、认证凭据和审批决策',
  created_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '首次保存时间',
  updated_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '最后修改时间',
  PRIMARY KEY (stage_code,provider_type,account_id,module_code,collection_code,record_id),
  KEY idx_owner_sort (stage_code,provider_type,account_id,module_code,collection_code,sort_no),
  KEY idx_owner_name (stage_code,provider_type,account_id,module_code,collection_code,display_name(80))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='个人收藏、查询文件、模型、标签与服务目录记录';
