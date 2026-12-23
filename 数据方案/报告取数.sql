-- [INPUT]: report 库的通用明细和游客明细，景区维表 dim_prd_scenic_base_yr_f，节假日日历 dim_holiday（要新建）
-- [OUTPUT]: 两份行业报告要导入的 CSV。每段查询导出一份，列名不能改
-- [POS]: 经营分析方案的取数脚本。只按表结构写成，还没有在真实库上跑过
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
--
-- 跑之前先确认（标了【待确认】的地方都要改成真实情况）：
-- 1. 去重：暂时只排除套票、捆绑票的子票。上下级商户如果各记一笔，要再加条件只留一层
-- 2. 金额单位：暂按“分”，除以 100 换成元。如果库里就是元，去掉 / 100
-- 3. 景区维表：没拿到建表语句，下面的字段名是假设的
-- 4. 对外使用前，把景区名称换成代号

-- ============ 年度报告 1：景区月数据 ============
SELECT YEAR(c.operated_at) AS `年`, MONTH(c.operated_at) AS `月`,
       d.scenic_name AS `景区`, d.province AS `省`, d.city AS `市`, d.scenic_type AS `业态`, d.scenic_level AS `等级`,  -- 【待确认】维表字段名
       COUNT(DISTINCT IF(c.pay_count > 0, c.order_no, NULL)) AS `订单数`,
       SUM(IFNULL(c.pay_count, 0)) AS `出票数`,
       SUM(IFNULL(c.verify_count, 0)) AS `核销票数`,
       SUM(c.pay_people_num) AS `人数`,
       SUM(IFNULL(c.pay_sale_price, 0)) / 100 AS `GMV`,  -- 【待确认】金额单位
       SUM(IFNULL(c.cancel_sale_price, 0) + IFNULL(c.revoke_sale_price, 0) + IFNULL(c.after_sale_price, 0)) / 100 AS `退款金额`
FROM report.r_report_dwm_common c
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.poi_id = c.poi_id  -- 【待确认】库名和关联字段
WHERE c.operated_at >= '2024-01-01' AND c.operated_at < '2026-12-01'  -- 只取整月
  AND IFNULL(c.pack_type, 0) <> 2 AND IFNULL(c.show_bind_type, 0) <> 2  -- 【待确认】去重规则
GROUP BY 1, 2, 3, 4, 5, 6, 7;

-- ============ 年度报告 2：渠道、年龄、出行人数 ============
-- 渠道现在是编码，要换成中文名【待确认】。产品、客源、提前购票按同样的四列追加
SELECT YEAR(operated_at) AS `年`, '渠道（净收入）' AS `类别`, CAST(sale_channel AS STRING) AS `名称`,
       SUM(IFNULL(pay_sale_price, 0) - IFNULL(cancel_sale_price, 0) - IFNULL(revoke_sale_price, 0) - IFNULL(after_sale_price, 0)) / 100 AS `数值`
FROM report.r_report_dwm_common
WHERE operated_at >= '2025-01-01' AND operated_at < '2026-12-01' AND MONTH(operated_at) <= 11
  AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
SELECT YEAR(operated_at), '年龄（游客数）',
       CASE WHEN age <= 17 THEN '0–17 岁' WHEN age <= 27 THEN '18–27 岁' WHEN age <= 40 THEN '28–40 岁' WHEN age <= 60 THEN '41–60 岁' ELSE '60 岁以上' END,
       SUM(`count`)
FROM report.r_report_dwm_tourist
WHERE operated_at >= '2025-01-01' AND operated_at < '2026-12-01' AND MONTH(operated_at) <= 11
  AND operate_type = 1 AND age > 0
  AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
SELECT y, '出行人数（订单数）', CASE WHEN n = 1 THEN '1 人' WHEN n = 2 THEN '2 人' WHEN n < 10 THEN '3–9 人' ELSE '10 人以上' END, COUNT(*)
FROM (SELECT YEAR(operated_at) AS y, order_no, SUM(pay_people_num) AS n
      FROM report.r_report_dwm_common
      WHERE operated_at >= '2025-01-01' AND operated_at < '2026-12-01' AND MONTH(operated_at) <= 11 AND pay_count > 0
        AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
      GROUP BY 1, 2) o
