-- [INPUT]: 联调库的原始门票、编码对照、景区行政归属与退款。
-- [OUTPUT]: 归并收支流水后独立计算省、市、景区净额、去重买家和人均金额。
-- [POS]: 仅由 StarRocks 回归读取。它与主程序分表聚合后对齐键的实现相互独立。
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
WITH flows AS (
 SELECT c.scenic,t.buyer,t.cents FROM ticket t JOIN codes c ON c.poi=t.poi
 UNION ALL SELECT scenic,NULL,-cents FROM returned
), facts AS (
 SELECT r.province,r.city,f.scenic,f.buyer,f.cents FROM flows f JOIN region r ON f.scenic=r.scenic
), lvls AS (
 SELECT 'province' AS lvl,province,NULL AS city,NULL AS scenic,buyer,cents FROM facts
 UNION ALL SELECT 'city',province,city,NULL,buyer,cents FROM facts
 UNION ALL SELECT 'scenic',province,city,scenic,buyer,cents FROM facts
)
SELECT lvl,province,city,scenic,SUM(cents) AS net, COUNT(DISTINCT buyer) AS buyers,
 ROUND(CAST(SUM(cents) AS DECIMAL(32,12)) / NULLIF(COUNT(DISTINCT buyer),0),10) AS per
FROM lvls GROUP BY lvl,province,city,scenic ORDER BY lvl,province,city,scenic;
