-- [INPUT]: 本机独立 StarRocks 库。门票与退款数据取自 shared/samples/geography.sql。
-- [OUTPUT]: 创建五张景区样本表及两张分月对账表。使用主键隔离重复装载。
-- [POS]: 仅用于本地联调，结果表复用 docs/指标结果表.sql。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
CREATE TABLE IF NOT EXISTS ticket (
  poi VARCHAR(16) NOT NULL, buyer VARCHAR(32) NOT NULL, cents BIGINT
) PRIMARY KEY(poi,buyer) DISTRIBUTED BY HASH(poi) BUCKETS 1;

CREATE TABLE IF NOT EXISTS returned (
  scenic VARCHAR(16) NOT NULL, cents BIGINT
) PRIMARY KEY(scenic) DISTRIBUTED BY HASH(scenic) BUCKETS 1;

CREATE TABLE IF NOT EXISTS codes (
  poi VARCHAR(16) NOT NULL, scenic VARCHAR(16)
) PRIMARY KEY(poi) DISTRIBUTED BY HASH(poi) BUCKETS 1;

CREATE TABLE IF NOT EXISTS region (
  scenic VARCHAR(16) NOT NULL, city VARCHAR(64), province VARCHAR(64)
) PRIMARY KEY(scenic) DISTRIBUTED BY HASH(scenic) BUCKETS 1;

CREATE TABLE IF NOT EXISTS target (
  city VARCHAR(64) NOT NULL, amount BIGINT
) PRIMARY KEY(city) DISTRIBUTED BY HASH(city) BUCKETS 1;

CREATE TABLE IF NOT EXISTS day_trade (
  sold_on DATE NOT NULL, city VARCHAR(64) NOT NULL, amount DECIMAL(22,2)
) PRIMARY KEY(sold_on,city) DISTRIBUTED BY HASH(sold_on) BUCKETS 1;

CREATE TABLE IF NOT EXISTS month_plan (
  month_key VARCHAR(7) NOT NULL, city VARCHAR(64) NOT NULL, amount DECIMAL(22,2)
) PRIMARY KEY(month_key,city) DISTRIBUTED BY HASH(month_key) BUCKETS 1;
