-- [INPUT]: report 库的通用明细和游客明细，景区维表 dim_prd_scenic_base_yr_f，景区编号对照表 dim_poi_scenic_map 和节假日日历 dim_holiday（这两张要新建）
-- [OUTPUT]: 两份行业报告要导入的 CSV。每段查询导出一份，列名不能改
-- [POS]: 经营分析方案的取数脚本。只按表结构写成，还没有在真实库上跑过
-- [PROTOCOL]: Update this header on change, then check AGENTS.md
--
-- 跑之前先确认（标了【待确认】的地方都要改成真实情况）：
-- 1. 去重：暂时只排除套票、捆绑票的子票。上下级商户如果各记一笔，要再加条件只留一层
-- 2. 金额单位：暂按“分”，除以 100 换成元。如果库里就是元，去掉 / 100
-- 3. 编号对照：交易明细用数字 poi_id，景区维表用 PFT+SC 开头的 scenic_id，维表里没有 poi_id
--    先建 dim_poi_scenic_map (poi_id, scenic_id)，一个 poi_id 只能对一个景区，不然金额会翻倍
--    维表里的 ctrip_poi_info 是携程的编号，不能拿来对平台的 poi_id
-- 4. 库：维表是 MySQL 建表语句，交易明细在 Doris。要先同步过去，或用外部 catalog 查，库名按实际改
-- 5. 对外使用前，把景区名称换成代号

-- ============ 检查：对照表能对上多少 ============
-- 第一条的两个数要相等。没对上的收入占比偏高时，先补对照表再出报告
SELECT COUNT(*) AS `对照行数`, COUNT(DISTINCT poi_id) AS `不重复 poi_id` FROM report.dim_poi_scenic_map;
SELECT IF(d.scenic_id IS NULL, '没对上', '对上了') AS `结果`, COUNT(DISTINCT c.poi_id) AS `景区数`, SUM(IFNULL(c.pay_sale_price, 0)) / 100 AS `GMV`
FROM report.r_report_dwm_common c
LEFT JOIN report.dim_poi_scenic_map m ON m.poi_id = c.poi_id
LEFT JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = m.scenic_id
WHERE c.operated_at >= '2026-01-01' AND c.operated_at < '2026-12-01'
GROUP BY 1;

-- ============ 年度报告 0：景区档案 ============
-- 只用维表，不等对照表也能先导出来看数据全不全
SELECT scenic_name AS `景区`, IF(IFNULL(scenic_grade_level, '0') IN ('', '0'), '未定级', scenic_grade_level) AS `等级`, scenic_main_type AS `业态`,
       is_free_flag AS `免费`, ticket_adult_weekday_amt AS `平日票价`, ticket_adult_peak_amt AS `旺季票价`, ticket_adult_low_amt AS `淡季票价`,
       daily_capacity_max_qty AS `日承载量`, best_season_desc AS `最佳季节`, suggest_duration_desc AS `游览时长`
FROM pft_ai.dim_prd_scenic_base_yr_f;

-- ============ 年度报告 1：景区月数据 ============
SELECT YEAR(c.operated_at) AS `年`, MONTH(c.operated_at) AS `月`,
       d.scenic_name AS `景区`, d.province_name AS `省`, d.city_name AS `市`, d.scenic_main_type AS `业态`,
       IF(IFNULL(d.scenic_grade_level, '0') IN ('', '0'), '未定级', d.scenic_grade_level) AS `等级`,
       COUNT(DISTINCT IF(c.pay_count > 0, c.order_no, NULL)) AS `订单数`,
       SUM(IFNULL(c.pay_count, 0)) AS `出票数`,
       SUM(IFNULL(c.verify_count, 0)) AS `核销票数`,
       SUM(c.pay_people_num) AS `人数`,
       SUM(IFNULL(c.pay_sale_price, 0)) / 100 AS `GMV`,  -- 【待确认】金额单位
       SUM(IFNULL(c.cancel_sale_price, 0) + IFNULL(c.revoke_sale_price, 0) + IFNULL(c.after_sale_price, 0)) / 100 AS `退款金额`
FROM report.r_report_dwm_common c
JOIN report.dim_poi_scenic_map m ON m.poi_id = c.poi_id  -- 【待确认】对照表
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = m.scenic_id  -- 【待确认】库名
WHERE c.operated_at >= '2024-01-01' AND c.operated_at < '2026-12-01'  -- 只取整月
  AND IFNULL(c.pack_type, 0) <> 2 AND IFNULL(c.show_bind_type, 0) <> 2  -- 【待确认】去重规则
GROUP BY 1, 2, 3, 4, 5, 6, 7;

