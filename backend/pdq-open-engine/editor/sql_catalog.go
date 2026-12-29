/**
 * [INPUT]: 关键词、函数签名和中文用法说明。
 * [OUTPUT]: sqlCatalog 提供补全条目。sqlKeywords 和 sqlFunctions 供格式化器识别保留字和函数。
 * [POS]: PDQ 编辑辅助的词表源。新增条目后前端从接口读取。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package editor

import "strings"

type sqlTerm struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Signature   string `json:"signature,omitempty"`
	Description string `json:"description"`
}

func keyword(name, description string) sqlTerm {
	return sqlTerm{Name: name, Kind: "keyword", Description: description}
}

func function(signature, description string) sqlTerm {
	name, _, _ := strings.Cut(signature, "(")
	return sqlTerm{Name: name, Kind: "function", Signature: signature, Description: description}
}

// --- SQL 编辑词表。排列顺序也是未输入前缀时的展示顺序。 ---
var sqlCatalog = []sqlTerm{
	keyword("SELECT", "选择输出字段或表达式"),
	keyword("FROM", "指定来源表或子查询"),
	keyword("WHERE", "过滤明细行"),
	keyword("GROUP BY", "按一个或多个字段分组"),
	keyword("ORDER BY", "按字段或表达式排序"),
	keyword("HAVING", "过滤聚合后的分组"),
	keyword("LIMIT", "限制返回行数"),
	keyword("AS", "为字段或表指定别名"),
	keyword("DISTINCT", "去除重复值"),
	keyword("WITH", "定义公共表表达式"),
	keyword("JOIN", "关联两张表"),
	keyword("LEFT JOIN", "保留左表的全部记录"),
	keyword("RIGHT JOIN", "保留右表的全部记录"),
	keyword("INNER JOIN", "只保留匹配记录"),
	keyword("FULL OUTER JOIN", "保留两侧的全部记录"),
	keyword("CROSS JOIN", "组合两表的全部记录"),
	keyword("ON", "指定关联条件"),
	keyword("USING", "按两表的同名列关联"),
	keyword("UNION", "合并结果并去重"),
	keyword("UNION ALL", "合并结果并保留重复行"),
	keyword("INTERSECT", "取结果集的交集"),
	keyword("EXCEPT", "取两个结果集的差集"),
	keyword("AND", "同时满足多个条件"),
	keyword("OR", "满足任一条件"),
	keyword("NOT", "对条件取反"),
	keyword("IN", "匹配列表或子查询中的值"),
	keyword("NOT IN", "排除列表或子查询中的值"),
	keyword("LIKE", "匹配字符串模式"),
	keyword("BETWEEN", "匹配指定区间"),
	keyword("EXISTS", "判断子查询是否有结果"),
	keyword("NULL", "空值"),
	keyword("IS NULL", "判断是否为空值"),
	keyword("IS NOT NULL", "判断是否有值"),
	keyword("TRUE", "真值"),
	keyword("FALSE", "假值"),
	keyword("CASE", "开始条件表达式"),
	keyword("WHEN", "指定分支条件"),
	keyword("THEN", "分支条件成立时的结果"),
	keyword("ELSE", "其他情况下的结果"),
	keyword("END", "结束条件表达式"),
	keyword("ASC", "升序排列"),
	keyword("DESC", "降序排列"),
	keyword("OFFSET", "跳过指定行数"),
	keyword("OVER", "指定窗口范围"),
	keyword("PARTITION BY", "按字段划分窗口"),
	keyword("ROWS", "按行指定窗口范围"),
	keyword("PRECEDING", "窗口起点之前的行"),
	keyword("FOLLOWING", "窗口起点之后的行"),
	keyword("CURRENT ROW", "窗口中的当前行"),
	keyword("UNBOUNDED", "窗口范围无界"),
	keyword("FETCH FIRST", "按标准 SQL 限制返回行数"),
	keyword("ONLY", "仅返回指定行数"),
	function("COUNT(expr)", "统计非空值数量，COUNT(*) 统计全部行"),
	function("SUM(expr)", "计算合计值"),
	function("AVG(expr)", "计算平均值"),
	function("MAX(expr)", "取最大值"),
	function("MIN(expr)", "取最小值"),
	function("ROUND(number, digits)", "按指定位数四舍五入"),
	function("ABS(number)", "计算绝对值"),
	function("CEIL(number)", "向上取整"),
	function("FLOOR(number)", "向下取整"),
	function("COALESCE(expr, ...)", "取第一个非空值"),
	function("IFNULL(expr, fallback)", "空值使用备用值"),
	function("NULLIF(a, b)", "两值相等时返回空值"),
	function("IF(condition, a, b)", "按条件选择返回值"),
	function("CAST(expr AS type)", "转换数据类型"),
	function("CONCAT(str, ...)", "拼接字符串"),
	function("SUBSTR(str, start, length)", "截取字符串"),
	function("SUBSTRING(str, start, length)", "截取字符串"),
	function("LEFT(str, length)", "从左侧截取指定长度的字符串"),
	function("RIGHT(str, length)", "从右侧截取指定长度的字符串"),
	function("LENGTH(str)", "获取字符串长度"),
	function("LOWER(str)", "转为小写"),
	function("UPPER(str)", "转为大写"),
	function("TRIM(str)", "移除首尾空格"),
	function("REPLACE(str, old, new)", "替换子串"),
	function("DATE(expr)", "提取日期"),
	function("DATE_FORMAT(date, format)", "按给定格式输出日期"),
	function("NOW()", "获取当前日期和时间"),
	function("ROW_NUMBER()", "为窗口中的每一行编号"),
	function("RANK()", "计算允许并列且跳号的排名"),
	function("DENSE_RANK()", "计算允许并列的连续排名"),
	function("LAG(expr, offset)", "读取窗口中之前的值"),
	function("LEAD(expr, offset)", "读取窗口中之后的值"),
}

// LEFT 和 RIGHT 既能修饰 JOIN，也能调用字符串函数。
var sqlKeywords = catalogWords("keyword")
var sqlFunctions = catalogWords("function")

func catalogWords(kind string) map[string]bool {
	words := make(map[string]bool)
	for _, term := range sqlCatalog {
		if term.Kind != kind {
			continue
		}
		for _, word := range strings.Fields(term.Name) {
			words[word] = true
		}
	}
	return words
}