WHERE n > 0
GROUP BY 1, 2, 3;

-- ============ 节假日报告的日历 ============
-- 每个日期一行。2025 年中秋和国庆连放 8 天，统一记为“国庆”
-- CREATE TABLE report.dim_holiday (dt DATE, holiday VARCHAR(20)) ... 其中 holiday 取：元旦、春节、清明、五一、端午、中秋、国庆

-- ============ 节假日报告 1：景区假期数据 ============
WITH cal AS (  -- 有交易的日期都算进来，不在日历里的就是平日
  SELECT t.dt, YEAR(t.dt) AS y, IFNULL(h.holiday, '平日') AS holiday
  FROM (SELECT DISTINCT DATE(operated_at) AS dt FROM report.r_report_dwm_common
        WHERE operated_at >= '2025-01-01' AND operated_at < '2026-12-01') t
  LEFT JOIN report.dim_holiday h ON h.dt = t.dt),
days AS (SELECT y, holiday, COUNT(*) AS n FROM cal GROUP BY 1, 2)
SELECT cal.y AS `年`, cal.holiday AS `假期`, days.n AS `天数`,
       d.scenic_name AS `景区`, d.province AS `省`, d.city AS `市`, d.scenic_type AS `业态`, d.scenic_level AS `等级`,  -- 【待确认】维表字段名
       COUNT(DISTINCT IF(c.pay_count > 0, c.order_no, NULL)) AS `订单数`,
       SUM(IFNULL(c.pay_count, 0)) AS `出票数`,
       SUM(IFNULL(c.verify_count, 0)) AS `核销票数`,
       SUM(c.pay_people_num) AS `人数`,
       SUM(IFNULL(c.pay_sale_price, 0)) / 100 AS `GMV`,
       SUM(IFNULL(c.cancel_sale_price, 0) + IFNULL(c.revoke_sale_price, 0) + IFNULL(c.after_sale_price, 0)) / 100 AS `退款金额`
FROM report.r_report_dwm_common c
JOIN cal ON cal.dt = DATE(c.operated_at)
JOIN days ON days.y = cal.y AND days.holiday = cal.holiday
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.poi_id = c.poi_id
WHERE c.operated_at >= '2025-01-01' AND c.operated_at < '2026-12-01'
  AND IFNULL(c.pack_type, 0) <> 2 AND IFNULL(c.show_bind_type, 0) <> 2
GROUP BY 1, 2, 3, 4, 5, 6, 7, 8;

-- ============ 节假日报告 2：每日出票 ============
SELECT YEAR(h.dt) AS `年`, h.holiday AS `假期`,
       DENSE_RANK() OVER (PARTITION BY YEAR(h.dt), h.holiday ORDER BY h.dt) AS `第几天`,
       SUM(IFNULL(c.pay_count, 0)) AS `出票数`
FROM report.dim_holiday h
JOIN report.r_report_dwm_common c ON c.operated_at >= h.dt AND c.operated_at < DATE_ADD(h.dt, INTERVAL 1 DAY)
WHERE h.dt >= '2025-01-01' AND h.dt < '2026-12-01'
  AND IFNULL(c.pack_type, 0) <> 2 AND IFNULL(c.show_bind_type, 0) <> 2
GROUP BY h.dt, h.holiday;

-- ============ 节假日报告 3：假期和平日的年龄差别 ============
-- 客源、出行人数、提前购票按同样的四列追加
SELECT IF(h.dt IS NULL, '平日', '节假日') AS `时段`, '年龄（游客数）' AS `类别`,
       CASE WHEN t.age <= 17 THEN '0–17 岁' WHEN t.age <= 27 THEN '18–27 岁' WHEN t.age <= 40 THEN '28–40 岁' WHEN t.age <= 60 THEN '41–60 岁' ELSE '60 岁以上' END AS `名称`,
       SUM(t.`count`) AS `数值`
FROM report.r_report_dwm_tourist t
LEFT JOIN report.dim_holiday h ON h.dt = DATE(t.operated_at)
WHERE t.operated_at >= '2026-01-01' AND t.operated_at < '2026-12-01' AND t.operate_type = 1 AND t.age > 0
  AND IFNULL(t.pack_type, 0) <> 2 AND IFNULL(t.show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
ORDER BY 1, 3;
