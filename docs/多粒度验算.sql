-- [INPUT]: 内置模拟支付、退款、景区归属和城市目标。所有金额单位为分。
-- [OUTPUT]: 同一批次下的景区日、景区月、城市月与渠道月结果。
-- [POS]: 供标签计算与多粒度存储评审稿验算，只读，不连接项目数据源。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
WITH payments AS (
  SELECT 'M1' AS merchant, 'A' AS scenic, '2026-07-01' AS day_key,
         'web' AS channel, 'P1' AS order_id, 'U1' AS buyer, 10000 AS cents
  UNION ALL SELECT 'M1','A','2026-07-01','app','P2','U2',5000
  UNION ALL SELECT 'M1','A','2026-07-02','web','P3','U1',7000
  UNION ALL SELECT 'M1','B','2026-07-02','app','P4','U1',3000
  UNION ALL SELECT 'M1','B','2026-07-02','web','P5','U3',5000
  UNION ALL SELECT 'M2','A','2026-07-01','web','P6','U9',90000
  UNION ALL SELECT 'M1','A','2026-08-01','web','P7','U8',80000
), refunds AS (
  SELECT 'M1' AS merchant, 'A' AS scenic, '2026-07-02' AS day_key, 2000 AS cents
  UNION ALL SELECT 'M1','B','2026-07-03',500
), mapping AS (
  SELECT 'M1' AS merchant, 'A' AS scenic, 'C' AS city
  UNION ALL SELECT 'M1','B','C'
), targets AS (
  SELECT 'M1' AS merchant, 'C' AS city, '2026-07' AS month_key, 50000 AS target_cents
), p AS (
  SELECT a.*, m.city, substr(a.day_key,1,7) AS month_key
  FROM payments a JOIN mapping m ON m.merchant=a.merchant AND m.scenic=a.scenic
  WHERE a.merchant='M1' AND a.day_key>='2026-07-01' AND a.day_key<'2026-08-01'
), r AS (
  SELECT a.*, m.city, substr(a.day_key,1,7) AS month_key
  FROM refunds a JOIN mapping m ON m.merchant=a.merchant AND m.scenic=a.scenic
  WHERE a.merchant='M1' AND a.day_key>='2026-07-01' AND a.day_key<'2026-08-01'
), pay_base AS (
  SELECT merchant,city,scenic,day_key,month_key,channel,
         sum(cents) AS paid, count(*) AS orders
  FROM p GROUP BY merchant,city,scenic,day_key,month_key,channel
), refund_base AS (
  SELECT merchant,city,scenic,day_key,month_key,sum(cents) AS refunded
  FROM r GROUP BY merchant,city,scenic,day_key,month_key
), flows AS (
  -- 对齐可加量。退款不按渠道分摊。未发生交易的分支按已完成批次补零。
  SELECT merchant,city,scenic,day_key,month_key,paid,orders,0 AS refunded FROM pay_base
  UNION ALL
  SELECT merchant,city,scenic,day_key,month_key,0,0,refunded FROM refund_base
), totals AS (
  SELECT 'scenic_day' AS grain, merchant,scenic AS entity,day_key AS period_key,
         sum(paid) AS paid,sum(orders) AS orders,sum(refunded) AS refunded
  FROM flows GROUP BY merchant,scenic,day_key
  UNION ALL
  SELECT 'scenic_month',merchant,scenic,month_key,sum(paid),sum(orders),sum(refunded)
  FROM flows GROUP BY merchant,scenic,month_key
  UNION ALL
  SELECT 'city_month',merchant,city,month_key,sum(paid),sum(orders),sum(refunded)
  FROM flows GROUP BY merchant,city,month_key
  UNION ALL
  SELECT 'channel_month',merchant,channel,month_key,sum(paid),sum(orders),NULL
  FROM pay_base GROUP BY merchant,channel,month_key
), people AS (
  -- 按最终粒度去重。这里用交易明细作为正确性基线。
  SELECT 'scenic_day' AS grain,merchant,scenic AS entity,day_key AS period_key,
         count(distinct buyer) AS buyers FROM p GROUP BY merchant,scenic,day_key
  UNION ALL
  SELECT 'scenic_month',merchant,scenic,month_key,count(distinct buyer)
  FROM p GROUP BY merchant,scenic,month_key
  UNION ALL
  SELECT 'city_month',merchant,city,month_key,count(distinct buyer)
  FROM p GROUP BY merchant,city,month_key
  UNION ALL
  SELECT 'channel_month',merchant,channel,month_key,count(distinct buyer)
  FROM p GROUP BY merchant,channel,month_key
)
SELECT t.grain,t.merchant,t.entity,t.period_key,t.paid,t.orders,
       coalesce(b.buyers,0) AS buyers,t.refunded,t.paid-t.refunded AS net,
       round(1.0*t.paid/nullif(t.orders,0),2) AS avg_order,
       g.target_cents,round(1.0*t.paid/nullif(g.target_cents,0),4) AS progress
FROM totals t
LEFT JOIN people b ON b.grain=t.grain AND b.merchant=t.merchant
 AND b.entity=t.entity AND b.period_key=t.period_key
LEFT JOIN targets g ON t.grain='city_month' AND g.merchant=t.merchant
 AND g.city=t.entity AND g.month_key=t.period_key
ORDER BY t.grain,t.merchant,t.entity,t.period_key;
