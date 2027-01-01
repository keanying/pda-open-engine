# 文件   : 0009_data_audit.sql
# [INPUT]: PDS 可信账号、环境、申请单与 PDQ 终态。
# [OUTPUT]: 追加查询、授权流程与下载摘要。按账号或关联编号倒序检索。
# [POS]: 各环境独立迁移。禁止写入 SQL、行值、审批文本或凭据。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pds_audit_f (
  audit_no BIGINT NOT NULL AUTO_INCREMENT COMMENT '审计游标',
  provider_type VARCHAR(16) NOT NULL COMMENT '身份来源',
  stage_code VARCHAR(8) NOT NULL COMMENT '业务环境',
  action_time BIGINT NOT NULL COMMENT '操作时间，Unix 毫秒',
  actor_id VARCHAR(96) NOT NULL COMMENT '实际操作账号',
  account_id VARCHAR(96) NOT NULL COMMENT '查询人或申请人',
  action_code VARCHAR(16) NOT NULL COMMENT 'query 查询，submit 申请，approve 通过，reject 驳回，withdraw 撤回，revoke 回收，download 下载',
  result_code VARCHAR(16) NOT NULL COMMENT 'success 成功，denied 拒绝，failed 失败，canceled 取消，unknown 待核对',
  object_type VARCHAR(16) NOT NULL COMMENT '引擎、模型、补列、标签、运维或导出',
  object_name TEXT NOT NULL COMMENT '目录编码或导出格式，不含行值和任意别名',
  request_id VARCHAR(32) NOT NULL COMMENT '申请编号，查询事件为空',
  query_id VARCHAR(32) NOT NULL COMMENT '查询编号，查询与导出共用',
  field_count INT NOT NULL COMMENT '涉及列数',
  row_count INT NOT NULL COMMENT '结果或导出快照行数',
  elapsed_ms BIGINT NOT NULL COMMENT '查询耗时毫秒',
  PRIMARY KEY (audit_no),
  KEY idx_timeline (provider_type,stage_code,audit_no),
  KEY idx_account (provider_type,stage_code,account_id,audit_no),
  KEY idx_actor (provider_type,stage_code,actor_id,audit_no),
  KEY idx_request (provider_type,stage_code,request_id,audit_no),
  KEY idx_query (provider_type,stage_code,query_id,audit_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='安全中心查询与审批审计';
