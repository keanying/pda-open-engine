# 文件   : 0013_baseline_notices.sql
# [INPUT]: PDG 的每日基线、负责人账号与实例终态。
# [OUTPUT]: 按环境、工作区和账号保存告警、恢复摘要和已读版本。
# [POS]: 调度器更新事件。PDA 只读取本人消息。消息不含任务脚本与日志。
# [PROTOCOL]: Update this header on change, then check AGENTS.md

CREATE TABLE pda.src_opr_pdg_notice_f (
  notice_id CHAR(64) NOT NULL COMMENT '环境、工作区、基线、保障对象、负责人和当日截止时间的标识',
  stage_code VARCHAR(8) NOT NULL COMMENT '业务环境',
  workspace_id VARCHAR(288) NOT NULL COMMENT '工作区',
  account_id VARCHAR(96) NOT NULL COMMENT '负责人账号',
  business_day CHAR(10) NOT NULL COMMENT '调度时区的保障日期',
  changed_time BIGINT NOT NULL COMMENT '最近变化的 Unix 毫秒',
  read_time BIGINT NOT NULL DEFAULT 0 COMMENT '已读 Unix 毫秒，0 为未读',
  notice_body JSON NOT NULL COMMENT '告警原因、触发实例和恢复实例',
  PRIMARY KEY (notice_id),
  KEY idx_day (stage_code,workspace_id,business_day),
  KEY idx_inbox (stage_code,workspace_id,account_id,changed_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='基线负责人站内消息';
