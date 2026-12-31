-- [INPUT]: 已选择的单个 StarRocks 环境库。
-- [OUTPUT]: 以批次和片号为主键保存有限大小的指标结果。
-- [POS]: 部署时由库管理员执行。应用只读写分片，元数据留在 MySQL。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
-- 先核对当前库与 metrics.<环境>.database 一致。
-- 副本数沿用集群设置。请勿与其他环境共用此表。
CREATE TABLE IF NOT EXISTS src_opr_pdt_result_f (
  batch_id VARCHAR(64) NOT NULL COMMENT '结果批次',
  part_no INT NOT NULL COMMENT '从零递增的分片序号',
  part_body VARCHAR(65536) NOT NULL COMMENT '结果 JSON 分片的 Base64 文本'
) ENGINE=OLAP
PRIMARY KEY (batch_id, part_no)
DISTRIBUTED BY HASH(batch_id) BUCKETS 8;
