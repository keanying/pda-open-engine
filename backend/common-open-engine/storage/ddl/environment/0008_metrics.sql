# 文件   : 0008_metrics.sql
# [INPUT]: 已认证的环境、指标发布版本以及服务订阅。
# [OUTPUT]: 指标定义与服务快照、批次指针、调用凭据摘要、订阅版本及审计摘要。
# [POS]: 按环境迁移，调度按任务或服务版本切换批次。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdt_plan_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  plan_type VARCHAR(16) NOT NULL COMMENT 'metric 指标、job 计算任务、service 服务',
  plan_code VARCHAR(128) NOT NULL COMMENT '指标、任务或接口编码',
  revision_no BIGINT NOT NULL COMMENT '递增版本号',
  owner_id VARCHAR(96) NOT NULL COMMENT '首次登记人',
  author_id VARCHAR(96) NOT NULL COMMENT '本次发布人',
  created_ms BIGINT NOT NULL COMMENT '发布时间戳毫秒',
  plan_body JSON NOT NULL COMMENT '本版本结构化定义或冻结的完整指标依赖',
  catalog_seq BIGINT NULL COMMENT '仅指标登记使用的目录变更序号',
  UNIQUE KEY uk_catalog_seq (stage_code,provider_type,catalog_seq),
  PRIMARY KEY (stage_code,provider_type,plan_type,plan_code,revision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='指标与服务发布历史';

-- +statement
CREATE TABLE pda.src_opr_pdd_credential_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  account_id VARCHAR(96) NOT NULL COMMENT '绑定的调用账号',
  key_digest CHAR(64) NOT NULL COMMENT '随机调用凭据的 SHA256 摘要',
  PRIMARY KEY (stage_code,provider_type,account_id),
  UNIQUE KEY uk_digest (stage_code,provider_type,key_digest)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='环境独立的接口凭据';

-- +statement
CREATE TABLE pda.src_opr_pdd_subscription_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  api_code VARCHAR(128) NOT NULL COMMENT '接口编码',
  account_id VARCHAR(96) NOT NULL COMMENT '被授权的调用账号',
  revision_no BIGINT NOT NULL COMMENT '订阅固定到单个发布版本',
  grantor_id VARCHAR(96) NOT NULL COMMENT '授权账号',
  PRIMARY KEY (stage_code,provider_type,api_code,account_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='数据服务调用范围';

-- +statement
CREATE TABLE pda.src_opr_pdt_refresh_f (
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  plan_type VARCHAR(16) NOT NULL COMMENT '计算任务或服务',
  plan_code VARCHAR(128) NOT NULL COMMENT '任务或服务编码',
  revision_no BIGINT NOT NULL COMMENT '任务或服务版本',
  claim_ms BIGINT NOT NULL COMMENT '刷新任务领取时间',
  batch_id VARCHAR(64) NOT NULL COMMENT '最新成功批次',
  scope_hash VARCHAR(64) NOT NULL COMMENT '口径与行范围摘要',
  ready_ms BIGINT NOT NULL COMMENT '最新成功计算起始时刻',
  run_state VARCHAR(16) NOT NULL COMMENT '运行中、成功或失败',
  PRIMARY KEY (stage_code,provider_type,plan_type,plan_code,revision_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='调度领取及已完成批次';

-- +statement
CREATE TABLE pda.src_opr_pdt_audit_f (
  audit_no BIGINT NOT NULL AUTO_INCREMENT COMMENT '审计游标',
  stage_code VARCHAR(8) NOT NULL COMMENT '环境编码',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  action_ms BIGINT NOT NULL COMMENT '开始时间戳毫秒',
  actor_id VARCHAR(96) NOT NULL COMMENT '操作账号',
  action_code VARCHAR(32) NOT NULL COMMENT '操作类型',
  subject_id VARCHAR(128) NOT NULL COMMENT '操作对象编码',
  target_id VARCHAR(96) NOT NULL COMMENT '订阅的目标账号',
  revision_no BIGINT NOT NULL COMMENT '任务或接口版本',
  http_status INT NOT NULL COMMENT 'HTTP 状态码',
  result_code INT NOT NULL COMMENT '接口返回码',
  elapsed_ms BIGINT NOT NULL COMMENT '耗时毫秒',
  trace_id VARCHAR(64) NOT NULL COMMENT '请求或调用追踪号',
  PRIMARY KEY (audit_no),
  KEY idx_actor (stage_code,provider_type,actor_id,audit_no),
  KEY idx_action (stage_code,provider_type,action_code,audit_no),
  KEY idx_subject (stage_code,provider_type,subject_id,audit_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='指标及服务操作审计';
