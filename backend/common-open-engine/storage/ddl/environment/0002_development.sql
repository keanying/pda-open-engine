# ----------------------------------------------------------------------------
# 文件   : 0002_development.sql
# 用途   : 保存环境工作区和任务编辑状态
# 作者   : Codex
# 日期   : 2026-12-31
# 说明   : 工作区按版本提交。任务租约独立续期。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-31 | Codex  | 新建     | 保存环境工作区和任务编辑状态
# ----------------------------------------------------------------------------
# [INPUT]: 提交版本、对象索引、租约和流作业回执。
# [OUTPUT]: 保存环境工作区和任务编辑状态。
# [POS]: 工作区按版本提交。任务租约独立续期。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdg_workspace_f (
  workspace_no BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '工作区入库顺序',
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  summary_body LONGBLOB NOT NULL COMMENT '名称、版本和统计摘要 JSON',
  workspace_body LONGBLOB NOT NULL COMMENT '已提交的目录、工作流与任务 JSON',
  operation_body LONGBLOB NOT NULL COMMENT '调度和告警配置 JSON',
  query_body LONGBLOB NOT NULL COMMENT '已保存的开发查询 JSON',
  PRIMARY KEY (workspace_no),
  KEY idx_stage_order (stage_code,workspace_no),
  UNIQUE KEY uk_stage_workspace (stage_code, workspace_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据开发分环境工作区';

-- +statement
CREATE TABLE pda.src_opr_pdg_version_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  revision_no BIGINT NOT NULL COMMENT '已提交的开发版本号',
  author_id VARCHAR(96) NOT NULL COMMENT '提交账号或初始化来源',
  created_time BIGINT NOT NULL COMMENT '提交时间，Unix 毫秒',
  workspace_body LONGBLOB NOT NULL COMMENT '不可变的开发快照 JSON',
  PRIMARY KEY (stage_code, workspace_id, revision_no),
  KEY idx_author_time (author_id,created_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据开发工作区版本';

-- +statement
CREATE TABLE pda.src_opr_pdg_object_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  object_id VARCHAR(256) NOT NULL COMMENT '目录、任务或工作流标识',
  object_type VARCHAR(12) NOT NULL COMMENT '对象类型，folder 目录，task 任务，flow 工作流',
  object_name VARCHAR(512) NOT NULL COMMENT '对象名称',
  folder_id VARCHAR(256) NOT NULL COMMENT '父目录标识',
  object_body LONGBLOB NOT NULL COMMENT '单个对象的完整定义 JSON',
  PRIMARY KEY (stage_code, workspace_id, object_type, object_id),
  KEY idx_folder_objects (stage_code,workspace_id,folder_id,object_type),
  KEY idx_object_name (stage_code, workspace_id, object_type, object_name(120))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='开发对象索引与定义';

-- +statement
CREATE TABLE pda.src_opr_pdg_lease_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  asset_id VARCHAR(256) NOT NULL COMMENT '独占编辑对象标识',
  owner_id VARCHAR(96) NOT NULL COMMENT '占锁账号',
  owner_name VARCHAR(192) NOT NULL COMMENT '占锁人姓名',
  session_id VARCHAR(128) NOT NULL COMMENT '服务端会话摘要或网关账号标识',
  client_id VARCHAR(96) NOT NULL COMMENT '浏览器窗口标识',
  lease_token VARCHAR(96) NOT NULL COMMENT '本次独占编辑令牌',
  acquired_time BIGINT NOT NULL COMMENT '取得编辑权的时间，Unix 毫秒',
  expire_time BIGINT NOT NULL COMMENT '租约到期时间，Unix 毫秒',
  PRIMARY KEY (stage_code, workspace_id, asset_id),
  KEY idx_expire (expire_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据开发任务独占编辑租约';

-- +statement
CREATE TABLE pda.src_opr_pdg_stream_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  task_id VARCHAR(256) NOT NULL COMMENT '实时任务标识',
  job_id VARCHAR(256) NOT NULL COMMENT '云端 Oceanus 作业标识',
  revision_no BIGINT NOT NULL COMMENT '绑定的开发版本号',
  action_code VARCHAR(32) NOT NULL COMMENT '操作，start 启动，resume 恢复，pause 暂停，stop 停止，status 查状态',
  job_status VARCHAR(24) NOT NULL COMMENT 'new 新建，draft 草稿，changing 变更中，running 运行中，stopped 已停止，paused 已暂停，failed 失败，mismatch 版本不符，dispatching 派发中，starting 启动中，pausing 暂停中，stopping 停止中，uncertain 待核对',
  version_no BIGINT UNSIGNED NOT NULL COMMENT '云端作业版本号',
  receipt_body LONGBLOB NOT NULL COMMENT '云端执行回执 JSON',
  updated_time BIGINT NOT NULL COMMENT '回执更新时间，Unix 毫秒',
  PRIMARY KEY (stage_code, task_id),
  KEY idx_stream_job (job_id,updated_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='实时作业操作和回执';