-- ============ 年度报告 2：渠道、票务类型、年龄、出行人数、客源、提前购票 ============
-- 渠道现在是编码，要换成中文名【待确认】。票务类型按交易明细里的标记分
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
GROUP BY 1, 2, 3
UNION ALL
SELECT YEAR(t.operated_at), '客源（游客数）',
       CASE WHEN REPLACE(t.city, '市', '') = REPLACE(d.city_name, '市', '') THEN '本市'
            WHEN LEFT(t.province, 2) = LEFT(d.province_name, 2) THEN '省内' ELSE '跨省' END,  -- 【待确认】游客省市存的是名称还是编码
       SUM(t.`count`)
FROM report.r_report_dwm_tourist t
JOIN report.dim_poi_scenic_map m ON m.poi_id = t.poi_id
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = m.scenic_id
WHERE t.operated_at >= '2025-01-01' AND t.operated_at < '2026-12-01' AND MONTH(t.operated_at) <= 11
  AND t.operate_type = 1 AND IFNULL(t.province, '0') NOT IN ('', '0') AND IFNULL(t.city, '0') NOT IN ('', '0')
  AND IFNULL(t.pack_type, 0) <> 2 AND IFNULL(t.show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
SELECT YEAR(operated_at), '票务类型（净收入）',
       CASE WHEN annual_card_type = 1 THEN '年卡' WHEN exchange_coupon_type = 1 THEN '预售券' WHEN pack_type = 1 THEN '套票' WHEN show_bind_type = 1 THEN '捆绑票' ELSE '单票' END,
       SUM(IFNULL(pay_sale_price, 0) - IFNULL(cancel_sale_price, 0) - IFNULL(revoke_sale_price, 0) - IFNULL(after_sale_price, 0)) / 100
FROM report.r_report_dwm_common
WHERE operated_at >= '2025-01-01' AND operated_at < '2026-12-01' AND MONTH(operated_at) <= 11
  AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
-- 提前购票：首次核销日期 − 首次支付日期，只算已核销的订单，按核销的年份归类
SELECT YEAR(o.dt), '提前购票（订单数）', CASE WHEN n = 0 THEN '当天' WHEN n <= 3 THEN '1–3 天' WHEN n <= 7 THEN '4–7 天' ELSE '7 天以上' END, COUNT(*)
FROM (SELECT order_no, DATE(MIN(IF(operate_type = 2, operated_at, NULL))) AS dt,
             DATEDIFF(MIN(IF(operate_type = 2, operated_at, NULL)), MIN(IF(operate_type = 1, operated_at, NULL))) AS n
      FROM report.r_report_dwm_common
      WHERE operated_at >= '2024-07-01' AND operated_at < '2026-12-01' AND operate_type IN (1, 2)
        AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
      GROUP BY 1) o
WHERE o.n >= 0 AND o.dt >= '2025-01-01' AND MONTH(o.dt) <= 11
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
       d.scenic_name AS `景区`, d.province_name AS `省`, d.city_name AS `市`, d.scenic_main_type AS `业态`,
       IF(IFNULL(d.scenic_grade_level, '0') IN ('', '0'), '未定级', d.scenic_grade_level) AS `等级`,
       COUNT(DISTINCT IF(c.pay_count > 0, c.order_no, NULL)) AS `订单数`,
       SUM(IFNULL(c.pay_count, 0)) AS `出票数`,
       SUM(IFNULL(c.verify_count, 0)) AS `核销票数`,
       SUM(c.pay_people_num) AS `人数`,
       SUM(IFNULL(c.pay_sale_price, 0)) / 100 AS `GMV`,
       SUM(IFNULL(c.cancel_sale_price, 0) + IFNULL(c.revoke_sale_price, 0) + IFNULL(c.after_sale_price, 0)) / 100 AS `退款金额`
FROM report.r_report_dwm_common c
JOIN cal ON cal.dt = DATE(c.operated_at)
JOIN days ON days.y = cal.y AND days.holiday = cal.holiday
JOIN report.dim_poi_scenic_map m ON m.poi_id = c.poi_id
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = m.scenic_id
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

-- ============ 节假日报告 3：假期和平日的年龄、客源、出行人数、提前购票 ============
SELECT IF(h.dt IS NULL, '平日', '节假日') AS `时段`, '年龄（游客数）' AS `类别`,
       CASE WHEN t.age <= 17 THEN '0–17 岁' WHEN t.age <= 27 THEN '18–27 岁' WHEN t.age <= 40 THEN '28–40 岁' WHEN t.age <= 60 THEN '41–60 岁' ELSE '60 岁以上' END AS `名称`,
       SUM(t.`count`) AS `数值`
FROM report.r_report_dwm_tourist t
LEFT JOIN report.dim_holiday h ON h.dt = DATE(t.operated_at)
WHERE t.operated_at >= '2026-01-01' AND t.operated_at < '2026-12-01' AND t.operate_type = 1 AND t.age > 0
  AND IFNULL(t.pack_type, 0) <> 2 AND IFNULL(t.show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
SELECT IF(h.dt IS NULL, '平日', '节假日'), '客源（游客数）',
       CASE WHEN REPLACE(t.city, '市', '') = REPLACE(d.city_name, '市', '') THEN '本市'
            WHEN LEFT(t.province, 2) = LEFT(d.province_name, 2) THEN '省内' ELSE '跨省' END,  -- 【待确认】游客省市存的是名称还是编码
       SUM(t.`count`)
FROM report.r_report_dwm_tourist t
JOIN report.dim_poi_scenic_map m ON m.poi_id = t.poi_id
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = m.scenic_id
LEFT JOIN report.dim_holiday h ON h.dt = DATE(t.operated_at)
WHERE t.operated_at >= '2026-01-01' AND t.operated_at < '2026-12-01' AND t.operate_type = 1
  AND IFNULL(t.province, '0') NOT IN ('', '0') AND IFNULL(t.city, '0') NOT IN ('', '0')
  AND IFNULL(t.pack_type, 0) <> 2 AND IFNULL(t.show_bind_type, 0) <> 2
GROUP BY 1, 2, 3
UNION ALL
SELECT IF(h.dt IS NULL, '平日', '节假日'), '出行人数（订单数）', CASE WHEN o.n = 1 THEN '1 人' WHEN o.n = 2 THEN '2 人' WHEN o.n < 10 THEN '3–9 人' ELSE '10 人以上' END, COUNT(*)
FROM (SELECT order_no, DATE(MIN(operated_at)) AS dt, SUM(pay_people_num) AS n
      FROM report.r_report_dwm_common
      WHERE operated_at >= '2026-01-01' AND operated_at < '2026-12-01' AND pay_count > 0
        AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
      GROUP BY 1) o
LEFT JOIN report.dim_holiday h ON h.dt = o.dt
WHERE o.n > 0
GROUP BY 1, 2, 3
UNION ALL
-- 按核销那天是不是假期来分
SELECT IF(h.dt IS NULL, '平日', '节假日'), '提前购票（订单数）', CASE WHEN o.n = 0 THEN '当天' WHEN o.n <= 3 THEN '1–3 天' WHEN o.n <= 7 THEN '4–7 天' ELSE '7 天以上' END, COUNT(*)
FROM (SELECT order_no, DATE(MIN(IF(operate_type = 2, operated_at, NULL))) AS dt,
             DATEDIFF(MIN(IF(operate_type = 2, operated_at, NULL)), MIN(IF(operate_type = 1, operated_at, NULL))) AS n
      FROM report.r_report_dwm_common
      WHERE operated_at >= '2025-07-01' AND operated_at < '2026-12-01' AND operate_type IN (1, 2)
        AND IFNULL(pack_type, 0) <> 2 AND IFNULL(show_bind_type, 0) <> 2
      GROUP BY 1) o
LEFT JOIN report.dim_holiday h ON h.dt = o.dt
WHERE o.n >= 0 AND o.dt >= '2026-01-01'
GROUP BY 1, 2, 3;

-- ============ 节假日报告 4：承载率 ============
-- 每个景区在每个假期里，单日核销最多是多少。只含平台核销的票，比实际入园少
SELECT YEAR(x.dt) AS `年`, x.holiday AS `假期`, d.scenic_name AS `景区`, MAX(x.n) AS `最高单日核销`, d.daily_capacity_max_qty AS `日承载量`
FROM (SELECT h.dt, h.holiday, m.scenic_id, SUM(IFNULL(c.verify_count, 0)) AS n
      FROM report.dim_holiday h
      JOIN report.r_report_dwm_common c ON c.operated_at >= h.dt AND c.operated_at < DATE_ADD(h.dt, INTERVAL 1 DAY)
      JOIN report.dim_poi_scenic_map m ON m.poi_id = c.poi_id
      WHERE h.dt >= '2026-01-01' AND h.dt < '2026-12-01'
        AND IFNULL(c.pack_type, 0) <> 2 AND IFNULL(c.show_bind_type, 0) <> 2
      GROUP BY 1, 2, 3) x
JOIN pft_ai.dim_prd_scenic_base_yr_f d ON d.scenic_id = x.scenic_id
WHERE d.daily_capacity_max_qty > 0
GROUP BY 1, 2, 3, 5;
