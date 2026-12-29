# ----------------------------------------------------------------------------
# 文件   : 0002_workspace.sql
# 用途   : 创建工作区、编辑锁与发布业务表
# 作者   : Codex
# 日期   : 2026-12-28
# 说明   : 使用非分区业务表。快照保留原始字节。
# ----------------------------------------------------------------------------
# 变更记录:
# ----------------------------------------------------------------------------
# 序号 | 日期       | 变更人 | 变更类型 | 变更说明
# -----|------------|--------|----------|-------------------------------------
# 1    | 2026-12-28 | Codex  | 新建     | 创建工作区、编辑锁与发布业务表
# ----------------------------------------------------------------------------
# [INPUT]: data.mysql.database 指定业务库。模板默认库名为 pda。
# [OUTPUT]: 创建工作区、编辑锁与发布业务表
# [POS]: 后端启动时按版本执行。已执行的版本只读。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdg_origin_f (
  seed_no TINYINT UNSIGNED NOT NULL COMMENT '初始化批次号，固定为 1',
  seed_body LONGBLOB NOT NULL COMMENT '初始化工作区与元数据的原始 JSON',
  PRIMARY KEY (seed_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据开发工作区初始快照';

-- +statement
CREATE TABLE pda.src_opr_pdg_stage_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  PRIMARY KEY (stage_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='已初始化的数据开发环境';

-- +statement
CREATE TABLE pda.src_opr_pdg_workspace_f (
  workspace_no BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '工作区入库顺序',
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区标识',
  summary_body LONGBLOB NOT NULL COMMENT '名称、版本和统计摘要 JSON',
  workspace_body LONGBLOB NOT NULL COMMENT '已提交的目录、工作流与任务 JSON',
  operation_body LONGBLOB NOT NULL COMMENT '调度和告警配置 JSON',
  query_body LONGBLOB NOT NULL COMMENT '已保存的开发查询 JSON',
  PRIMARY KEY (workspace_no),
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
  PRIMARY KEY (stage_code, workspace_id, revision_no)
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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='任务和工作流独占编辑租约';

-- +statement
CREATE TABLE pda.src_opr_pdg_release_f (
  ticket_id VARCHAR(64) NOT NULL COMMENT '上线单标识',
  source_code VARCHAR(8) NOT NULL COMMENT '源环境，dev 开发，pre 预发',
  target_code VARCHAR(8) NOT NULL COMMENT '目标环境，pre 预发，prod 生产',
  created_time BIGINT NOT NULL COMMENT '提交时间，Unix 毫秒',
  ticket_status VARCHAR(16) NOT NULL COMMENT '状态，pending 待审批，approved 待发布，rejected 已驳回，withdrawn 已撤回，deployed 已发布',
  ticket_body LONGBLOB NOT NULL COMMENT '申请信息和审批轨迹 JSON',
  bundle_body LONGBLOB NOT NULL COMMENT '提交时冻结的变更清单与目标快照 JSON',
  PRIMARY KEY (ticket_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='工作流与任务上线审批单';

-- +statement
CREATE TABLE pda.src_opr_pdg_audit_f (
  audit_no BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '操作流水号',
  action_time BIGINT NOT NULL COMMENT '操作时间，Unix 毫秒',
  actor_id VARCHAR(96) NOT NULL COMMENT '执行账号',
  stage_code VARCHAR(8) NOT NULL COMMENT '环境，dev 开发，pre 预发，prod 生产',
  subject_id VARCHAR(512) NOT NULL COMMENT '操作对象标识',
  action_code VARCHAR(96) NOT NULL COMMENT '动作，acquire 占锁，take 抢锁，submit 提交，approve 通过，reject 驳回，withdraw 撤回，deploy 发布，oceanus.start 启动，oceanus.resume 恢复，oceanus.pause 暂停，oceanus.stop 停止，oceanus.status 查状态',
  action_detail LONGTEXT NOT NULL COMMENT '操作结果或变更说明',
  PRIMARY KEY (audit_no),
  KEY idx_stage_time (stage_code, action_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据开发变更与上线审计流水';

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
  PRIMARY KEY (stage_code, task_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='实时作业操作和回执';
